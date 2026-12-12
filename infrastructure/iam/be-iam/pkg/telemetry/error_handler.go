package telemetry

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func ErrorHandler(next fiber.ErrorHandler) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		span := trace.SpanFromContext(c.Context())

		if span.IsRecording() {
			span.SetStatus(codes.Error, "request failed")

			cause := rootCause(err)
			span.RecordError(cause)
		}

		return next(c, err)
	}
}

func rootCause(err error) error {
	for {
		cause := errors.Unwrap(err)
		if cause == nil {
			return err
		}

		err = cause
	}
}
