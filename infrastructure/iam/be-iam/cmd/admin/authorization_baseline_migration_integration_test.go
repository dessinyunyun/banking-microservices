package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/dessinyunyun/go-common/logging/zaplog"
	"github.com/dessinyunyun/iam/config"
)

const (
	baselineSuperAdminRoleID = "30000000-0000-4000-8000-000000000001"
	historicalPermissionID   = "30000000-0000-4000-8000-000000000002"
	historicalGrantID        = "30000000-0000-4000-8000-000000000003"
)

type baselinePermissionDefinition struct {
	name        string
	module      string
	description string
}

var iamManagementPermissionBaseline = []baselinePermissionDefinition{
	{name: "application:read", module: "application", description: "Read registered OIDC applications"},
	{name: "application_role:read", module: "application_role", description: "Read application roles"},
	{name: "application_role:create", module: "application_role", description: "Create application roles"},
	{name: "application_role:update", module: "application_role", description: "Update application roles"},
	{name: "application_role:delete", module: "application_role", description: "Delete application roles"},
	{name: "application_permission:read", module: "application_permission", description: "Read application permissions"},
	{name: "application_permission:create", module: "application_permission", description: "Create application permissions"},
	{name: "application_permission:update", module: "application_permission", description: "Update application permissions"},
	{name: "application_permission:delete", module: "application_permission", description: "Delete application permissions"},
	{name: "application_authorization:assign", module: "application_authorization", description: "Assign application authorization"},
}

var inventoryPermissionNames = []string{
	"project:read", "project:create", "project:update", "project:delete",
	"task:read", "task:create", "task:update", "task:delete",
	"tag:read", "tag:create", "tag:update", "tag:delete",
	"project_settings:read", "project_settings:update",
	"project_tag:read", "project_tag:assign", "project_tag:remove",
	"warehouse:read", "warehouse:create",
}

