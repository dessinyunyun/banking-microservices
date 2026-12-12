package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/go-common/logging/zaplog"
	"github.com/dessinyunyun/iam/config"
	mysqldriver "github.com/go-sql-driver/mysql"
	migrater "github.com/golang-migrate/migrate/v4"
	databasestub "github.com/golang-migrate/migrate/v4/database/stub"
	"github.com/golang-migrate/migrate/v4/source"
	sourcestub "github.com/golang-migrate/migrate/v4/source/stub"
)

func TestWithManagedLoggerCleansUpAdminExitPaths(t *testing.T) {
	primaryError := errors.New("admin operation failed")
	cleanupError := errors.New("logger cleanup failed")

	tests := []struct {
		name    string
		primary error
		cleanup error
	}{
		{name: "normal exit"},
		{name: "operation error", primary: primaryError},
		{name: "cleanup error", cleanup: cleanupError},
		{name: "operation and cleanup errors", primary: primaryError, cleanup: cleanupError},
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
			if test.primary == nil && test.cleanup == nil {
				if result != nil {
					t.Fatalf("result = %v, want nil", result)
				}
				return
			}
			if test.primary != nil && !errors.Is(result, test.primary) {
				t.Fatalf("primary error was replaced: %v", result)
			}
			if test.cleanup != nil && !errors.Is(result, test.cleanup) {
				t.Fatalf("cleanup error was lost: %v", result)
			}
		})
	}
}

func TestRunDoesNotOpenLoggerForUsageError(t *testing.T) {
	result := run(context.Background(), []string{"admin"})
	if result == nil || result.Error() != usageError().Error() {
		t.Fatalf("run error = %v, want usage error", result)
	}
}

func TestSeedUsesOneCommandContextForDatabaseOperations(t *testing.T) {
	type contextKey struct{}
	ctx, cancel := context.WithTimeout(
		context.WithValue(context.Background(), contextKey{}, "command-value"),
		time.Second,
	)
	defer cancel()

	var received []context.Context
	connection := &adminContextConnection{
		ping: func(operationCtx context.Context) error {
			received = append(received, operationCtx)
			return nil
		},
		begin: func(operationCtx context.Context) (driver.Tx, error) {
			received = append(received, operationCtx)
			return adminTransaction{}, nil
		},
		exec: func(operationCtx context.Context) (driver.Result, error) {
			received = append(received, operationCtx)
			return driver.RowsAffected(1), nil
		},
	}
	seedPath := filepath.Join(t.TempDir(), "seed.sql")
	if err := os.WriteFile(seedPath, []byte("INSERT INTO user VALUES (1)"), 0o600); err != nil {
		t.Fatalf("write seed fixture: %v", err)
	}

	err := seedWith(
		ctx,
		&config.Config{DB: &config.Database{DSN: testMySQLDSN}},
		zaplog.Wrap(nil),
		seedPath,
		registerAdminContextDriver(t, connection),
	)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if len(received) != 3 {
		t.Fatalf("database context count = %d, want PingContext, BeginTx, and ExecContext", len(received))
	}
	for index, operationCtx := range received {
		if operationCtx != ctx {
			t.Fatalf("database operation %d received a replacement context", index)
		}
		if got := operationCtx.Value(contextKey{}); got != "command-value" {
			t.Fatalf("database operation %d context value = %v, want command-value", index, got)
		}
		if _, ok := operationCtx.Deadline(); !ok {
			t.Fatalf("database operation %d lost the command deadline", index)
		}
	}
}

