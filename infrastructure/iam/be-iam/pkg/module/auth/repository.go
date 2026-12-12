package auth

import (
	"context"

	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/model"
	"gorm.io/gorm"
)

type Repository interface {
	CreateRefreshToken(ctx context.Context, refreshToken *entity.AuthenticationDto) error
	RevokeRefreshToken(ctx context.Context, hashRefreshToken string) error
	FindRefreshTokenByHashToken(ctx context.Context, hashRefreshToken string) (*entity.AuthenticationDto, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateRefreshToken(ctx context.Context, refreshToken *entity.AuthenticationDto) error {
	res := refreshToken.DtoToModel()
	err := r.db.WithContext(ctx).Create(res).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *repository) RevokeRefreshToken(ctx context.Context, hashRefreshToken string) error {
	return r.db.WithContext(ctx).
		Model(&model.RefreshToken{}).
		Where("token_hash = ?", hashRefreshToken).
		Updates(map[string]any{
			"is_revoked": true,
		}).Error
}

func (r *repository) FindRefreshTokenByHashToken(ctx context.Context, hashRefreshToken string) (*entity.AuthenticationDto, error) {
	var refreshToken model.RefreshToken
	err := r.db.WithContext(ctx).
		Where("token_hash = ?", hashRefreshToken).
		First(&refreshToken).Error
	if err != nil {
		return nil, err
	}
	return new(entity.AuthenticationDto).ModelToDto(&refreshToken), nil
}
