package item

import (
	"context"
	"strings"

	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/entity"
	"github.com/dessinyunyun/go-common/gormx/dberror"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/go-common/status"
)

type Service interface {
	FindAll(context.Context, *entity.ItemFilter) (*pagination.Result[entity.Item], error)
	FindByID(context.Context, string) (*entity.Item, error)
	Create(context.Context, *entity.CreateItemInput) (*entity.Item, error)
}

type service struct{ repo Repository }

func NewService(repo Repository) Service { return &service{repo: repo} }

func (s *service) FindAll(ctx context.Context, filter *entity.ItemFilter) (*pagination.Result[entity.Item], error) {
	result, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, status.Database(err)
	}
	return result, nil
}

func (s *service) FindByID(ctx context.Context, id string) (*entity.Item, error) {
	result, err := s.repo.FindByID(ctx, id)
	if dberror.IsNotFound(err) {
		return nil, status.New(status.NotFound, "item not found", status.Cause(err))
	}
	if err != nil {
		return nil, status.Database(err)
	}
	return result, nil
}

func (s *service) Create(ctx context.Context, input *entity.CreateItemInput) (*entity.Item, error) {
	if strings.TrimSpace(input.Name) == "" {
		return nil, status.New(status.InvalidInput, "name must not be blank")
	}
	result, err := s.repo.Create(ctx, input)
	if err != nil {
		return nil, status.Database(err)
	}
	return result, nil
}
