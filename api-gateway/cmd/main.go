package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dessinyunyun/banking-microservices/api-gateway/config"
	"github.com/dessinyunyun/banking-microservices/api-gateway/pkg/adapter/gateway"
	"github.com/dessinyunyun/banking-microservices/api-gateway/pkg/iamtoken"
	"github.com/dessinyunyun/banking-microservices/api-gateway/pkg/telemetry"
	"github.com/dessinyunyun/go-common/logging/zaplog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	path := flag.String("config", "config/example.yaml", "path to YAML configuration")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *path); err != nil {
		fmt.Fprintf(os.Stderr, "gateway stopped: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, path string) (result error) {
	logger, cleanup, err := zaplog.Open()
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, cleanup()) }()
	cfg, err := config.Load(ctx, path, logger)
	if err != nil {
		return err
	}
	provider, err := telemetry.NewTracerProvider(ctx, cfg.Telemetry)
	if err != nil {
		return err
	}
	defer func() {
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		result = errors.Join(result, provider.Shutdown(shutdown))
	}()
	// Plaintext is confined to the private local Compose network. Production requires TLS.
	conn, err := grpc.NewClient(cfg.Gateway.NoteGRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()
	itemConn, err := grpc.NewClient(cfg.Gateway.ItemGRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer itemConn.Close()
	handler, err := gateway.New(ctx, cfg, itemConn, conn, iamtoken.NewVerifier(cfg.Auth, nil), logger)
	if err != nil {
		return err
	}
	server := &http.Server{Addr: cfg.Server.Port, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: time.Duration(cfg.Gateway.TimeoutSeconds+5) * time.Second, IdleTimeout: 60 * time.Second, BaseContext: nil}
	errs := make(chan error, 1)
	go func() { errs <- server.ListenAndServe() }()
	select {
	case err := <-errs:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
		return nil
	}
}
