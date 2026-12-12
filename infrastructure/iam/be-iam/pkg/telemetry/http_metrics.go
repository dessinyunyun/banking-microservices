package telemetry

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

var (
	httpMeter = otel.Meter(
		"github.com/dessinyunyun/iam/pkg/telemetry/http",
	)

	httpRequestCounter  metric.Int64Counter
	httpRequestDuration metric.Float64Histogram
)

func init() {
	var err error

	httpRequestCounter, err = httpMeter.Int64Counter(
		"http.server.request.count",
		metric.WithDescription("Number of HTTP requests"),
	)
	if err != nil {
		panic(err)
	}

	httpRequestDuration, err = httpMeter.Float64Histogram(
		"http.server.request.duration",
		metric.WithDescription("HTTP server request duration"),
		metric.WithUnit("s"),
	)
	if err != nil {
		panic(err)
	}
}

func MeasureRequests() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		duration := time.Since(start).Seconds()

		route := metricRoute(c)

		status := c.Response().StatusCode()

		attrs := []attribute.KeyValue{
			attribute.String("http.request.method", c.Method()),
			attribute.String("http.route", route),
			attribute.Int("http.response.status_code", status),
		}

		ctx := context.Context(c.Context())

		httpRequestCounter.Add(
			ctx,
			1,
			metric.WithAttributes(attrs...),
		)

		httpRequestDuration.Record(
			ctx,
			duration,
			metric.WithAttributes(attrs...),
		)

		return err
	}
}

const unmatchedHTTPRoute = "unmatched"

func metricRoute(c fiber.Ctx) string {
	route := c.FullPath()
	if route == "" || (route == "/" && c.Path() != "/") {
		return unmatchedHTTPRoute
	}
	return route
}
