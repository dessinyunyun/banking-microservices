package server

import (
	"context"
	"fmt"
	"time"

	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/iam/config"
	"github.com/gofiber/fiber/v3"
)

const shutdownTimeout = 10 * time.Second

func Start(ctx context.Context, cfg *config.Config, app *fiber.App, logger log.Logger) error {
	return start(ctx, cfg.Server.Port, logger,
		func() error {
			return app.Listen(cfg.Server.Port, fiber.ListenConfig{
				DisableStartupMessage: true,
				ShutdownTimeout:       shutdownTimeout,
			})
		},
		app.ShutdownWithContext,
	)
}

func start(
	ctx context.Context,
	address string,
	logger log.Logger,
	listen func() error,
	shutdown func(context.Context) error,
) error {
	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("HTTP server listening",
			log.String("event", "server_started"),
			log.String("component", "http_server"),
			log.String("operation", "listen"),
			log.String("address", address),
		)
		serverErrors <- listen()
	}()

	select {
	case err := <-serverErrors:
		if err == nil {
			return nil
		}
		return fmt.Errorf("server stopped unexpectedly: %w", err)
	case <-ctx.Done():
		logger.Info("graceful shutdown started",
			log.String("event", "server_shutdown_started"),
			log.String("component", "http_server"),
			log.String("operation", "shutdown"),
		)
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()
		if err := shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown failed: %w", err)
		}
		logger.Info("graceful shutdown completed",
			log.String("event", "server_shutdown_completed"),
			log.String("component", "http_server"),
			log.String("operation", "shutdown"),
		)
		return nil
	}
}
