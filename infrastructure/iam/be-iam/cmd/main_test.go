package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/go-common/logging/zaplog"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/model"
	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
	"gorm.io/gorm/utils/tests"
)

func TestWithManagedLoggerCleansUpEveryExitPath(t *testing.T) {
	tests := []struct {
		name       string
		primary    error
		cleanup    error
		wantResult error
	}{
		{
			name: "normal exit",
		},
		{
			name:       "startup error",
			primary:    errStartup,
			wantResult: errStartup,
		},
		{
			name:       "cleanup error after normal exit",
			cleanup:    errCleanup,
			wantResult: errCleanup,
		},
		{
			name:       "cleanup does not replace startup error",
			primary:    errStartup,
			cleanup:    errCleanup,
			wantResult: errStartup,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cleanupCalls := 0
			result := withManagedLogger(
				func() (log.Logger, func() error, error) {
					return zaplog.Wrap(nil), func() error {
						cleanupCalls++
						return test.cleanup
					}, nil
				},
				func(log.Logger) error { return test.primary },
			)

			if cleanupCalls != 1 {
				t.Fatalf("cleanup calls = %d, want 1", cleanupCalls)
			}
			if test.wantResult == nil {
				if result != nil {
					t.Fatalf("result = %v, want nil", result)
				}
				return
			}
			if !errors.Is(result, test.wantResult) {
				t.Fatalf("result = %v, want errors.Is(_, %v)", result, test.wantResult)
			}
			if test.primary != nil && test.cleanup != nil && !errors.Is(result, test.cleanup) {
				t.Fatalf("cleanup error was lost while preserving primary: %v", result)
			}
		})
	}
}

func TestWithManagedLoggerDoesNotRunApplicationWhenOpenFails(t *testing.T) {
	openError := errors.New("open failed")
	applicationCalled := false

	result := withManagedLogger(
		func() (log.Logger, func() error, error) { return nil, nil, openError },
		func(log.Logger) error {
			applicationCalled = true
			return nil
		},
	)

	if applicationCalled {
		t.Fatal("application ran after logger construction failed")
	}
	if !errors.Is(result, openError) || !strings.Contains(result.Error(), "initialize logger") {
		t.Fatalf("unexpected logger construction error: %v", result)
	}
}

func TestDatabaseGORMLoggerIsSilent(t *testing.T) {
	ormConfig := databaseGORMConfig()
	if ormConfig.Logger != gormlogger.Discard {
		t.Fatalf("GORM logger = %#v, want built-in discard logger", ormConfig.Logger)
	}

	queryEvaluated := false
	ormConfig.Logger.Trace(context.Background(), time.Now(), func() (string, int64) {
		queryEvaluated = true
		return "SELECT * FROM user WHERE password = 'sensitive-value'", 0
	}, errors.New("query failed"))
	if queryEvaluated {
		t.Fatal("silent GORM logger evaluated SQL text")
	}
	if !ormConfig.DisableAutomaticPing {
		t.Fatal("GORM automatic ping is enabled; startup ping would escape the startup context")
	}
}

func TestDatabaseGORMNamingStrategyUsesSingularTablesAndNormalizesOIDCAcronym(t *testing.T) {
	namer := databaseGORMConfig().NamingStrategy
	if namer == nil {
		t.Fatal("GORM naming strategy is not configured")
	}

	for _, test := range []struct {
		model        any
		databaseName string
	}{
		{model: model.User{}, databaseName: "user"},
		{model: model.Role{}, databaseName: "role"},
		{model: model.Permission{}, databaseName: "permission"},
		{model: model.UserHasRole{}, databaseName: "user_has_role"},
		{model: model.RoleHasPermission{}, databaseName: "role_has_permission"},
		{model: model.OIDCClient{}, databaseName: "oidc_client"},
		{model: model.OIDCClientRedirectURI{}, databaseName: "oidc_client_redirect_uri"},
		{model: model.OIDCClientPostLogoutRedirectURI{}, databaseName: "oidc_client_post_logout_redirect_uri"},
		{model: model.OIDCClientScope{}, databaseName: "oidc_client_scope"},
	} {
		modelName := reflect.TypeOf(test.model).Name()
		if got := namer.TableName(modelName); got != test.databaseName {
			t.Fatalf("%s table = %q, want %q", modelName, got, test.databaseName)
		}
	}

	field, exists := reflect.TypeOf(model.OIDCClientScope{}).FieldByName("OIDCClientID")
	if !exists {
		t.Fatal("OIDCClientScope has no OIDCClientID field")
	}
	if got := namer.ColumnName("", field.Name); got != "oidc_client_id" {
		t.Fatalf("OIDCClientID column = %q, want %q", got, "oidc_client_id")
	}
}

