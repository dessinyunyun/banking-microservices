package note

import (
	"context"
	"strings"

	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/entity"
	"github.com/dessinyunyun/go-common/gormx/dberror"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/go-common/status"
)

type Service interface {
	FindAll(context.Context, *entity.NoteFilter) (*pagination.Result[entity.Note], error)
	FindByID(context.Context, string) (*entity.Note, error)
	Create(context.Context, *entity.CreateNoteInput) (*entity.Note, error)
}

type service struct{ repo Repository }

func NewService(repo Repository) Service { return &service{repo: repo} }

func (s *service) FindAll(ctx context.Context, filter *entity.NoteFilter) (*pagination.Result[entity.Note], error) {
	result, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, status.Database(err)
	}
	return result, nil
}

func (s *service) FindByID(ctx context.Context, id string) (*entity.Note, error) {
	result, err := s.repo.FindByID(ctx, id)
	if dberror.IsNotFound(err) {
		return nil, status.New(status.NotFound, "note not found", status.Cause(err))
	}
	if err != nil {
		return nil, status.Database(err)
	}
	return result, nil
}

func (s *service) Create(ctx context.Context, input *entity.CreateNoteInput) (*entity.Note, error) {
	if strings.TrimSpace(input.Title) == "" {
		return nil, status.New(status.InvalidInput, "title must not be blank")
	}
	result, err := s.repo.Create(ctx, input)
	if err != nil {
		return nil, status.Database(err)
	}
	return result, nil
}