func TestMySQLIAMAuthorizationBaselineMigration(t *testing.T) {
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

	t.Run("old database installs baseline and grants existing superadmin", func(t *testing.T) {
		dsn, _ := createDisposableMigrationDatabase(t, rawDSN)
		migrateAuthorizationBaselinePredecessor(t, dsn)
		database := openMigrationTestDatabase(t, dsn)
		insertLegacySuperAdminRole(t, database)

		if err := runMigrationUp(t, dsn); err != nil {
			t.Fatalf("apply authorization baseline migration: %v", err)
		}
		assertMigrationVersion(t, database, 10, false)
		assertIAMManagementBaseline(t, database, baselineSuperAdminRoleID)
	})

	t.Run("already seeded state remains duplicate safe", func(t *testing.T) {
		dsn, _ := createDisposableMigrationDatabase(t, rawDSN)
		migrateAuthorizationBaselinePredecessor(t, dsn)
		database := openMigrationTestDatabase(t, dsn)
		insertLegacySuperAdminRole(t, database)
		insertActiveIAMManagementBaseline(t, database, baselineSuperAdminRoleID)

		if err := runMigrationUp(t, dsn); err != nil {
			t.Fatalf("apply authorization baseline over seeded state: %v", err)
		}
		assertIAMManagementBaseline(t, database, baselineSuperAdminRoleID)
	})

	t.Run("soft deleted permission and grant preserve historical identity", func(t *testing.T) {
		dsn, _ := createDisposableMigrationDatabase(t, rawDSN)
		migrateAuthorizationBaselinePredecessor(t, dsn)
		database := openMigrationTestDatabase(t, dsn)
		insertLegacySuperAdminRole(t, database)
		insertHistoricalDeletedBaseline(t, database)

		if err := runMigrationUp(t, dsn); err != nil {
			t.Fatalf("apply authorization baseline over historical state: %v", err)
		}
		assertIAMManagementBaseline(t, database, baselineSuperAdminRoleID)
		assertHistoricalBaselineRestored(t, database)
	})

	t.Run("no superadmin installs permissions and later seed bootstraps once", func(t *testing.T) {
		dsn, _ := createDisposableMigrationDatabase(t, rawDSN)
		migrateAuthorizationBaselinePredecessor(t, dsn)
		database := openMigrationTestDatabase(t, dsn)

		if err := runMigrationUp(t, dsn); err != nil {
			t.Fatalf("apply authorization baseline without superadmin: %v", err)
		}
		assertIAMManagementBaseline(t, database, "")
		assertRowCount(t, database, 0, "SELECT COUNT(*) FROM role WHERE name = 'super_admin'")
		assertRowCount(t, database, 0, "SELECT COUNT(*) FROM user WHERE username = 'superadmin'")

		if err := runDevelopmentSeed(t, dsn); err != nil {
			t.Fatalf("seed clean migrated database: %v", err)
		}
		insertNormalIAMUser(t, database)
		if err := runDevelopmentSeed(t, dsn); err != nil {
			t.Fatalf("rerun development seed: %v", err)
		}

		var roleID, userID string
		scanBaselineRow(t, database, "SELECT id FROM role WHERE name = 'super_admin' AND deleted_at IS NULL", nil, &roleID)
		scanBaselineRow(t, database, "SELECT id FROM user WHERE username = 'superadmin' AND deleted_at IS NULL", nil, &userID)
		assertRowCount(t, database, 1, "SELECT COUNT(*) FROM role WHERE name = 'super_admin' AND deleted_at IS NULL")
		assertRowCount(t, database, 1, "SELECT COUNT(*) FROM user WHERE username = 'superadmin' AND deleted_at IS NULL")
		assertSeededSuperAdminAssignment(t, database, userID, roleID)
		assertIAMManagementBaseline(t, database, roleID)
		assertEffectiveIAMManagementPermissions(t, database, "superadmin", len(iamManagementPermissionBaseline))
		assertEffectiveIAMManagementPermissions(t, database, "normal-user", 0)
		assertInventoryAuthorizationSeed(t, database, "superadmin", len(inventoryPermissionNames))
		assertInventoryAuthorizationSeed(t, database, "normal-user", 0)

		softDeleteInventoryAuthorizationSeed(t, database)
		if err := runDevelopmentSeed(t, dsn); err != nil {
			t.Fatalf("restore soft-deleted Inventory authorization: %v", err)
		}
		if err := runDevelopmentSeed(t, dsn); err != nil {
			t.Fatalf("rerun seed after Inventory authorization restoration: %v", err)
		}
		assertInventoryAuthorizationSeed(t, database, "superadmin", len(inventoryPermissionNames))
		assertInventoryAuthorizationSeed(t, database, "normal-user", 0)

		execBaselineSQL(t, database, `
			UPDATE user_has_role
			SET deleted_by = 'test', deleted_at = CURRENT_TIMESTAMP
			WHERE user_id = ? AND role_id = ? AND deleted_at IS NULL
		`, userID, roleID)
		if err := runDevelopmentSeed(t, dsn); err != nil {
			t.Fatalf("restore soft-deleted superadmin assignment: %v", err)
		}
		if err := runDevelopmentSeed(t, dsn); err != nil {
			t.Fatalf("rerun seed after assignment restoration: %v", err)
		}
		assertSeededSuperAdminAssignment(t, database, userID, roleID)
		assertEffectiveIAMManagementPermissions(t, database, "superadmin", len(iamManagementPermissionBaseline))
		assertEffectiveIAMManagementPermissions(t, database, "normal-user", 0)
	})

	t.Run("non destructive down preserves authorization history", func(t *testing.T) {
		dsn, _ := createDisposableMigrationDatabase(t, rawDSN)
		migrateAuthorizationBaselinePredecessor(t, dsn)
		database := openMigrationTestDatabase(t, dsn)
		insertLegacySuperAdminRole(t, database)
		if err := runMigrationUp(t, dsn); err != nil {
			t.Fatalf("apply authorization baseline migration: %v", err)
		}

		if err := runMigrationDownOne(t, dsn); err != nil {
			t.Fatalf("downgrade authorization baseline migration: %v", err)
		}
		assertMigrationVersion(t, database, 9, false)
		assertIAMManagementBaseline(t, database, baselineSuperAdminRoleID)

		if err := runMigrationUp(t, dsn); err != nil {
			t.Fatalf("reapply authorization baseline migration: %v", err)
		}
		assertMigrationVersion(t, database, 10, false)
		assertIAMManagementBaseline(t, database, baselineSuperAdminRoleID)
	})
}

