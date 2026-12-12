package oidcclient

import (
	"context"

	gormpagination "github.com/dessinyunyun/go-common/gormx/pagination"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/model"
	"gorm.io/gorm"
)

type Repository interface {
	FindEnabledByClientID(ctx context.Context, clientID string) (*entity.OIDCClient, error)
	FindAll(ctx context.Context, filter *entity.OIDCClientFilter) (*pagination.Result[entity.OIDCClient], error)
	FindByID(ctx context.Context, id string) (*entity.OIDCClient, error)
}

func clientQuery(db *gorm.DB) *gorm.DB {
	return db.Model(&model.OIDCClient{}).
		Preload("RedirectURIs").Preload("PostLogoutRedirectURIs").Preload("AllowedScopes")
}

func (r *repository) FindAll(ctx context.Context, filter *entity.OIDCClientFilter) (*pagination.Result[entity.OIDCClient], error) {
	page, err := gormpagination.Paginate[*entity.OIDCClientFilter, model.OIDCClient](ctx, func(_ *entity.OIDCClientFilter) *gorm.DB {
		return clientQuery(r.db)
	}, filter, gormpagination.Options{
		SearchFields:  []string{"client_id", "name", "access_token_audience"},
		AllowedFields: []string{"clientId", "name", "accessTokenAudience"},
	})
	if err != nil {
		return nil, err
	}
	return pagination.Map(page, func(record model.OIDCClient) entity.OIDCClient { return *entity.OIDCClientFromModel(&record) }), nil
}

func (r *repository) FindByID(ctx context.Context, id string) (*entity.OIDCClient, error) {
	var client model.OIDCClient
	if err := clientQuery(r.db.WithContext(ctx)).Where("id = ?", id).First(&client).Error; err != nil {
		return nil, err
	}
	return entity.OIDCClientFromModel(&client), nil
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) FindEnabledByClientID(ctx context.Context, clientID string) (*entity.OIDCClient, error) {
	var client model.OIDCClient
	err := r.db.WithContext(ctx).
		Preload("RedirectURIs").
		Preload("PostLogoutRedirectURIs").
		Preload("AllowedScopes").
		Where("client_id = ? AND is_active = ?", clientID, true).
		First(&client).Error
	if err != nil {
		return nil, err
	}
	if client.ClientID != clientID {
		return nil, gorm.ErrRecordNotFound
	}
	return entity.OIDCClientFromModel(&client), nil
}
