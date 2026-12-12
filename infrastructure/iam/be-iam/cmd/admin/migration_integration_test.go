package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
	"time"

	"github.com/dessinyunyun/go-common/logging/zaplog"
	"github.com/dessinyunyun/iam/config"
	mysqldriver "github.com/go-sql-driver/mysql"
	migrater "github.com/golang-migrate/migrate/v4"
)

func TestMySQLProductionMigrationContract(t *testing.T) {
	rawDSN := os.Getenv("TEST_MYSQL_DSN")
	if rawDSN == "" {
		t.Skip("TEST_MYSQL_DSN is not set")
	}

	repositoryRoot := migrationRepositoryRoot(t)
	previousDirectory, err := os.Getwd()
	if err != nil {
		t.Fatalf("read working directory: %v", err)
	}
	if err := os.Chdir(repositoryRoot); err != nil {
		t.Fatalf("change to repository root: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previousDirectory); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	t.Run("fresh database and no change", func(t *testing.T) {
		dsn, databaseName := createDisposableMigrationDatabase(t, rawDSN)
		if err := runMigrationUp(t, dsn); err != nil {
			t.Fatalf("migrate fresh database: %v", err)
		}

		database := openMigrationTestDatabase(t, dsn)
		assertMigrationVersion(t, database, 11, false)
		assertUsersSchema(t, database, databaseName)
		assertIAMTables(t, database, databaseName)
		assertOIDCClientSchema(t, database, databaseName)

		// migrateWith intentionally treats golang-migrate's ErrNoChange as a
		// successful, idempotent deployment step. The version must remain clean.
		if err := runMigrationUp(t, dsn); err != nil {
			t.Fatalf("second migration up: %v", err)
		}
		assertMigrationVersion(t, database, 11, false)
	})

	t.Run("incompatible pre-existing table fails and remains dirty", func(t *testing.T) {
		dsn, _ := createDisposableMigrationDatabase(t, rawDSN)
		database := openMigrationTestDatabase(t, dsn)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := database.ExecContext(ctx, "CREATE TABLE user (id BIGINT PRIMARY KEY)"); err != nil {
			t.Fatalf("create incompatible users table: %v", err)
		}

		if err := runMigrationUp(t, dsn); err == nil {
			t.Fatal("migration silently accepted an incompatible pre-existing users table")
		}
		assertMigrationVersion(t, database, 1, true)

		err := runMigrationUp(t, dsn)
		var dirtyError migrater.ErrDirty
		if !errors.As(err, &dirtyError) {
			t.Fatalf("second migration error = %T %v, want migrate.ErrDirty", err, err)
		}
		if dirtyError.Version != 1 {
			t.Fatalf("dirty migration version = %d, want 1", dirtyError.Version)
		}
		assertMigrationVersion(t, database, 1, true)
	})
}

func migrationRepositoryRoot(t *testing.T) string {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve migration integration test path")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(filename), "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "db", "migration", "000001_users.up.sql")); err != nil {
		t.Fatalf("locate production migrations: %v", err)
	}
	return root
}

func runMigrationUp(t *testing.T, dsn string) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return migrateWith(
		ctx,
		&config.Config{DB: &config.Database{DSN: dsn}},
		zaplog.Wrap(nil),
		"up",
		"",
		sql.Open,
	)
}

var disposableMigrationDatabasePattern = regexp.MustCompile(`^be_rbac_migration_[0-9a-f]{16}$`)