func assertInventoryAuthorizationSeed(t *testing.T, database *sql.DB, username string, expectedPermissionCount int) {
	t.Helper()
	assertRowCount(t, database, 1, `
		SELECT COUNT(*)
		FROM oidc_client_role application_role
		JOIN oidc_client application ON application.id = application_role.oidc_client_id
		WHERE application.client_id = 'inventory'
		  AND application.deleted_at IS NULL
		  AND application_role.name = 'inventory_admin'
		  AND application_role.deleted_at IS NULL
	`)

	arguments := make([]any, 0, len(inventoryPermissionNames)+1)
	arguments = append(arguments, username)
	placeholders := ""
	for index, permissionName := range inventoryPermissionNames {
		if index > 0 {
			placeholders += ", "
		}
		placeholders += "?"
		arguments = append(arguments, permissionName)
		assertRowCount(t, database, 1, `
			SELECT COUNT(*)
			FROM oidc_client_permission application_permission
			JOIN oidc_client application ON application.id = application_permission.oidc_client_id
			WHERE application.client_id = 'inventory'
			  AND application_permission.name = ?
			  AND application_permission.deleted_at IS NULL
		`, permissionName)
	}

	assertRowCount(t, database, expectedPermissionCount, fmt.Sprintf(`
		SELECT COUNT(DISTINCT application_permission.name)
		FROM user user_record
		JOIN user_has_oidc_client_role assignment
		  ON assignment.user_id = user_record.id AND assignment.deleted_at IS NULL
		JOIN oidc_client application
		  ON application.id = assignment.oidc_client_id
		 AND application.client_id = 'inventory'
		 AND application.deleted_at IS NULL
		JOIN oidc_client_role application_role
		  ON application_role.id = assignment.oidc_client_role_id
		 AND application_role.oidc_client_id = application.id
		 AND application_role.name = 'inventory_admin'
		 AND application_role.deleted_at IS NULL
		JOIN oidc_client_role_has_permission role_permission
		  ON role_permission.oidc_client_role_id = application_role.id
		 AND role_permission.deleted_at IS NULL
		JOIN oidc_client_permission application_permission
		  ON application_permission.id = role_permission.oidc_client_permission_id
		 AND application_permission.deleted_at IS NULL
		WHERE user_record.username = ?
		  AND user_record.deleted_at IS NULL
		  AND application_permission.name IN (%s)
	`, placeholders), arguments...)

	if username != "superadmin" {
		return
	}
	assertRowCount(t, database, 1, `
		SELECT COUNT(*)
		FROM user_has_oidc_client_role assignment
		JOIN user user_record ON user_record.id = assignment.user_id
		JOIN oidc_client application ON application.id = assignment.oidc_client_id
		JOIN oidc_client_role application_role ON application_role.id = assignment.oidc_client_role_id
		WHERE user_record.username = 'superadmin'
		  AND application.client_id = 'inventory'
		  AND application_role.name = 'inventory_admin'
		  AND assignment.deleted_at IS NULL
	`)

	assertRowCount(t, database, 1, `
		SELECT COUNT(*)
		FROM user_has_oidc_client_role assignment
		JOIN user user_record ON user_record.id = assignment.user_id
		JOIN oidc_client application ON application.id = assignment.oidc_client_id
		JOIN oidc_client_role application_role ON application_role.id = assignment.oidc_client_role_id
		WHERE user_record.username = 'superadmin'
		  AND application.client_id = 'inventory'
		  AND application_role.name = 'inventory_admin'
	`)
	assertRowCount(t, database, 1, `
		SELECT COUNT(*)
		FROM oidc_client_role application_role
		JOIN oidc_client application ON application.id = application_role.oidc_client_id
		WHERE application.client_id = 'inventory'
		  AND application_role.name = 'inventory_admin'
	`)
	for _, permissionName := range inventoryPermissionNames {
		assertRowCount(t, database, 1, `
			SELECT COUNT(*)
			FROM oidc_client_permission application_permission
			JOIN oidc_client application ON application.id = application_permission.oidc_client_id
			WHERE application.client_id = 'inventory'
			  AND application_permission.name = ?
		`, permissionName)
		assertRowCount(t, database, 1, `
			SELECT COUNT(*)
			FROM oidc_client_role_has_permission role_permission
			JOIN oidc_client_role application_role ON application_role.id = role_permission.oidc_client_role_id
			JOIN oidc_client application ON application.id = application_role.oidc_client_id
			JOIN oidc_client_permission application_permission ON application_permission.id = role_permission.oidc_client_permission_id
			WHERE application.client_id = 'inventory'
			  AND application_role.name = 'inventory_admin'
			  AND application_permission.name = ?
		`, permissionName)
	}
}