func TestAdminOpenDatabaseAppliesUTCMySQLConfiguration(t *testing.T) {
	connection := &adminContextConnection{ping: func(context.Context) error { return nil }}
	baseOpener := registerAdminContextDriver(t, connection)
	var gotDriverName string
	var gotDSN string
	opener := func(driverName, dsn string) (*sql.DB, error) {
		gotDriverName = driverName
		gotDSN = dsn
		return baseOpener(driverName, dsn)
	}

	database, err := openDatabase(context.Background(), testMySQLDSN, opener)
	if err != nil {
		t.Fatalf("open admin database: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	if gotDriverName != "mysql" {
		t.Fatalf("driver name = %q, want mysql", gotDriverName)
	}
	driverConfig, err := mysqldriver.ParseDSN(gotDSN)
	if err != nil {
		t.Fatalf("parse opened MySQL DSN: %v", err)
	}
	if !driverConfig.ParseTime {
		t.Fatal("admin MySQL DSN does not enable parseTime")
	}
	if !driverConfig.MultiStatements {
		t.Fatal("admin MySQL DSN does not enable multiStatements for migration/seed SQL")
	}
	if driverConfig.Loc != time.UTC {
		t.Fatalf("admin MySQL location = %v, want UTC", driverConfig.Loc)
	}
	if got := driverConfig.Params["time_zone"]; got != "'+00:00'" {
		t.Fatalf("admin MySQL session time_zone = %q, want %q", got, "'+00:00'")
	}
}

func TestAdminPingPropagatesCancellationAndDeadline(t *testing.T) {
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
			connection := &adminContextConnection{ping: func(pingCtx context.Context) error {
				pingStarted <- pingCtx
				<-pingCtx.Done()
				return pingCtx.Err()
			}}
			opener := registerAdminContextDriver(t, connection)
			result := make(chan error, 1)
			go func() {
				db, err := openDatabase(ctx, testMySQLDSN, opener)
				if db != nil {
					_ = db.Close()
				}
				result <- err
			}()

			select {
			case received := <-pingStarted:
				if received != ctx {
					t.Fatal("admin database driver received a replacement context")
				}
			case <-time.After(time.Second):
				t.Fatal("admin database ping did not start")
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
				t.Fatal("admin database ping did not stop after context completion")
			}
		})
	}
}

func TestExecuteMigrationChecksCommandContextBeforeAndAfterLibraryCall(t *testing.T) {
	t.Run("before", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		calls := 0
		runner := migrationStub{up: func() error {
			calls++
			return nil
		}}

		err := executeMigration(ctx, runner, "up", "")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("migration error = %v, want context.Canceled", err)
		}
		if calls != 0 {
			t.Fatalf("migration calls = %d, want zero for canceled command", calls)
		}
	})

	t.Run("after", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		runner := migrationStub{up: func() error {
			cancel()
			return nil
		}}

		err := executeMigration(ctx, runner, "up", "")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("migration error = %v, want context.Canceled", err)
		}
	})
}

func TestExecuteMigrationUpAppliesFreshMigrationThenReportsNoChange(t *testing.T) {
	sourceDriver, err := sourcestub.WithInstance(nil, &sourcestub.Config{})
	if err != nil {
		t.Fatalf("create source stub: %v", err)
	}
	sourceInstance := sourceDriver.(*sourcestub.Stub)
	if ok := sourceInstance.Migrations.Append(&source.Migration{
		Version:    1,
		Identifier: "CREATE TABLE user (id VARCHAR(36) PRIMARY KEY)",
		Direction:  source.Up,
	}); !ok {
		t.Fatal("append migration fixture")
	}

	databaseDriver, err := databasestub.WithInstance(nil, &databasestub.Config{})
	if err != nil {
		t.Fatalf("create database stub: %v", err)
	}
	databaseInstance := databaseDriver.(*databasestub.Stub)
	migration, err := migrater.NewWithInstance("stub", sourceDriver, "stub", databaseDriver)
	if err != nil {
		t.Fatalf("create migration instance: %v", err)
	}
	t.Cleanup(func() {
		_, _ = migration.Close()
	})

	if err := executeMigration(context.Background(), migration, "up", ""); err != nil {
		t.Fatalf("fresh migration up: %v", err)
	}
	if databaseInstance.CurrentVersion != 1 || databaseInstance.IsDirty {
		t.Fatalf(
			"fresh migration state = (version %d, dirty %t), want (1, false)",
			databaseInstance.CurrentVersion,
			databaseInstance.IsDirty,
		)
	}
	if got := databaseInstance.MigrationSequence; len(got) != 1 {
		t.Fatalf("fresh migration executions = %d, want 1", len(got))
	}

	err = executeMigration(context.Background(), migration, "up", "")
	if !errors.Is(err, migrater.ErrNoChange) {
		t.Fatalf("second migration up error = %v, want ErrNoChange", err)
	}
	if databaseInstance.CurrentVersion != 1 || databaseInstance.IsDirty {
		t.Fatalf(
			"no-change migration state = (version %d, dirty %t), want (1, false)",
			databaseInstance.CurrentVersion,
			databaseInstance.IsDirty,
		)
	}
	if got := databaseInstance.MigrationSequence; len(got) != 1 {
		t.Fatalf("no-change migration executions = %d, want unchanged 1", len(got))
	}
}