func TestDatabaseGORMClockAndManagedTimestampsUseUTC(t *testing.T) {
	ormConfig := databaseGORMConfig()
	assertUTCInstant(t, "NowFunc", ormConfig.NowFunc())
	ormConfig.DryRun = true
	database, err := gorm.Open(tests.DummyDialector{}, ormConfig)
	if err != nil {
		t.Fatalf("open dry-run GORM database: %v", err)
	}

	record := model.User{
		Username: "starter",
		Email:    "starter@example.com",
		Password: "password-hash",
	}
	if err := database.Create(&record).Error; err != nil {
		t.Fatalf("create dry-run record: %v", err)
	}
	assertUTCInstant(t, "CreatedAt", record.CreatedAt)
	if record.UpdatedAt == nil {
		t.Fatal("create did not populate UpdatedAt")
	}
	assertUTCInstant(t, "create UpdatedAt", *record.UpdatedAt)

	record.UpdatedAt = nil
	if err := database.Model(&record).Update("full_name", "UTC User").Error; err != nil {
		t.Fatalf("update dry-run record: %v", err)
	}
	if record.UpdatedAt == nil {
		t.Fatal("update did not populate UpdatedAt")
	}
	assertUTCInstant(t, "update UpdatedAt", *record.UpdatedAt)

	if err := database.Delete(&record).Error; err != nil {
		t.Fatalf("soft-delete dry-run record: %v", err)
	}
	if !record.DeletedAt.Valid {
		t.Fatal("soft delete did not populate DeletedAt")
	}
	assertUTCInstant(t, "DeletedAt", record.DeletedAt.Time)
}

func TestOpenDatabaseAppliesUTCMySQLConfiguration(t *testing.T) {
	baseOpener := registerContextDriver(t, func(context.Context) error { return nil })
	var gotDriverName string
	var gotDSN string
	opener := func(driverName, dsn string) (*sql.DB, error) {
		gotDriverName = driverName
		gotDSN = dsn
		return baseOpener(driverName, dsn)
	}

	database, err := openDatabaseWith(context.Background(), testDatabaseConfig(), opener)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	sqlDB, err := database.DB()
	if err != nil {
		t.Fatalf("get SQL database: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	if gotDriverName != "mysql" {
		t.Fatalf("driver name = %q, want mysql", gotDriverName)
	}
	assertUTCMySQLDSN(t, gotDSN)
}

func TestStartupDatabaseContextIsBoundedAndDerivedFromProcessContext(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.Background())
	ctx, cancelStartup := newStartupContext(parent)
	defer cancelStartup()

	deadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("startup database context has no deadline")
	}
	remaining := time.Until(deadline)
	if remaining <= 0 || remaining > startupDatabaseTimeout {
		t.Fatalf("startup deadline remaining = %v, want within (0, %v]", remaining, startupDatabaseTimeout)
	}

	cancelParent()
	select {
	case <-ctx.Done():
		if !errors.Is(ctx.Err(), context.Canceled) {
			t.Fatalf("startup context error = %v, want context.Canceled", ctx.Err())
		}
	case <-time.After(time.Second):
		t.Fatal("startup context did not inherit process cancellation")
	}
}

func TestOpenDatabasePassesSuppliedContextToPing(t *testing.T) {
	type contextKey struct{}
	ctx := context.WithValue(context.Background(), contextKey{}, "startup-value")
	var received context.Context
	var pingCalls atomic.Int32

	db, err := openDatabaseWith(ctx, testDatabaseConfig(), registerContextDriver(t, func(pingCtx context.Context) error {
		pingCalls.Add(1)
		received = pingCtx
		return nil
	}))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get SQL database: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	if received != ctx {
		t.Fatal("PingContext did not receive the supplied startup context")
	}
	if got := received.Value(contextKey{}); got != "startup-value" {
		t.Fatalf("PingContext context value = %v, want startup-value", got)
	}
	if got := pingCalls.Load(); got != 1 {
		t.Fatalf("ping calls = %d, want exactly 1", got)
	}
}