func softDeleteInventoryAuthorizationSeed(t *testing.T, database *sql.DB) {
	t.Helper()
	for _, statement := range []string{
		`UPDATE user_has_oidc_client_role assignment
		 JOIN oidc_client application ON application.id = assignment.oidc_client_id
		 SET assignment.deleted_at = CURRENT_TIMESTAMP, assignment.deleted_by = 'test'
		 WHERE application.client_id = 'inventory'`,
		`UPDATE oidc_client_role_has_permission role_permission
		 JOIN oidc_client_role application_role ON application_role.id = role_permission.oidc_client_role_id
		 JOIN oidc_client application ON application.id = application_role.oidc_client_id
		 SET role_permission.deleted_at = CURRENT_TIMESTAMP, role_permission.deleted_by = 'test'
		 WHERE application.client_id = 'inventory' AND application_role.name = 'inventory_admin'`,
		`UPDATE oidc_client_permission application_permission
		 JOIN oidc_client application ON application.id = application_permission.oidc_client_id
		 SET application_permission.deleted_at = CURRENT_TIMESTAMP, application_permission.deleted_by = 'test'
		 WHERE application.client_id = 'inventory' AND application_permission.name = 'warehouse:read'`,
		`UPDATE oidc_client_role application_role
		 JOIN oidc_client application ON application.id = application_role.oidc_client_id
		 SET application_role.deleted_at = CURRENT_TIMESTAMP, application_role.deleted_by = 'test'
		 WHERE application.client_id = 'inventory' AND application_role.name = 'inventory_admin'`,
	} {
		execBaselineSQL(t, database, statement)
	}
}

func migrateAuthorizationBaselinePredecessor(t *testing.T, dsn string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := migrateWith(
		ctx,
		&config.Config{DB: &config.Database{DSN: dsn}},
		zaplog.Wrap(nil),
		"up",
		strconv.Itoa(9),
		sql.Open,
	); err != nil {
		t.Fatalf("migrate database to version 9: %v", err)
	}
}

func runDevelopmentSeed(t *testing.T, dsn string) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return seedWith(
		ctx,
		&config.Config{DB: &config.Database{DSN: dsn}},
		zaplog.Wrap(nil),
		filepath.Join("db", "seed", "init.sql"),
		sql.Open,
	)
}

func runMigrationDownOne(t *testing.T, dsn string) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return migrateWith(
		ctx,
		&config.Config{DB: &config.Database{DSN: dsn}},
		zaplog.Wrap(nil),
		"down",
		"1",
		sql.Open,
	)
}

