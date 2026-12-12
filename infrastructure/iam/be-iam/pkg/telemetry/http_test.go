package telemetry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestTraceRequestsExtractsW3CRemoteParent(t *testing.T) {
	previousTracer := httpTracer
	previousPropagator := otel.GetTextMapPropagator()
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	httpTracer = provider.Tracer("iam-http-test")
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() {
		httpTracer = previousTracer
		otel.SetTextMapPropagator(previousPropagator)
		_ = provider.Shutdown(context.Background())
	})

	upstream := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    trace.TraceID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
		SpanID:     trace.SpanID{1, 2, 3, 4, 5, 6, 7, 8},
		TraceFlags: trace.FlagsSampled,
		Remote:     true,
	})
	headers := make(http.Header)
	propagation.TraceContext{}.Inject(
		trace.ContextWithRemoteSpanContext(context.Background(), upstream),
		propagation.HeaderCarrier(headers),
	)

	var handlerSpan trace.SpanContext
	app := fiber.New()
	app.Use(TraceRequests())
	app.Get("/health", func(c fiber.Ctx) error {
		handlerSpan = trace.SpanContextFromContext(c.Context())
		return c.SendStatus(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	request.Header = headers
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	if !handlerSpan.IsValid() || handlerSpan.TraceID() != upstream.TraceID() || handlerSpan.SpanID() == upstream.SpanID() {
		t.Fatalf("handler span = %v, want child in trace %s", handlerSpan, upstream.TraceID())
	}
	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("ended spans = %d, want 1", len(spans))
	}
	serverSpan := spans[0]
	if serverSpan.SpanKind() != trace.SpanKindServer ||
		serverSpan.SpanContext().TraceID() != upstream.TraceID() ||
		serverSpan.Parent().SpanID() != upstream.SpanID() ||
		!serverSpan.Parent().IsRemote() {
		t.Fatalf("server span did not inherit remote W3C parent: span=%v parent=%v", serverSpan.SpanContext(), serverSpan.Parent())
	}
}

func TestMetricRouteUsesMatchedTemplateAndBoundedFallback(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		register  bool
		wantRoute string
	}{
		{name: "matched route", path: "/users/private-user-id", register: true, wantRoute: "/users/:userID"},
		{name: "unmatched route", path: "/private/unbounded-value", wantRoute: unmatchedHTTPRoute},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var route string
			app := fiber.New()
			app.Use(func(c fiber.Ctx) error {
				err := c.Next()
				route = metricRoute(c)
				return err
			})
			if test.register {
				app.Get("/users/:userID", func(c fiber.Ctx) error { return c.SendStatus(http.StatusNoContent) })
			}

			response, err := app.Test(httptest.NewRequest(http.MethodGet, test.path, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if route != test.wantRoute {
				t.Fatalf("metric route = %q, want %q", route, test.wantRoute)
			}
		})
	}
}
