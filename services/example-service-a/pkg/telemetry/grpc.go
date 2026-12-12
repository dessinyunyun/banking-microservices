package telemetry

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/dessinyunyun/go-common/apperror"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/go-common/requestctx"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var validCorrelation = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$`)

func UnaryInterceptor(logger log.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (response any, err error) {
		started := time.Now()
		requestID := uuid.NewString()
		md, _ := metadata.FromIncomingContext(ctx)
		correlationID := requestID
		if values := md.Get("x-correlation-id"); len(values) == 1 && validCorrelation.MatchString(values[0]) {
			correlationID = values[0]
		}
		ctx = requestctx.WithRequestID(ctx, requestID)
		ctx = requestctx.WithCorrelationID(ctx, correlationID)
		carrier := propagation.MapCarrier{}
		for _, key := range []string{"traceparent", "tracestate"} {
			if values := md.Get(key); len(values) == 1 {
				carrier[key] = values[0]
			}
		}
		ctx = otel.GetTextMapPropagator().Extract(ctx, carrier)
		ctx, span := otel.Tracer("example-service-b").Start(ctx, info.FullMethod, trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		_ = grpc.SetHeader(ctx, metadata.Pairs("x-request-id", requestID, "x-correlation-id", correlationID))
		defer func() {
			if recover() != nil {
				err = status.Error(codes.Internal, "internal server error")
				logger.WithContext(ctx).Error("gRPC handler panicked")
			}
			err = transportError(err)
			logger.WithContext(ctx).Info("gRPC request completed", log.String("rpc_method", info.FullMethod), log.String("rpc_code", status.Code(err).String()), log.Int64("duration_ms", time.Since(started).Milliseconds()))
		}()
		return handler(ctx, req)
	}
}

func transportError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return status.Error(codes.Canceled, "request canceled")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return status.Error(codes.DeadlineExceeded, "request deadline exceeded")
	}
	if app, ok := apperror.As(err); ok {
		code := codes.Internal
		switch app.Kind() {
		case apperror.KindInvalidInput:
			code = codes.InvalidArgument
		case apperror.KindNotFound:
			code = codes.NotFound
		case apperror.KindConflict:
			code = codes.AlreadyExists
		case apperror.KindUnauthenticated:
			code = codes.Unauthenticated
		case apperror.KindPermissionDenied:
			code = codes.PermissionDenied
		case apperror.KindUnavailable:
			code = codes.Unavailable
		case apperror.KindCanceled:
			code = codes.Canceled
		case apperror.KindDeadlineExceeded:
			code = codes.DeadlineExceeded
		}
		return status.Error(code, app.PublicMessage())
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	return status.Error(codes.Internal, "internal server error")
}