func insertLegacySuperAdminRole(t *testing.T, database *sql.DB) {
	t.Helper()
	execBaselineSQL(t, database, `
		INSERT INTO role (id, name, description, created_by, created_at)
		VALUES (?, 'super_admin', 'Full system access', 'bootstrap', '2024-01-02 03:04:05')
	`, baselineSuperAdminRoleID)
}

func insertActiveIAMManagementBaseline(t *testing.T, database *sql.DB, roleID string) {
	t.Helper()
	for index, definition := range iamManagementPermissionBaseline {
		permissionID := fmt.Sprintf("31000000-0000-4000-8000-%012x", index+1)
		relationID := fmt.Sprintf("32000000-0000-4000-8000-%012x", index+1)
		execBaselineSQL(t, database, `
			INSERT INTO permission (id, name, module, description, created_by, created_at)
			VALUES (?, ?, ?, ?, 'seed', '2024-01-02 03:04:05')
		`, permissionID, definition.name, definition.module, definition.description)
		execBaselineSQL(t, database, `
			INSERT INTO role_has_permission (id, role_id, permission_id, created_by, created_at)
			VALUES (?, ?, ?, 'seed', '2024-01-02 03:04:05')
		`, relationID, roleID, permissionID)
	}
}

func insertHistoricalDeletedBaseline(t *testing.T, database *sql.DB) {
	t.Helper()
	definition := iamManagementPermissionBaseline[0]
	execBaselineSQL(t, database, `
		INSERT INTO permission (
			id, name, module, description, created_by, created_at, deleted_by, deleted_at
		) VALUES (?, ?, ?, 'historical description', 'historical-creator',
			'2024-01-02 03:04:05', 'historical-deleter', '2024-02-03 04:05:06')
	`, historicalPermissionID, definition.name, definition.module)
	execBaselineSQL(t, database, `
		INSERT INTO role_has_permission (
			id, role_id, permission_id, created_by, created_at, deleted_by, deleted_at
		) VALUES (?, ?, ?, 'historical-grant-creator',
			'2024-01-02 03:04:05', 'historical-deleter', '2024-02-03 04:05:06')
	`, historicalGrantID, baselineSuperAdminRoleID, historicalPermissionID)
}

func insertNormalIAMUser(t *testing.T, database *sql.DB) {
	t.Helper()
	execBaselineSQL(t, database, `
		INSERT INTO user (id, username, password, email, created_by, created_at)
		VALUES (
			'30000000-0000-4000-8000-000000000004',
			'normal-user',
			'not-used-by-this-test',
			'normal-user@example.test',
			'test',
			CURRENT_TIMESTAMP
		)
	`)
}

func assertSeededSuperAdminAssignment(t *testing.T, database *sql.DB, userID, roleID string) {
	t.Helper()
	assertRowCount(t, database, 1, `
		SELECT COUNT(*)
		FROM user_has_role
		WHERE user_id = ? AND role_id = ? AND deleted_at IS NULL
	`, userID, roleID)
	assertRowCount(t, database, 1, `
		SELECT COUNT(*)
		FROM user_has_role
		WHERE user_id = ? AND role_id = ?
	`, userID, roleID)
}

func assertEffectiveIAMManagementPermissions(t *testing.T, database *sql.DB, username string, expected int) {
	t.Helper()
	permissionNames := make([]any, 0, len(iamManagementPermissionBaseline)+1)
	permissionNames = append(permissionNames, username)
	placeholders := ""
	for index, definition := range iamManagementPermissionBaseline {
		if index > 0 {
			placeholders += ", "
		}
		placeholders += "?"
		permissionNames = append(permissionNames, definition.name)
	}
	assertRowCount(t, database, expected, fmt.Sprintf(`
		SELECT COUNT(DISTINCT permission.name)
		FROM user user
		JOIN user_has_role user_role
		  ON user_role.user_id = user.id AND user_role.deleted_at IS NULL
		JOIN role role
		  ON role.id = user_role.role_id AND role.deleted_at IS NULL
		JOIN role_has_permission role_permission
		  ON role_permission.role_id = role.id AND role_permission.deleted_at IS NULL
		JOIN permission permission
		  ON permission.id = role_permission.permission_id AND permission.deleted_at IS NULL
		WHERE user.username = ?
		  AND user.deleted_at IS NULL
		  AND permission.name IN (%s)
	`, placeholders), permissionNames...)
}

