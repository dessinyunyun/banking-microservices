package oidcclient

import (
	"context"

	"github.com/dessinyunyun/go-common/gormx/dberror"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/go-common/status"
	"github.com/dessinyunyun/iam/pkg/entity"
)

type Service interface {
	FindEnabledByClientID(ctx context.Context, clientID string) (*entity.OIDCClient, error)
	FindAll(ctx context.Context, filter *entity.OIDCClientFilter) (*pagination.Result[entity.OIDCClient], error)
	FindByID(ctx context.Context, id string) (*entity.OIDCClient, error)
}

func (s *service) FindAll(ctx context.Context, filter *entity.OIDCClientFilter) (*pagination.Result[entity.OIDCClient], error) {
	result, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Application not found", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return result, nil
}

func (s *service) FindByID(ctx context.Context, id string) (*entity.OIDCClient, error) {
	client, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Application not found", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return client, nil
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) FindEnabledByClientID(ctx context.Context, clientID string) (*entity.OIDCClient, error) {
	client, err := s.repo.FindEnabledByClientID(ctx, clientID)
	if err != nil {
		return nil, err
	}
	return client, nil
}