func TestProductionMigrationFilesApplyInOrderWithDatabaseStub(t *testing.T) {
	migrationDirectory := filepath.ToSlash(filepath.Join(migrationRepositoryRoot(t), "db", "migration"))
	sourceDriver, err := source.Open("file://" + migrationDirectory)
	if err != nil {
		t.Fatalf("open production migration source: %v", err)
	}
	databaseDriver, err := databasestub.WithInstance(nil, &databasestub.Config{})
	if err != nil {
		_ = sourceDriver.Close()
		t.Fatalf("create database stub: %v", err)
	}
	databaseInstance := databaseDriver.(*databasestub.Stub)
	migration, err := migrater.NewWithInstance("file", sourceDriver, "stub", databaseDriver)
	if err != nil {
		_ = sourceDriver.Close()
		_ = databaseDriver.Close()
		t.Fatalf("create migration instance: %v", err)
	}
	t.Cleanup(func() {
		_, _ = migration.Close()
	})

	if err := executeMigration(context.Background(), migration, "up", ""); err != nil {
		t.Fatalf("apply production migrations to stub: %v", err)
	}
	if databaseInstance.CurrentVersion != 11 || databaseInstance.IsDirty {
		t.Fatalf(
			"production migration state = (version %d, dirty %t), want (11, false)",
			databaseInstance.CurrentVersion,
			databaseInstance.IsDirty,
		)
	}
	if len(databaseInstance.MigrationSequence) != 11 {
		t.Fatalf("production migration executions = %d, want 11", len(databaseInstance.MigrationSequence))
	}
	wantStatements := []string{
		"CREATE TABLE user",
		"CREATE TABLE refresh_token",
		"CREATE TABLE role",
		"CREATE TABLE permission",
		"CREATE TABLE user_has_role",
		"CREATE TABLE role_has_permission",
		"CREATE TABLE oidc_client",
		"ALTER TABLE oidc_client",
		"CREATE TABLE oidc_client_role",
		"CREATE TEMPORARY TABLE migration_000010_permission",
		"CHANGE COLUMN enabled is_active",
	}
	for index, wantStatement := range wantStatements {
		if !strings.Contains(databaseInstance.MigrationSequence[index], wantStatement) {
			t.Fatalf("version %d does not contain %q", index+1, wantStatement)
		}
	}
	if err := executeMigration(context.Background(), migration, "up", ""); !errors.Is(err, migrater.ErrNoChange) {
		t.Fatalf("second production up error = %v, want ErrNoChange", err)
	}
}

func TestApplicationAuthorizationMigrationEnforcesClientScopeAndUniqueNames(t *testing.T) {
	migrationPath := filepath.Join(
		migrationRepositoryRoot(t),
		"db",
		"migration",
		"000009_oidc_client_authorization.up.sql",
	)
	migrationSQL, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read application authorization migration: %v", err)
	}

	contract := string(migrationSQL)
	for _, required := range []string{
		"UNIQUE KEY uq_oidc_client_role_client_name (oidc_client_id, name)",
		"UNIQUE KEY uq_oidc_client_permission_client_name (oidc_client_id, name)",
		"FOREIGN KEY (oidc_client_id, oidc_client_role_id)",
		"REFERENCES oidc_client_role (oidc_client_id, id)",
		"FOREIGN KEY (oidc_client_id, oidc_client_permission_id)",
		"REFERENCES oidc_client_permission (oidc_client_id, id)",
		"UNIQUE KEY uq_user_oidc_client_role (oidc_client_id, user_id, oidc_client_role_id)",
	} {
		if !strings.Contains(contract, required) {
			t.Fatalf("application authorization migration is missing %q", required)
		}
	}
}

func TestExecuteMigrationDirtyStateFailsWithoutImplicitForce(t *testing.T) {
	sourceDriver, err := sourcestub.WithInstance(nil, &sourcestub.Config{})
	if err != nil {
		t.Fatalf("create source stub: %v", err)
	}
	databaseDriver, err := databasestub.WithInstance(nil, &databasestub.Config{})
	if err != nil {
		t.Fatalf("create database stub: %v", err)
	}
	databaseInstance := databaseDriver.(*databasestub.Stub)
	databaseInstance.CurrentVersion = 7
	databaseInstance.IsDirty = true
	migration, err := migrater.NewWithInstance("stub", sourceDriver, "stub", databaseDriver)
	if err != nil {
		t.Fatalf("create migration instance: %v", err)
	}
	t.Cleanup(func() {
		_, _ = migration.Close()
	})

	err = executeMigration(context.Background(), migration, "up", "")
	var dirtyError migrater.ErrDirty
	if !errors.As(err, &dirtyError) {
		t.Fatalf("dirty migration error = %T %v, want migrate.ErrDirty", err, err)
	}
	if dirtyError.Version != 7 {
		t.Fatalf("dirty migration version = %d, want 7", dirtyError.Version)
	}
	if databaseInstance.CurrentVersion != 7 || !databaseInstance.IsDirty {
		t.Fatalf(
			"dirty state after up = (version %d, dirty %t), want unchanged (7, true)",
			databaseInstance.CurrentVersion,
			databaseInstance.IsDirty,
		)
	}
	if got := databaseInstance.MigrationSequence; len(got) != 0 {
		t.Fatalf("dirty migration executions = %d, want zero", len(got))
	}
}