func assertIAMManagementBaseline(t *testing.T, database *sql.DB, roleID string) {
	t.Helper()
	for _, definition := range iamManagementPermissionBaseline {
		assertRowCount(t, database, 1, `
			SELECT COUNT(*) FROM permission
			WHERE name = ? AND module = ? AND deleted_at IS NULL
		`, definition.name, definition.module)
		assertRowCount(t, database, 1, `
			SELECT COUNT(*) FROM permission
			WHERE name = ? AND module = ?
		`, definition.name, definition.module)
		if roleID == "" {
			continue
		}
		assertRowCount(t, database, 1, `
			SELECT COUNT(*)
			FROM role_has_permission relation
			JOIN permission permission ON permission.id = relation.permission_id
			WHERE relation.role_id = ?
			  AND permission.name = ?
			  AND permission.module = ?
			  AND relation.deleted_at IS NULL
		`, roleID, definition.name, definition.module)
		assertRowCount(t, database, 1, `
			SELECT COUNT(*)
			FROM role_has_permission relation
			JOIN permission permission ON permission.id = relation.permission_id
			WHERE relation.role_id = ?
			  AND permission.name = ?
			  AND permission.module = ?
		`, roleID, definition.name, definition.module)
	}
}

func assertHistoricalBaselineRestored(t *testing.T, database *sql.DB) {
	t.Helper()
	var (
		permissionID        string
		permissionCreatedBy string
		permissionCreatedAt time.Time
		relationID          string
		relationCreatedBy   string
		relationCreatedAt   time.Time
	)
	scanBaselineRow(t, database, `
		SELECT id, created_by, created_at
		FROM permission
		WHERE name = 'application:read' AND module = 'application' AND deleted_at IS NULL
	`, nil, &permissionID, &permissionCreatedBy, &permissionCreatedAt)
	scanBaselineRow(t, database, `
		SELECT id, created_by, created_at
		FROM role_has_permission
		WHERE role_id = ? AND permission_id = ? AND deleted_at IS NULL
	`, []any{baselineSuperAdminRoleID, historicalPermissionID}, &relationID, &relationCreatedBy, &relationCreatedAt)

	wantCreatedAt := time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC)
	if permissionID != historicalPermissionID || permissionCreatedBy != "historical-creator" || !permissionCreatedAt.Equal(wantCreatedAt) {
		t.Fatalf("restored permission identity/audit = (%q, %q, %v)", permissionID, permissionCreatedBy, permissionCreatedAt)
	}
	if relationID != historicalGrantID || relationCreatedBy != "historical-grant-creator" || !relationCreatedAt.Equal(wantCreatedAt) {
		t.Fatalf("restored grant identity/audit = (%q, %q, %v)", relationID, relationCreatedBy, relationCreatedAt)
	}
}

func execBaselineSQL(t *testing.T, database *sql.DB, statement string, arguments ...any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := database.ExecContext(ctx, statement, arguments...); err != nil {
		t.Fatalf("execute baseline fixture SQL: %v", err)
	}
}

func assertRowCount(t *testing.T, database *sql.DB, want int, query string, arguments ...any) {
	t.Helper()
	var got int
	scanBaselineRow(t, database, query, arguments, &got)
	if got != want {
		t.Fatalf("row count = %d, want %d", got, want)
	}
}

func scanBaselineRow(
	t *testing.T,
	database *sql.DB,
	query string,
	arguments []any,
	destinations ...any,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := database.QueryRowContext(ctx, query, arguments...).Scan(destinations...); err != nil {
		t.Fatalf("query baseline fixture row: %v", err)
	}
}
