package iamsession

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

const browserSessionPrefix = "iam:browser_session:"

var ErrSessionNotFound = errors.New("IAM browser session not found")

type Repository interface {
	Store(ctx context.Context, sessionID string, session *entity.IAMBrowserSession, ttl time.Duration) error
	Find(ctx context.Context, sessionID string) (*entity.IAMBrowserSession, error)
	Delete(ctx context.Context, sessionID string) error
}

type redisCommands interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd
	Get(ctx context.Context, key string) *redis.StringCmd
	Del(ctx context.Context, keys ...string) *redis.IntCmd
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

func (r *repository) Store(ctx context.Context, sessionID string, session *entity.IAMBrowserSession, ttl time.Duration) error {
	if r.redis == nil {
		return errors.New("Redis browser session store is unavailable")
	}
	payload, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("encode IAM browser session: %w", err)
	}
	if err := r.redis.Set(ctx, browserSessionKey(sessionID), payload, ttl).Err(); err != nil {
		return fmt.Errorf("store IAM browser session: %w", err)
	}
	return nil
}

func (r *repository) Find(ctx context.Context, sessionID string) (*entity.IAMBrowserSession, error) {
	if r.redis == nil {
		return nil, errors.New("Redis browser session store is unavailable")
	}
	payload, err := r.redis.Get(ctx, browserSessionKey(sessionID)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrSessionNotFound
		}
		return nil, fmt.Errorf("find IAM browser session: %w", err)
	}
	var session entity.IAMBrowserSession
	if err := json.Unmarshal(payload, &session); err != nil {
		return nil, fmt.Errorf("decode IAM browser session: %w", err)
	}
	return &session, nil
}

func (r *repository) Delete(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return nil
	}
	if r.redis == nil {
		return errors.New("Redis browser session store is unavailable")
	}
	if err := r.redis.Del(ctx, browserSessionKey(sessionID)).Err(); err != nil {
		return fmt.Errorf("delete IAM browser session: %w", err)
	}
	return nil
}

func browserSessionKey(sessionID string) string {
	digest := sha256.Sum256([]byte(sessionID))
	return browserSessionPrefix + hex.EncodeToString(digest[:])
}