func TestOpenDatabasePropagatesCancellationAndDeadline(t *testing.T) {
	tests := []struct {
		name       string
		newContext func() (context.Context, context.CancelFunc)
		cancel     bool
		want       error
	}{
		{
			name: "cancellation",
			newContext: func() (context.Context, context.CancelFunc) {
				return context.WithCancel(context.Background())
			},
			cancel: true,
			want:   context.Canceled,
		},
		{
			name: "deadline",
			newContext: func() (context.Context, context.CancelFunc) {
				return context.WithTimeout(context.Background(), 200*time.Millisecond)
			},
			want: context.DeadlineExceeded,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := test.newContext()
			defer cancel()
			pingStarted := make(chan context.Context, 1)
			result := make(chan error, 1)
			opener := registerContextDriver(t, func(pingCtx context.Context) error {
				pingStarted <- pingCtx
				<-pingCtx.Done()
				return pingCtx.Err()
			})

			go func() {
				_, err := openDatabaseWith(ctx, testDatabaseConfig(), opener)
				result <- err
			}()

			var received context.Context
			select {
			case received = <-pingStarted:
			case <-time.After(time.Second):
				t.Fatal("database ping did not start")
			}
			if received != ctx {
				t.Fatal("database driver received a replacement context")
			}
			if test.cancel {
				cancel()
			}

			select {
			case err := <-result:
				if !errors.Is(err, test.want) {
					t.Fatalf("open database error = %v, want errors.Is(_, %v)", err, test.want)
				}
			case <-time.After(time.Second):
				t.Fatal("database ping did not stop after context completion")
			}
		})
	}
}

func testDatabaseConfig() *config.Config {
	return &config.Config{DB: &config.Database{DSN: "starter:secret@tcp(localhost:3306)/starter"}}
}

func assertUTCInstant(t *testing.T, name string, instant time.Time) {
	t.Helper()
	if instant.IsZero() {
		t.Fatalf("%s is zero", name)
	}
	if instant.Location() != time.UTC {
		t.Fatalf("%s location = %v, want UTC", name, instant.Location())
	}
}

func assertUTCMySQLDSN(t *testing.T, dsn string) {
	t.Helper()
	driverConfig, err := mysqldriver.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("parse opened MySQL DSN: %v", err)
	}
	if !driverConfig.ParseTime {
		t.Fatal("opened MySQL DSN does not enable parseTime")
	}
	if driverConfig.Loc != time.UTC {
		t.Fatalf("opened MySQL location = %v, want UTC", driverConfig.Loc)
	}
	if got := driverConfig.Params["time_zone"]; got != "'+00:00'" {
		t.Fatalf("opened MySQL session time_zone = %q, want %q", got, "'+00:00'")
	}
	if driverConfig.MultiStatements {
		t.Fatal("runtime MySQL connection has admin-only multi-statement capability")
	}
}

var contextDriverSequence atomic.Uint64

func registerContextDriver(t *testing.T, ping func(context.Context) error) sqlDatabaseOpener {
	t.Helper()
	driverName := fmt.Sprintf("startup-context-test-%d", contextDriverSequence.Add(1))
	sql.Register(driverName, &contextDriver{ping: ping})
	return func(_, _ string) (*sql.DB, error) {
		return sql.Open(driverName, "")
	}
}

type contextDriver struct {
	ping func(context.Context) error
}

func (driverInstance *contextDriver) Open(string) (driver.Conn, error) {
	return &contextConnection{ping: driverInstance.ping}, nil
}

type contextConnection struct {
	ping func(context.Context) error
}

func (connection *contextConnection) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare is not supported")
}

func (connection *contextConnection) Close() error { return nil }

func (connection *contextConnection) Begin() (driver.Tx, error) {
	return nil, errors.New("transactions are not supported")
}

func (connection *contextConnection) Ping(ctx context.Context) error {
	return connection.ping(ctx)
}

var (
	errStartup = errors.New("startup failed")
	errCleanup = errors.New("cleanup failed")
)
