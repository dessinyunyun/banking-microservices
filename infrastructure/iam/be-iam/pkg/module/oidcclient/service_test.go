package oidcclient

import (
	"context"
	"testing"

	"github.com/dessinyunyun/go-common/httpx"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/go-common/repoerr"
	"github.com/dessinyunyun/iam/pkg/entity"
)

type repositoryStub struct {
	Repository
	list    *pagination.Result[entity.OIDCClient]
	listErr error
	client  *entity.OIDCClient
	err     error
}

func (r *repositoryStub) FindAll(context.Context, *entity.OIDCClientFilter) (*pagination.Result[entity.OIDCClient], error) {
	return r.list, r.listErr
}

func (r *repositoryStub) FindByID(context.Context, string) (*entity.OIDCClient, error) {
	return r.client, r.err
}

func TestApplicationAdministrationListAndDetail(t *testing.T) {
	client := entity.OIDCClient{ClientID: "project-a", Name: "Project A", IsActive: true, AccessTokenAudience: "project-a-api"}
	page := &pagination.Result[entity.OIDCClient]{Data: []entity.OIDCClient{client}}
	service := NewService(&repositoryStub{list: page, client: &client})

	list, err := service.FindAll(context.Background(), new(entity.OIDCClientFilter))
	if err != nil {
		t.Fatalf("list applications: %v", err)
	}
	if len(list.Data) != 1 || list.Data[0].ClientID != "project-a" {
		t.Fatalf("list = %#v", list)
	}
	found, err := service.FindByID(context.Background(), "internal-id")
	if err != nil {
		t.Fatalf("find application: %v", err)
	}
	if found != &client {
		t.Fatalf("detail = %#v, want %#v", found, &client)
	}
}

func TestApplicationAdministrationDetailMapsNotFound(t *testing.T) {
	service := NewService(&repositoryStub{err: repoerr.ErrNotFound})

	_, err := service.FindByID(context.Background(), "missing")
	if httpx.NewError(err).Code != "40401001" {
		t.Fatalf("error = %v, want EntityNotFound", err)
	}
}
