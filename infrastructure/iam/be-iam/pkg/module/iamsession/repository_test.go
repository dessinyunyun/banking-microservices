package iamsession

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/redis/go-redis/v9"
)

func TestBrowserSessionRepositoryHashesIDAndDeletesSession(t *testing.T) {
	commands := &browserSessionRedisFake{values: make(map[string]string)}
	repository := &repository{redis: commands}
	sessionID := "opaque-browser-session"
	session := &entity.IAMBrowserSession{
		UserID:    "user-1",
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}

	if err := repository.Store(context.Background(), sessionID, session, time.Hour); err != nil {
		t.Fatalf("store session: %v", err)
	}
	for key := range commands.values {
		if strings.Contains(key, sessionID) {
			t.Fatalf("Redis key contains plaintext session ID: %q", key)
		}
	}
	stored, err := repository.Find(context.Background(), sessionID)
	if err != nil || stored.UserID != session.UserID {
		t.Fatalf("find session = %#v, error %v", stored, err)
	}
	if err := repository.Delete(context.Background(), sessionID); err != nil {
		t.Fatalf("delete session: %v", err)
	}
	if _, err := repository.Find(context.Background(), sessionID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("find deleted session error = %v, want ErrSessionNotFound", err)
	}
}

type browserSessionRedisFake struct {
	mu     sync.Mutex
	values map[string]string
}

func (f *browserSessionRedisFake) Set(_ context.Context, key string, value interface{}, _ time.Duration) *redis.StatusCmd {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.values[key] = string(value.([]byte))
	return redis.NewStatusResult("OK", nil)
}

func (f *browserSessionRedisFake) Get(_ context.Context, key string) *redis.StringCmd {
	f.mu.Lock()
	defer f.mu.Unlock()
	value, exists := f.values[key]
	if !exists {
		return redis.NewStringResult("", redis.Nil)
	}
	return redis.NewStringResult(value, nil)
}

func (f *browserSessionRedisFake) Del(_ context.Context, keys ...string) *redis.IntCmd {
	f.mu.Lock()
	defer f.mu.Unlock()
	var deleted int64
	for _, key := range keys {
		if _, exists := f.values[key]; exists {
			delete(f.values, key)
			deleted++
		}
	}
	return redis.NewIntResult(deleted, nil)
}
