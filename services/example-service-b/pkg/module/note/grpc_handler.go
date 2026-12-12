package note

import (
	"context"

	pb "github.com/dessinyunyun/banking-microservices/contracts/gen/go/example/v1"
	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/entity"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/go-common/validation"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	pb.UnimplementedNoteServiceServer
	service Service
}

func NewHandler(service Service) *Handler { return &Handler{service: service} }

func (h *Handler) ListNotes(ctx context.Context, req *pb.ListNotesRequest) (*pb.ListNotesResponse, error) {
	if req.Page < 0 || req.Page > 1000000 || req.Size < 0 || req.Size > 100 {
		return nil, status.Error(codes.InvalidArgument, "page must be 0..1000000 and size must be 0..100")
	}
	result, err := h.service.FindAll(ctx, &entity.NoteFilter{Params: pagination.Params{Page: int(req.Page), Size: int(req.Size)}})
	if err != nil {
		return nil, err
	}
	notes := make([]*pb.Note, 0, len(result.Data))
	for _, row := range result.Data {
		notes = append(notes, toProto(&row))
	}
	return &pb.ListNotesResponse{Contents: notes, TotalElements: result.Count, PageNumber: int32(result.Page), Size: int32(result.RowsPerPage), TotalPages: int32(result.TotalPages)}, nil
}

func (h *Handler) GetNote(ctx context.Context, req *pb.GetNoteRequest) (*pb.GetNoteResponse, error) {
	if err := validation.Struct(&entity.NoteIDParam{ID: req.Id}); err != nil {
		return nil, status.Error(codes.InvalidArgument, "id must be a UUID")
	}
	row, err := h.service.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &pb.GetNoteResponse{Note: toProto(row)}, nil
}

func toProto(row *entity.Note) *pb.Note {
	return &pb.Note{Id: row.ID, Title: row.Title, Content: row.Content, CreatedAt: timestamppb.New(row.CreatedAt), UpdatedAt: timestamppb.New(row.UpdatedAt)}
}
