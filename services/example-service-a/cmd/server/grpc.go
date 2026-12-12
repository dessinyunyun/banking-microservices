package server

import (
	pb "github.com/dessinyunyun/banking-microservices/contracts/gen/go/example/v1"
	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/iamtoken"
	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/module/item"
	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/telemetry"
	log "github.com/dessinyunyun/go-common/logging"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func newGRPC(service item.Service, logger log.Logger, verifier iamtoken.Verifier) *grpc.Server {
	server := grpc.NewServer(grpc.MaxRecvMsgSize(1<<20), grpc.ChainUnaryInterceptor(telemetry.UnaryInterceptor(logger), iamtoken.UnaryInterceptor(verifier)))
	pb.RegisterItemServiceServer(server, item.NewHandler(service))
	healthServer := health.NewServer()
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(server, healthServer)
	return server
}
