package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/dessinyunyun/banking-microservices/services/example-service-b/config"
	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/iamtoken"
	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/module/note"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/gofiber/fiber/v3"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type Servers struct {
	http *fiber.App
	grpc *grpc.Server
}

func Routing(cfg *config.Config, db *gorm.DB, logger log.Logger, verifier iamtoken.Verifier) *Servers {
	service := note.NewService(note.NewRepository(db))
	servers := &Servers{}
	if cfg.Server.HTTP.Enabled {
		servers.http = newHTTP(cfg, service, logger, verifier)
		servers.http.Handler()
	}
	if cfg.Server.GRPC.Enabled {
		servers.grpc = newGRPC(service, logger, verifier)
	}
	return servers
}
func Start(ctx context.Context, cfg *config.Config, servers *Servers, logger log.Logger) error {
	// Bind all enabled ports before serving any request. Failed binds close earlier listeners.
	var httpListener, grpcListener net.Listener
	var err error
	if servers.http != nil {
		httpListener, err = net.Listen("tcp", cfg.Server.HTTP.Address)
		if err != nil {
			return fmt.Errorf("listen HTTP: %w", err)
		}
		defer httpListener.Close()
	}
	if servers.grpc != nil {
		grpcListener, err = net.Listen("tcp", cfg.Server.GRPC.Address)
		if err != nil {
			return fmt.Errorf("listen gRPC: %w", err)
		}
		defer grpcListener.Close()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	errs := make(chan error, 2)
	var serving sync.WaitGroup
	if servers.http != nil {
		serving.Add(1)
		go func() { defer serving.Done(); errs <- servers.http.Server().Serve(httpListener) }()
	}
	if servers.grpc != nil {
		serving.Add(1)
		go func() { defer serving.Done(); errs <- servers.grpc.Serve(grpcListener) }()
	}
	logger.Info("application servers started", log.Bool("http_enabled", servers.http != nil), log.Bool("grpc_enabled", servers.grpc != nil))
	var result error
	select {
	case err := <-errs:
		result = fmt.Errorf("server stopped unexpectedly: %v", err)
	case <-ctx.Done():
	}
	// Close listeners first to prevent startup/shutdown races; drain active requests concurrently.
	if httpListener != nil {
		_ = httpListener.Close()
	}
	if grpcListener != nil {
		_ = grpcListener.Close()
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	done := make(chan error, 2)
	count := 0
	if servers.http != nil {
		count++
		go func() { done <- servers.http.ShutdownWithContext(shutdown) }()
	}
	if servers.grpc != nil {
		count++
		go func() {
			finished := make(chan struct{})
			go func() { servers.grpc.GracefulStop(); close(finished) }()
			select {
			case <-finished:
			case <-shutdown.Done():
				servers.grpc.Stop()
				<-finished
			}
			done <- nil
		}()
	}
	for i := 0; i < count; i++ {
		shutdownErr := <-done
		if !errors.Is(shutdownErr, net.ErrClosed) {
			result = errors.Join(result, shutdownErr)
		}
	}
	serving.Wait()
	return result
}
