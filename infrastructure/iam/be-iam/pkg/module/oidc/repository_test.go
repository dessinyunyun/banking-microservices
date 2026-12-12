package oidc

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

func TestRedisRepositoryHashesAndAtomicallyConsumesAuthorizationCode(t *testing.T) {
	commands := &fakeRedisCommands{values: make(map[string]string)}
	repository := &repository{redis: commands}
	code := "secret-authorization-code"
	artifact := &entity.AuthorizationCode{
		UserID:      "user-1",
		ClientID:    testClientID,
		RedirectURI: testRedirectURI,
		ExpiresAt:   time.Now().UTC().Add(time.Minute),
	}

	if err := repository.StoreAuthorizationCode(context.Background(), code, artifact, time.Minute); err != nil {
		t.Fatalf("store authorization code: %v", err)
	}
	for key := range commands.values {
		if strings.Contains(key, code) {
			t.Fatalf("Redis key contains plaintext authorization code: %q", key)
		}
	}

	consumed, err := repository.ConsumeAuthorizationCode(context.Background(), code)
	if err != nil {
		t.Fatalf("first consume: %v", err)
	}
	if consumed.UserID != artifact.UserID || consumed.ClientID != artifact.ClientID {
		t.Fatalf("consumed artifact = %#v, want %#v", consumed, artifact)
	}

	_, err = repository.ConsumeAuthorizationCode(context.Background(), code)
	if !errors.Is(err, ErrProtocolArtifactNotFound) {
		t.Fatalf("second consume error = %v, want ErrProtocolArtifactNotFound", err)
	}
}

type fakeRedisCommands struct {
	mu     sync.Mutex
	values map[string]string
}

func (f *fakeRedisCommands) Set(_ context.Context, key string, value interface{}, _ time.Duration) *redis.StatusCmd {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.values[key] = string(value.([]byte))
	return redis.NewStatusResult("OK", nil)
}

func (f *fakeRedisCommands) GetDel(_ context.Context, key string) *redis.StringCmd {
	f.mu.Lock()
	defer f.mu.Unlock()
	value, exists := f.values[key]
	if !exists {
		return redis.NewStringResult("", redis.Nil)
	}
	delete(f.values, key)
	return redis.NewStringResult(value, nil)
}

func (f *fakeRedisCommands) Get(_ context.Context, key string) *redis.StringCmd {
	f.mu.Lock()
	defer f.mu.Unlock()
	value, exists := f.values[key]
	if !exists {
		return redis.NewStringResult("", redis.Nil)
	}
	return redis.NewStringResult(value, nil)
}