func createDisposableMigrationDatabase(t *testing.T, rawDSN string) (string, string) {
	t.Helper()
	normalizedDSN, err := config.NormalizeMySQLDSN(rawDSN)
	if err != nil {
		t.Fatalf("normalize TEST_MYSQL_DSN: %v", err)
	}
	driverConfig, err := mysqldriver.ParseDSN(normalizedDSN)
	if err != nil {
		t.Fatalf("parse TEST_MYSQL_DSN: %v", err)
	}

	adminConfig := *driverConfig
	adminConfig.DBName = ""
	adminDatabase, err := sql.Open("mysql", adminConfig.FormatDSN())
	if err != nil {
		t.Fatalf("open MySQL administration connection: %v", err)
	}
	t.Cleanup(func() {
		if err := adminDatabase.Close(); err != nil {
			t.Errorf("close MySQL administration connection: %v", err)
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := adminDatabase.PingContext(ctx); err != nil {
		t.Fatalf("ping TEST_MYSQL_DSN server: %v", err)
	}

	databaseName := newDisposableMigrationDatabaseName(t)
	quotedName := quoteDisposableMigrationDatabase(t, databaseName)
	if _, err := adminDatabase.ExecContext(ctx, "CREATE DATABASE "+quotedName); err != nil {
		t.Fatalf("create disposable migration database %q: %v", databaseName, err)
	}
	t.Cleanup(func() {
		cleanupContext, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, err := adminDatabase.ExecContext(cleanupContext, "DROP DATABASE "+quotedName); err != nil {
			t.Errorf("drop disposable migration database %q: %v", databaseName, err)
		}
	})

	testConfig := *driverConfig
	testConfig.DBName = databaseName
	testConfig.MultiStatements = true
	return testConfig.FormatDSN(), databaseName
}

func newDisposableMigrationDatabaseName(t *testing.T) string {
	t.Helper()
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatalf("generate disposable database name: %v", err)
	}
	return "be_rbac_migration_" + hex.EncodeToString(suffix[:])
}

func quoteDisposableMigrationDatabase(t *testing.T, databaseName string) string {
	t.Helper()
	if !disposableMigrationDatabasePattern.MatchString(databaseName) {
		t.Fatalf("refuse unsafe disposable database name %q", databaseName)
	}
	return "`" + databaseName + "`"
}

func openMigrationTestDatabase(t *testing.T, dsn string) *sql.DB {
	t.Helper()
	database, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("open disposable migration database: %v", err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close disposable migration database: %v", err)
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := database.PingContext(ctx); err != nil {
		t.Fatalf("ping disposable migration database: %v", err)
	}
	return database
}

func assertMigrationVersion(t *testing.T, database *sql.DB, wantVersion int, wantDirty bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var (
		version int
		dirty   bool
	)
	if err := database.QueryRowContext(ctx, "SELECT version, dirty FROM schema_migrations").Scan(&version, &dirty); err != nil {
		t.Fatalf("read migration version: %v", err)
	}
	if version != wantVersion || dirty != wantDirty {
		t.Fatalf(
			"migration state = (version %d, dirty %t), want (%d, %t)",
			version,
			dirty,
			wantVersion,
			wantDirty,
		)
	}
}

func assertUsersSchema(t *testing.T, database *sql.DB, databaseName string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	columnRows, err := database.QueryContext(ctx, `
		SELECT column_name
		FROM information_schema.columns
		WHERE table_schema = ? AND table_name = 'user'
	`, databaseName)
	if err != nil {
		t.Fatalf("read users columns: %v", err)
	}
	columns := make(map[string]bool)
	for columnRows.Next() {
		var column string
		if err := columnRows.Scan(&column); err != nil {
			_ = columnRows.Close()
			t.Fatalf("scan users column: %v", err)
		}
		columns[column] = true
	}
	if err := columnRows.Close(); err != nil {
		t.Fatalf("close users column rows: %v", err)
	}
	if err := columnRows.Err(); err != nil {
		t.Fatalf("iterate users columns: %v", err)
	}
	wantColumns := []string{
		"id", "username", "email", "password",
		"created_at", "created_by", "updated_at", "updated_by",
		"deleted_at", "deleted_by",
	}
	for _, column := range wantColumns {
		if !columns[column] {
			t.Errorf("users column %q is missing; got %v", column, columns)
		}
	}

	indexRows, err := database.QueryContext(ctx, `
		SELECT index_name, non_unique
		FROM information_schema.statistics
		WHERE table_schema = ? AND table_name = 'user'
	`, databaseName)
	if err != nil {
		t.Fatalf("read users indexes: %v", err)
	}
	indexes := make(map[string]bool)
	for indexRows.Next() {
		var (
			name      string
			nonUnique bool
		)
		if err := indexRows.Scan(&name, &nonUnique); err != nil {
			_ = indexRows.Close()
			t.Fatalf("scan users index: %v", err)
		}
		indexes[name] = !nonUnique
	}
	if err := indexRows.Close(); err != nil {
		t.Fatalf("close users index rows: %v", err)
	}
	if err := indexRows.Err(); err != nil {
		t.Fatalf("iterate users indexes: %v", err)
	}
	wantIndexes := map[string]bool{
		"PRIMARY":             true,
		"uq_user_username":    true,
		"idx_user_email":      false,
		"idx_user_created_at": false,
		"idx_user_deleted_at": false,
	}
	for name, unique := range wantIndexes {
		gotUnique, ok := indexes[name]
		if !ok {
			t.Errorf("users index %q is missing; got %v", name, indexes)
			continue
		}
		if gotUnique != unique {
			t.Errorf("users index %q unique = %t, want %t", name, gotUnique, unique)
		}
	}
}

func assertIAMTables(t *testing.T, database *sql.DB, databaseName string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := database.QueryContext(ctx, `
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = ? AND table_type = 'BASE TABLE'
	`, databaseName)
	if err != nil {
		t.Fatalf("read IAM tables: %v", err)
	}
	defer rows.Close()

	tables := make(map[string]bool)
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			t.Fatalf("scan IAM table: %v", err)
		}
		tables[table] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate IAM tables: %v", err)
	}
	for _, table := range []string{
		"user", "refresh_token", "role", "permission",
		"user_has_role", "role_has_permission", "oidc_client",
		"oidc_client_redirect_uri", "oidc_client_post_logout_redirect_uri", "oidc_client_scope",
		"oidc_client_role", "oidc_client_permission", "oidc_client_role_has_permission",
		"user_has_oidc_client_role",
	} {
		if !tables[table] {
			t.Errorf("IAM table %q is missing; got %v", table, tables)
		}
	}
	if tables["products"] {
		t.Errorf("non-IAM products table exists; got %v", tables)
	}
}

func assertOIDCClientSchema(t *testing.T, database *sql.DB, databaseName string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var (
		columnType   string
		nullable     string
		collation    sql.NullString
		defaultValue sql.NullString
	)
	err := database.QueryRowContext(ctx, `
		SELECT column_type, is_nullable, collation_name, column_default
		FROM information_schema.columns
		WHERE table_schema = ?
		  AND table_name = 'oidc_client'
		  AND column_name = 'access_token_audience'
	`, databaseName).Scan(&columnType, &nullable, &collation, &defaultValue)
	if err != nil {
		t.Fatalf("read OIDC access-token audience column: %v", err)
	}
	if columnType != "varchar(200)" || nullable != "NO" || !collation.Valid || collation.String != "utf8mb4_bin" || defaultValue.Valid {
		t.Fatalf(
			"OIDC access-token audience column = (type %q, nullable %q, collation %q, default %#v)",
			columnType,
			nullable,
			collation.String,
			defaultValue,
		)
	}
}

func TestQuoteDisposableMigrationDatabaseRejectsUnexpectedTarget(t *testing.T) {
	if disposableMigrationDatabasePattern.MatchString("starter") {
		t.Fatal("broad database name unexpectedly passed disposable-name validation")
	}
	want := "`be_rbac_migration_0123456789abcdef`"
	if got := quoteDisposableMigrationDatabase(t, "be_rbac_migration_0123456789abcdef"); got != want {
		t.Fatalf("quoted disposable database = %q, want %q", got, want)
	}
}
