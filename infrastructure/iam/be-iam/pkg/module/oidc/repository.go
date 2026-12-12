package oidc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/redis/go-redis/v9"
)

const (
	authorizationTransactionPrefix = "oidc:authorization_transaction:"
	authorizationCodePrefix        = "oidc:authorization_code:"
)

var ErrProtocolArtifactNotFound = errors.New("OIDC protocol artifact not found")

type Repository interface {
	StoreAuthorizationTransaction(ctx context.Context, transaction *entity.AuthorizationTransaction, ttl time.Duration) error
	FindAuthorizationTransaction(ctx context.Context, transactionID string) (*entity.AuthorizationTransaction, error)
	ConsumeAuthorizationTransaction(ctx context.Context, transactionID string) (*entity.AuthorizationTransaction, error)
	StoreAuthorizationCode(ctx context.Context, code string, authorizationCode *entity.AuthorizationCode, ttl time.Duration) error
	ConsumeAuthorizationCode(ctx context.Context, code string) (*entity.AuthorizationCode, error)
}

type redisCommands interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd
	Get(ctx context.Context, key string) *redis.StringCmd
	GetDel(ctx context.Context, key string) *redis.StringCmd
}

type repository struct {
	redis redisCommands
}

func NewRepository(client *redis.Client) Repository {
	if client == nil {
		return &repository{}
	}
	return &repository{redis: client}
}

func (r *repository) StoreAuthorizationTransaction(ctx context.Context, transaction *entity.AuthorizationTransaction, ttl time.Duration) error {
	return r.store(ctx, authorizationTransactionPrefix+transaction.ID, transaction, ttl)
}

func (r *repository) ConsumeAuthorizationTransaction(ctx context.Context, transactionID string) (*entity.AuthorizationTransaction, error) {
	var transaction entity.AuthorizationTransaction
	if err := r.consume(ctx, authorizationTransactionPrefix+transactionID, &transaction); err != nil {
		return nil, err
	}
	return &transaction, nil
}

func (r *repository) FindAuthorizationTransaction(ctx context.Context, transactionID string) (*entity.AuthorizationTransaction, error) {
	var transaction entity.AuthorizationTransaction
	if err := r.find(ctx, authorizationTransactionPrefix+transactionID, &transaction); err != nil {
		return nil, err
	}
	return &transaction, nil
}

func (r *repository) StoreAuthorizationCode(ctx context.Context, code string, authorizationCode *entity.AuthorizationCode, ttl time.Duration) error {
	return r.store(ctx, authorizationCodeKey(code), authorizationCode, ttl)
}

func (r *repository) ConsumeAuthorizationCode(ctx context.Context, code string) (*entity.AuthorizationCode, error) {
	var authorizationCode entity.AuthorizationCode
	if err := r.consume(ctx, authorizationCodeKey(code), &authorizationCode); err != nil {
		return nil, err
	}
	return &authorizationCode, nil
}

func (r *repository) store(ctx context.Context, key string, value any, ttl time.Duration) error {
	if r.redis == nil {
		return errors.New("Redis protocol store is unavailable")
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode OIDC protocol artifact: %w", err)
	}
	if err := r.redis.Set(ctx, key, payload, ttl).Err(); err != nil {
		return fmt.Errorf("store OIDC protocol artifact: %w", err)
	}
	return nil
}

func (r *repository) consume(ctx context.Context, key string, target any) error {
	if r.redis == nil {
		return errors.New("Redis protocol store is unavailable")
	}
	payload, err := r.redis.GetDel(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return ErrProtocolArtifactNotFound
		}
		return fmt.Errorf("consume OIDC protocol artifact: %w", err)
	}
	if err := json.Unmarshal(payload, target); err != nil {
		return fmt.Errorf("decode OIDC protocol artifact: %w", err)
	}
	return nil
}

func (r *repository) find(ctx context.Context, key string, target any) error {
	if r.redis == nil {
		return errors.New("Redis protocol store is unavailable")
	}
	payload, err := r.redis.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return ErrProtocolArtifactNotFound
		}
		return fmt.Errorf("find OIDC protocol artifact: %w", err)
	}
	if err := json.Unmarshal(payload, target); err != nil {
		return fmt.Errorf("decode OIDC protocol artifact: %w", err)
	}
	return nil
}

func authorizationCodeKey(code string) string {
	sum := sha256.Sum256([]byte(code))
	return authorizationCodePrefix + hex.EncodeToString(sum[:])
}