func TestExecuteMigrationReturnsLibraryErrorWithoutImplicitForce(t *testing.T) {
	migrationError := errors.New("migration SQL failed")
	forceCalls := 0
	runner := migrationStub{
		up: func() error { return migrationError },
		force: func(int) error {
			forceCalls++
			return nil
		},
	}

	err := executeMigration(context.Background(), runner, "up", "")
	if !errors.Is(err, migrationError) {
		t.Fatalf("migration error = %v, want original library error", err)
	}
	if forceCalls != 0 {
		t.Fatalf("implicit force calls = %d, want zero", forceCalls)
	}
}

func TestExecuteMigrationForceRequiresExplicitActionAndVersion(t *testing.T) {
	forceCalls := 0
	forcedVersion := 0
	runner := migrationStub{force: func(version int) error {
		forceCalls++
		forcedVersion = version
		return nil
	}}

	if err := executeMigration(context.Background(), runner, "force", ""); err == nil {
		t.Fatal("force without a version succeeded")
	}
	if forceCalls != 0 {
		t.Fatalf("force calls without a version = %d, want zero", forceCalls)
	}

	if err := executeMigration(context.Background(), runner, "force", "12"); err != nil {
		t.Fatalf("explicit force: %v", err)
	}
	if forceCalls != 1 || forcedVersion != 12 {
		t.Fatalf("explicit force calls/version = (%d, %d), want (1, 12)", forceCalls, forcedVersion)
	}
}

type migrationStub struct {
	steps func(int) error
	up    func() error
	drop  func() error
	force func(int) error
}

const testMySQLDSN = "starter:secret@tcp(localhost:3306)/starter"

func (stub migrationStub) Steps(steps int) error {
	if stub.steps == nil {
		return nil
	}
	return stub.steps(steps)
}
func (stub migrationStub) Up() error {
	if stub.up == nil {
		return nil
	}
	return stub.up()
}
func (stub migrationStub) Drop() error {
	if stub.drop == nil {
		return nil
	}
	return stub.drop()
}
func (stub migrationStub) Force(version int) error {
	if stub.force == nil {
		return nil
	}
	return stub.force(version)
}

var adminContextDriverSequence atomic.Uint64

func registerAdminContextDriver(t *testing.T, connection *adminContextConnection) sqlDatabaseOpener {
	t.Helper()
	driverName := fmt.Sprintf("admin-context-test-%d", adminContextDriverSequence.Add(1))
	sql.Register(driverName, &adminContextDriver{connection: connection})
	return func(_, _ string) (*sql.DB, error) {
		return sql.Open(driverName, "")
	}
}

type adminContextDriver struct {
	connection *adminContextConnection
}

func (driverInstance *adminContextDriver) Open(string) (driver.Conn, error) {
	return driverInstance.connection, nil
}

type adminContextConnection struct {
	ping  func(context.Context) error
	begin func(context.Context) (driver.Tx, error)
	exec  func(context.Context) (driver.Result, error)
}

func (connection *adminContextConnection) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare is not supported")
}

func (connection *adminContextConnection) Close() error { return nil }

func (connection *adminContextConnection) Begin() (driver.Tx, error) {
	return nil, errors.New("context-less transaction is not supported")
}

func (connection *adminContextConnection) Ping(ctx context.Context) error {
	return connection.ping(ctx)
}

func (connection *adminContextConnection) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
	return connection.begin(ctx)
}

func (connection *adminContextConnection) ExecContext(
	ctx context.Context,
	_ string,
	_ []driver.NamedValue,
) (driver.Result, error) {
	return connection.exec(ctx)
}

type adminTransaction struct{}

func (adminTransaction) Commit() error   { return nil }
func (adminTransaction) Rollback() error { return nil }
