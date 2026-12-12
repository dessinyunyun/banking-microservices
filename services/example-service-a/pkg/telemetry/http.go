package telemetry

import (
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

var httpTracer = otel.Tracer(
	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/telemetry/http",
)

func TraceRequests() fiber.Handler {
	return func(c fiber.Ctx) error {
		method := c.Method()

		parent := otel.GetTextMapPropagator().Extract(
			c.Context(),
			propagation.HeaderCarrier(http.Header(c.GetReqHeaders())),
		)

		ctx, span := httpTracer.Start(
			parent,
			method,
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(
				attribute.String("http.request.method", method),
				attribute.String("url.path", c.Path()),
			),
		)
		defer span.End()

		// Downstream services and repositories receive the active span through
		// the request context.
		c.SetContext(ctx)

		err := c.Next()

		// The route template is reliable after c.Next returns.
		route := c.FullPath()
		if route != "" {
			span.SetName(fmt.Sprintf("%s %s", method, route))
			span.SetAttributes(
				attribute.String("http.route", route),
			)
		}

		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "request failed")
			return err
		}

		status := c.Response().StatusCode()

		span.SetAttributes(
			attribute.Int("http.response.status_code", status),
		)

		if status >= fiber.StatusInternalServerError {
			span.SetStatus(codes.Error, "server error")
		}

		return nil
	}
}
