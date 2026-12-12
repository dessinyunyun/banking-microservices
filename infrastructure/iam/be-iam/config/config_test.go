package config

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/dessinyunyun/go-common/logging/zaplog"
	"github.com/go-sql-driver/mysql"
)

func TestEnvironmentBuiltRuntimeDSNDoesNotEnableMultiStatements(t *testing.T) {
	for name, value := range map[string]string{
		"APP_DSN":     "",
		"DB_USER":     "starter",
		"DB_PASSWORD": "secret",
		"DB_HOST":     "mysql",
		"DB_NAME":     "starter",
	} {
		t.Setenv(name, value)
	}
	configuration := new(Config)
	applyDefaults(configuration)
	applyEnvironment(configuration)

	driverConfig, err := mysql.ParseDSN(configuration.DB.DSN)
	if err != nil {
		t.Fatalf("parse environment-built DSN: %v", err)
	}
	if driverConfig.MultiStatements {
		t.Fatal("runtime environment DSN enables admin-only multi-statements")
	}
	if got := os.Getenv("APP_DSN"); got != "" {
		t.Fatalf("test APP_DSN isolation failed: %q", got)
	}
}

func TestTelemetryDefaultsFollowApplicationIdentity(t *testing.T) {
	configuration := &Config{App: &App{Name: "IAM"}}
	applyDefaults(configuration)
	if configuration.Telemetry.ServiceName != "IAM" || configuration.Telemetry.Endpoint != "localhost:4318" {
		t.Fatalf("telemetry defaults = %#v", configuration.Telemetry)
	}
}

func TestLoadStopsBeforeFileIOWhenContextIsDone(t *testing.T) {
	tests := []struct {
		name       string
		newContext func() (context.Context, context.CancelFunc)
		want       error
	}{
		{
			name: "canceled",
			newContext: func() (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx, cancel
			},
			want: context.Canceled,
		},
		{
			name: "deadline exceeded",
			newContext: func() (context.Context, context.CancelFunc) {
				return context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
			},
			want: context.DeadlineExceeded,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := test.newContext()
			defer cancel()
			readCalled := false

			cfg, err := loadWith(ctx, "unused.yaml", zaplog.Wrap(nil), func(string) ([]byte, error) {
				readCalled = true
				return nil, nil
			})

			if cfg != nil {
				t.Fatalf("terminated load returned configuration: %#v", cfg)
			}
			if !errors.Is(err, test.want) {
				t.Fatalf("load error = %v, want errors.Is(_, %v)", err, test.want)
			}
			if readCalled {
				t.Fatal("configuration file was read after context completion")
			}
		})
	}
}

func TestLoadChecksContextAgainAfterFileIO(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	readCalled := false

	cfg, err := loadWith(ctx, "config.yaml", zaplog.Wrap(nil), func(string) ([]byte, error) {
		readCalled = true
		cancel()
		return []byte("database:\n  dsn: ignored\n"), nil
	})

	if !readCalled {
		t.Fatal("configuration file reader was not called")
	}
	if cfg != nil {
		t.Fatalf("canceled load returned configuration: %#v", cfg)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("load error = %v, want context.Canceled", err)
	}
}

func TestLoadRejectsNilContextBeforeFileIO(t *testing.T) {
	readCalled := false
	cfg, err := loadWith(nil, "unused.yaml", zaplog.Wrap(nil), func(string) ([]byte, error) {
		readCalled = true
		return nil, nil
	})

	if cfg != nil || err == nil {
		t.Fatalf("nil-context load = (%#v, %v), want configuration error", cfg, err)
	}
	if readCalled {
		t.Fatal("configuration file was read with a nil context")
	}
}
