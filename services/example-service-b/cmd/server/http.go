package server

import (
	"context"
	"time"

	"github.com/dessinyunyun/banking-microservices/services/example-service-b/config"
	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/adapter/router"
	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/iamtoken"
	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/module/note"
	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/telemetry"
	middleware "github.com/dessinyunyun/go-common/fiberx/middleware"
	"github.com/dessinyunyun/go-common/fiberx/response"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/gofiber/fiber/v3"
)

func newHTTP(cfg *config.Config, service note.Service, logger log.Logger, verifier iamtoken.Verifier) *fiber.App {
	app := fiber.New(fiber.Config{AppName: cfg.App.Name, BodyLimit: 1 << 20, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, ErrorHandler: telemetry.ErrorHandler(response.ErrorHandler(logger))})
	app.Use(middleware.RequestContext)
	app.Use(telemetry.TraceRequests())
	app.Use(middleware.RequestLogging(logger))
	app.Use(response.Recovery())
	app.Use(func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 10*time.Second)
		defer cancel()
		c.SetContext(ctx)
		return c.Next()
	})
	router.RegisterHealth(app)
	api := app.Group("/api/v1", middleware.APIVersion("v1"), iamtoken.Middleware(verifier))
	router.RegisterNotes(api, service)
	return app
}
