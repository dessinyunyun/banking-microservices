package gateway

import (
	"context"
	"errors"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/dessinyunyun/banking-microservices/api-gateway/config"
	"github.com/dessinyunyun/banking-microservices/api-gateway/pkg/iamtoken"
	pb "github.com/dessinyunyun/banking-microservices/contracts/gen/go/example/v1"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/go-common/requestctx"
	"github.com/dessinyunyun/go-common/status"
	"github.com/google/uuid"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/encoding/protojson"
)

var validCorrelation = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$`)

func New(ctx context.Context, cfg *config.Config, itemConn, noteConn *grpc.ClientConn, verifier iamtoken.Verifier, logger log.Logger) (http.Handler, error) {
	itemProxy, err := newProxy(cfg.Gateway.ItemHTTPURL, cfg)
	if err != nil {
		return nil, err
	}
	noteProxy, err := newProxy(cfg.Gateway.NoteHTTPURL, cfg)
	if err != nil {
		return nil, err
	}
	mux := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{MarshalOptions: protojson.MarshalOptions{EmitUnpopulated: true}}),
		runtime.WithIncomingHeaderMatcher(func(string) (string, bool) { return "", false }),
		runtime.WithMetadata(func(ctx context.Context, _ *http.Request) metadata.MD {
			correlationID, _ := requestctx.CorrelationID(ctx)
			carrier := propagation.MapCarrier{}
			otel.GetTextMapPropagator().Inject(ctx, carrier)
			return metadata.Pairs("x-correlation-id", correlationID, "traceparent", carrier["traceparent"], "tracestate", carrier["tracestate"])
		}),
		runtime.WithOutgoingHeaderMatcher(func(string) (string, bool) { return "", false }),

		runtime.WithForwardResponseRewriter(forwardResponse),
		runtime.WithErrorHandler(gatewayError),
		runtime.WithRoutingErrorHandler(routingError),
	)
	if err := pb.RegisterNoteServiceHandler(ctx, mux, noteConn); err != nil {
		return nil, err
	}
	if err := pb.RegisterItemServiceHandler(ctx, mux, itemConn); err != nil {
		return nil, err
	}
	routes := http.NewServeMux()
	routes.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	routes.Handle("GET /api/v1/items", authenticate(itemProxy, verifier))
	routes.Handle("POST /api/v1/items", authenticate(itemProxy, verifier))
	routes.Handle("GET /api/v1/items/{id}", authenticate(mux, verifier))
	routes.Handle("GET /api/v1/notes", authenticate(mux, verifier))
	routes.Handle("GET /api/v1/notes/{id}", authenticate(mux, verifier))
	routes.Handle("POST /api/v1/notes", authenticate(noteProxy, verifier))
	routes.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, status.New(status.NotFound, "route not found"))
	})
	return middleware(routes, cfg, logger), nil
}

func authenticate(next http.Handler, verifier iamtoken.Verifier) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.Header.Values("Authorization")) != 1 {
			writeError(w, status.New(status.Unauthenticated, "one Bearer token is required"))
			return
		}
		ctx, err := iamtoken.Authenticate(r.Context(), verifier, r.Header.Get("Authorization"))
		if err != nil {
			writeError(w, err)
			return
		}
		// Exact operation permissions are owned and enforced by each downstream service.
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (w *responseWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
		w.ResponseWriter.WriteHeader(code)
	}
}
func (w *responseWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}
func (w *responseWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func middleware(next http.Handler, cfg *config.Config, logger log.Logger) http.Handler {
	return http.HandlerFunc(func(original http.ResponseWriter, r *http.Request) {
		w := &responseWriter{ResponseWriter: original}
		requestID := uuid.NewString()
		correlationID := requestID
		if values := r.Header.Values("X-Correlation-ID"); len(values) == 1 && validCorrelation.MatchString(values[0]) {
			correlationID = values[0]
		}
		r.Header.Set("X-Correlation-ID", correlationID)
		for key := range r.Header {
			if strings.HasPrefix(strings.ToLower(key), "grpc-metadata-") || strings.HasPrefix(strings.ToLower(key), "x-user-") || strings.HasPrefix(strings.ToLower(key), "x-role") || strings.HasPrefix(strings.ToLower(key), "x-permission") {
				r.Header.Del(key)
			}
		}
		r.Header.Del("X-Request-ID")
		r.Header.Del("Grpc-Timeout")
		w.Header().Set("X-Request-ID", requestID)
		w.Header().Set("X-Correlation-ID", correlationID)
		ctx := requestctx.WithRequestID(r.Context(), requestID)
		ctx = requestctx.WithCorrelationID(ctx, correlationID)
		ctx = otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(r.Header))
		ctx, span := otel.Tracer("api-gateway").Start(ctx, r.Method, trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()
		ctx, cancel := context.WithTimeout(ctx, time.Duration(cfg.Gateway.TimeoutSeconds)*time.Second)
		defer cancel()
		started := time.Now()
		defer func() {
			if recover() != nil {
				if w.status == 0 {
					writeError(w, status.New(status.Internal, "internal server error"))
				}
				logger.WithContext(ctx).Error("gateway handler panicked")
			}
			logger.WithContext(ctx).Info("HTTP request completed", log.String("http_method", r.Method), log.Int("http_status_code", w.status), log.Int64("duration_ms", time.Since(started).Milliseconds()))
		}()
		if origin := r.Header.Get("Origin"); origin != "" {
			w.Header().Add("Vary", "Origin")
			if !slices.Contains(cfg.Server.AllowedOrigins, origin) {
				writeError(w, status.New(status.PermissionDenied, "origin is not allowed"))
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Correlation-ID, Traceparent, Tracestate")
			w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID, X-Correlation-ID")
			w.Header().Set("Access-Control-Max-Age", "300")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func newProxy(endpoint string, cfg *config.Config) (*httputil.ReverseProxy, error) {
	upstream, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = time.Duration(cfg.Gateway.TimeoutSeconds) * time.Second
	proxy := &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(upstream)
			p.SetXForwarded()
			otel.GetTextMapPropagator().Inject(p.Out.Context(), propagation.HeaderCarrier(p.Out.Header))
		},
		ModifyResponse: func(response *http.Response) error {
			// The gateway owns the public request ID; downstream logs retain their own hop ID.
			response.Header.Del("X-Request-ID")
			response.Header.Del("X-Correlation-ID")
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			kind := status.Unavailable
			if errors.Is(err, context.DeadlineExceeded) {
				kind = status.DeadlineExceeded
			}
			if errors.Is(err, context.Canceled) {
				kind = status.Canceled
			}
			writeError(w, status.New(kind, "downstream request failed"))
		},
	}
	return proxy, nil
}
