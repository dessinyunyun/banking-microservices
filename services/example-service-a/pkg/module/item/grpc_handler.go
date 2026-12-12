package item

import (
	"context"

	pb "github.com/dessinyunyun/banking-microservices/contracts/gen/go/example/v1"
	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/entity"
	"github.com/dessinyunyun/go-common/validation"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	pb.UnimplementedItemServiceServer
	service Service
}

func NewHandler(service Service) *Handler { return &Handler{service: service} }

func (h *Handler) GetItem(ctx context.Context, req *pb.GetItemRequest) (*pb.GetItemResponse, error) {
	if err := validation.Struct(&entity.ItemIDParam{ID: req.Id}); err != nil {
		return nil, status.Error(codes.InvalidArgument, "id must be a UUID")
	}
	row, err := h.service.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &pb.GetItemResponse{Item: toProto(row)}, nil
}

func toProto(row *entity.Item) *pb.Item {
	return &pb.Item{Id: row.ID, Name: row.Name, Description: row.Description, CreatedAt: timestamppb.New(row.CreatedAt), UpdatedAt: timestamppb.New(row.UpdatedAt)}
}
