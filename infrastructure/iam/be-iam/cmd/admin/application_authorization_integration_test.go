package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dessinyunyun/go-common/apperror"
	"github.com/dessinyunyun/go-common/logging/zaplog"
	"github.com/dessinyunyun/go-common/requestctx"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/module/appauthorization"
	"github.com/dessinyunyun/iam/pkg/module/oidcclient"
	"github.com/dessinyunyun/iam/pkg/module/user"
	mysqldriver "github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

const (
	integrationClientA = "10000000-0000-4000-8000-000000000001"
	integrationClientB = "10000000-0000-4000-8000-000000000002"
	integrationUser    = "10000000-0000-4000-8000-000000000003"
	integrationActorA  = "10000000-0000-4000-8000-000000000004"
	integrationActorB  = "10000000-0000-4000-8000-000000000005"
)

type managementIntegrationFixture struct {
	database      *sql.DB
	service       appauthorization.Service
	repository    appauthorization.Repository
	createContext context.Context
	updateContext context.Context
}

func TestMySQLApplicationAuthorizationManagementContract(t *testing.T) {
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

	fixture, databaseName := newManagementIntegrationFixture(t, rawDSN)
	var version string
	if err := fixture.database.QueryRow("SELECT VERSION()").Scan(&version); err != nil {
		t.Fatalf("read MySQL version: %v", err)
	}
	t.Logf("MySQL version: %s", version)

	var role *entity.OIDCClientRole
	if !t.Run("application role lifecycle", func(t *testing.T) {
		role = verifyRoleLifecycle(t, fixture)
	}) {
		return
	}

	var permission *entity.OIDCClientPermission
	if !t.Run("application permission lifecycle", func(t *testing.T) {
		permission = verifyPermissionLifecycle(t, fixture)
	}) {
		return
	}

	t.Run("role permission lifecycle and client ownership", func(t *testing.T) {
		verifyRolePermissionLifecycle(t, fixture, role, permission)
	})
	t.Run("user role lifecycle and client ownership", func(t *testing.T) {
		verifyUserRoleLifecycle(t, fixture, role)
	})
	t.Run("schema constraints and authorization boundary", func(t *testing.T) {
		verifyAuthorizationSchema(t, fixture.database, databaseName)
	})
	t.Run("concurrent assignments and parent deletion", func(t *testing.T) {
		verifyAuthorizationConcurrency(t, fixture)
	})
}

func newManagementIntegrationFixture(t *testing.T, rawDSN string) (*managementIntegrationFixture, string) {
	t.Helper()
	dsn, databaseName := createDisposableMigrationDatabase(t, rawDSN)
	if err := runMigrationUp(t, dsn); err != nil {
		t.Fatalf("migrate disposable authorization database: %v", err)
	}
	database := openMigrationTestDatabase(t, dsn)
	seedManagementIntegrationRecords(t, database)

	gormDatabase, err := gorm.Open(gormmysql.New(gormmysql.Config{
		Conn:                      database,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
			NameReplacer:  strings.NewReplacer("OIDC", "Oidc"),
		},
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		t.Fatalf("open management GORM database: %v", err)
	}

	clientService := oidcclient.NewService(oidcclient.NewRepository(gormDatabase))
	userService := user.NewService(&config.Config{}, zaplog.Wrap(nil), user.NewRepository(gormDatabase))
	repository := appauthorization.NewRepository(gormDatabase)
	service := appauthorization.NewService(repository, clientService, userService)
	return &managementIntegrationFixture{
		database:      database,
		service:       service,
		repository:    repository,
		createContext: requestctx.WithUserID(context.Background(), integrationActorA),
		updateContext: requestctx.WithUserID(context.Background(), integrationActorB),
	}, databaseName
}

func seedManagementIntegrationRecords(t *testing.T, database *sql.DB) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	statements := []struct {
		query string
		args  []any
	}{
		{
			query: `INSERT INTO oidc_client (id, client_id, access_token_audience, name, is_active, created_by) VALUES (?, ?, ?, ?, TRUE, 'test')`,
			args:  []any{integrationClientA, "integration-a", "integration-a-api", "Integration A"},
		},
		{
			query: `INSERT INTO oidc_client (id, client_id, access_token_audience, name, is_active, created_by) VALUES (?, ?, ?, ?, TRUE, 'test')`,
			args:  []any{integrationClientB, "integration-b", "integration-b-api", "Integration B"},
		},
		{
			query: `INSERT INTO user (id, username, email, password, created_by) VALUES (?, 'integration-user', 'integration@example.test', 'unused', 'test')`,
			args:  []any{integrationUser},
		},
	}
	for _, statement := range statements {
		if _, err := database.ExecContext(ctx, statement.query, statement.args...); err != nil {
			t.Fatalf("seed management integration record: %v", err)
		}
	}
}

func verifyRoleLifecycle(t *testing.T, fixture *managementIntegrationFixture) *entity.OIDCClientRole {
	t.Helper()
	input := &entity.OIDCClientRoleInput{Name: "integration_admin", Description: "created", IsActive: true}
	created, err := fixture.service.CreateRole(fixture.createContext, integrationClientA, input)
	if err != nil {
		t.Fatalf("create application role: %v", err)
	}
	if created.ID == "" || created.CreatedBy != integrationActorA || created.CreatedAt.IsZero() {
		t.Fatalf("unexpected create audit: %#v", created)
	}
	if _, err := fixture.service.CreateRole(fixture.createContext, integrationClientA, input); !errors.Is(err, apperror.EntityConflict) {
		t.Fatalf("duplicate role error = %v, want conflict", err)
	}

	if err := fixture.service.DeleteRole(fixture.updateContext, created.ID); err != nil {
		t.Fatalf("delete application role: %v", err)
	}
	assertDeletedAudit(t, fixture.database, "oidc_client_role", created.ID, integrationActorB)

	restored, err := fixture.service.CreateRole(fixture.updateContext, integrationClientA, &entity.OIDCClientRoleInput{
		Name: created.Name, Description: "restored", IsActive: true,
	})
	if err != nil {
		t.Fatalf("restore application role: %v", err)
	}
	if restored.ID != created.ID || restored.CreatedBy != created.CreatedBy || !restored.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("restored role changed identity/create audit: created=%#v restored=%#v", created, restored)
	}
	if restored.DeletedAt != nil || restored.DeletedBy != nil || restored.UpdatedBy == nil || *restored.UpdatedBy != integrationActorB {
		t.Fatalf("restored role audit = %#v", restored.MetaFields)
	}

	updated, err := fixture.service.UpdateRole(fixture.updateContext, restored.ID, &entity.OIDCClientRoleInput{
		Name: restored.Name, Description: "updated", IsActive: true,
	})
	if err != nil {
		t.Fatalf("update application role: %v", err)
	}
	if updated.UpdatedBy == nil || *updated.UpdatedBy != integrationActorB || updated.UpdatedAt == nil {
		t.Fatalf("role update audit = %#v", updated.MetaFields)
	}
	return updated
}

func verifyPermissionLifecycle(t *testing.T, fixture *managementIntegrationFixture) *entity.OIDCClientPermission {
	t.Helper()
	input := &entity.OIDCClientPermissionInput{Name: "integration:read", Description: "created", IsActive: true}
	created, err := fixture.service.CreatePermission(fixture.createContext, integrationClientA, input)
	if err != nil {
		t.Fatalf("create application permission: %v", err)
	}
	if created.ID == "" || created.CreatedBy != integrationActorA || created.CreatedAt.IsZero() {
		t.Fatalf("unexpected create audit: %#v", created)
	}
	if _, err := fixture.service.CreatePermission(fixture.createContext, integrationClientA, input); !errors.Is(err, apperror.EntityConflict) {
		t.Fatalf("duplicate permission error = %v, want conflict", err)
	}

	if err := fixture.service.DeletePermission(fixture.updateContext, created.ID); err != nil {
		t.Fatalf("delete application permission: %v", err)
	}
	assertDeletedAudit(t, fixture.database, "oidc_client_permission", created.ID, integrationActorB)

	restored, err := fixture.service.CreatePermission(fixture.updateContext, integrationClientA, &entity.OIDCClientPermissionInput{
		Name: created.Name, Description: "restored", IsActive: true,
	})
	if err != nil {
		t.Fatalf("restore application permission: %v", err)
	}
	if restored.ID != created.ID || restored.CreatedBy != created.CreatedBy || !restored.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("restored permission changed identity/create audit: created=%#v restored=%#v", created, restored)
	}
	if restored.DeletedAt != nil || restored.DeletedBy != nil || restored.UpdatedBy == nil || *restored.UpdatedBy != integrationActorB {
		t.Fatalf("restored permission audit = %#v", restored.MetaFields)
	}

	updated, err := fixture.service.UpdatePermission(fixture.updateContext, restored.ID, &entity.OIDCClientPermissionInput{
		Name: restored.Name, Description: "updated", IsActive: true,
	})
	if err != nil {
		t.Fatalf("update application permission: %v", err)
	}
	if updated.UpdatedBy == nil || *updated.UpdatedBy != integrationActorB || updated.UpdatedAt == nil {
		t.Fatalf("permission update audit = %#v", updated.MetaFields)
	}
	return updated
}

func verifyRolePermissionLifecycle(t *testing.T, fixture *managementIntegrationFixture, role *entity.OIDCClientRole, permission *entity.OIDCClientPermission) {
	t.Helper()
	assigned, err := fixture.service.AssignRolePermission(fixture.createContext, role.ID, permission.ID)
	if err != nil {
		t.Fatalf("assign role permission: %v", err)
	}
	if _, err := fixture.service.AssignRolePermission(fixture.createContext, role.ID, permission.ID); !errors.Is(err, apperror.EntityConflict) {
		t.Fatalf("duplicate role permission error = %v, want conflict", err)
	}

	otherPermission := createPermission(t, fixture, integrationClientB, "integration-b:read")
	if _, err := fixture.service.AssignRolePermission(fixture.createContext, role.ID, otherPermission.ID); !errors.Is(err, apperror.BadRequest) {
		t.Fatalf("cross-client role permission error = %v, want bad request", err)
	}
	assertCount(t, fixture.database, `SELECT COUNT(*) FROM oidc_client_role_has_permission WHERE oidc_client_role_id = ? AND oidc_client_permission_id = ? AND deleted_at IS NULL`, 0, role.ID, otherPermission.ID)

	if err := fixture.service.RemoveRolePermission(fixture.updateContext, role.ID, permission.ID); err != nil {
		t.Fatalf("remove role permission: %v", err)
	}
	restored, err := fixture.service.AssignRolePermission(fixture.updateContext, role.ID, permission.ID)
	if err != nil {
		t.Fatalf("restore role permission: %v", err)
	}
	if restored.ID != assigned.ID || restored.CreatedBy != assigned.CreatedBy || !restored.CreatedAt.Equal(assigned.CreatedAt) {
		t.Fatalf("restored role permission changed identity/create audit: assigned=%#v restored=%#v", assigned, restored)
	}

	if err := fixture.service.DeleteRole(fixture.updateContext, role.ID); err != nil {
		t.Fatalf("delete assigned role: %v", err)
	}
	assertCount(t, fixture.database, `SELECT COUNT(*) FROM oidc_client_role_has_permission WHERE id = ? AND deleted_at IS NULL`, 0, assigned.ID)
	restoredRole, err := fixture.service.CreateRole(fixture.updateContext, integrationClientA, &entity.OIDCClientRoleInput{Name: role.Name, Description: "restored parent", IsActive: true})
	if err != nil {
		t.Fatalf("restore assigned role: %v", err)
	}
	if restoredRole.ID != role.ID {
		t.Fatalf("restored role ID = %s, want %s", restoredRole.ID, role.ID)
	}
	assertCount(t, fixture.database, `SELECT COUNT(*) FROM oidc_client_role_has_permission WHERE id = ? AND deleted_at IS NULL`, 0, assigned.ID)

	secondPermission := createPermission(t, fixture, integrationClientA, "integration:delete-parent")
	secondRelation, err := fixture.service.AssignRolePermission(fixture.createContext, role.ID, secondPermission.ID)
	if err != nil {
		t.Fatalf("assign permission before parent deletion: %v", err)
	}
	if err := fixture.service.DeletePermission(fixture.updateContext, secondPermission.ID); err != nil {
		t.Fatalf("delete assigned permission: %v", err)
	}
	assertCount(t, fixture.database, `SELECT COUNT(*) FROM oidc_client_role_has_permission WHERE id = ? AND deleted_at IS NULL`, 0, secondRelation.ID)
	restoredPermission, err := fixture.service.CreatePermission(fixture.updateContext, integrationClientA, &entity.OIDCClientPermissionInput{Name: secondPermission.Name, IsActive: true})
	if err != nil {
		t.Fatalf("restore assigned permission: %v", err)
	}
	if restoredPermission.ID != secondPermission.ID {
		t.Fatalf("restored permission ID = %s, want %s", restoredPermission.ID, secondPermission.ID)
	}
	assertCount(t, fixture.database, `SELECT COUNT(*) FROM oidc_client_role_has_permission WHERE id = ? AND deleted_at IS NULL`, 0, secondRelation.ID)
}

func verifyUserRoleLifecycle(t *testing.T, fixture *managementIntegrationFixture, role *entity.OIDCClientRole) {
	t.Helper()
	assigned, err := fixture.service.AssignUserRole(fixture.createContext, integrationClientA, integrationUser, role.ID)
	if err != nil {
		t.Fatalf("assign user role: %v", err)
	}
	if _, err := fixture.service.AssignUserRole(fixture.createContext, integrationClientA, integrationUser, role.ID); !errors.Is(err, apperror.EntityConflict) {
		t.Fatalf("duplicate user role error = %v, want conflict", err)
	}

	otherRole := createRole(t, fixture, integrationClientB, "integration_b_viewer")
	if _, err := fixture.service.AssignUserRole(fixture.createContext, integrationClientA, integrationUser, otherRole.ID); !errors.Is(err, apperror.BadRequest) {
		t.Fatalf("cross-client user role error = %v, want bad request", err)
	}
	if _, err := fixture.service.AssignUserRole(fixture.createContext, integrationClientA, "10000000-0000-4000-8000-999999999999", role.ID); !errors.Is(err, apperror.EntityNotFound) {
		t.Fatalf("missing-user assignment error = %v, want not found", err)
	}

	if err := fixture.service.RemoveUserRoleAssignment(fixture.updateContext, integrationClientA, assigned.ID); err != nil {
		t.Fatalf("remove user role: %v", err)
	}
	restored, err := fixture.service.AssignUserRole(fixture.updateContext, integrationClientA, integrationUser, role.ID)
	if err != nil {
		t.Fatalf("restore user role: %v", err)
	}
	if restored.ID != assigned.ID || restored.CreatedBy != assigned.CreatedBy || !restored.CreatedAt.Equal(assigned.CreatedAt) {
		t.Fatalf("restored user role changed identity/create audit: assigned=%#v restored=%#v", assigned, restored)
	}
}

func verifyAuthorizationSchema(t *testing.T, database *sql.DB, databaseName string) {
	t.Helper()
	for _, table := range []string{
		"oidc_client_role", "oidc_client_permission", "oidc_client_role_has_permission", "user_has_oidc_client_role",
	} {
		for _, column := range []string{"id", "created_at", "created_by", "updated_at", "updated_by", "deleted_at", "deleted_by"} {
			assertCount(t, database, `SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = ? AND table_name = ? AND column_name = ?`, 1, databaseName, table, column)
		}
	}

	for _, index := range []string{
		"uq_oidc_client_role_client_name", "uq_oidc_client_permission_client_name",
		"uq_oidc_client_role_permission", "uq_user_oidc_client_role",
	} {
		assertCount(t, database, `SELECT COUNT(DISTINCT index_name) FROM information_schema.statistics WHERE table_schema = ? AND index_name = ? AND non_unique = 0`, 1, databaseName, index)
	}
	for _, constraint := range []string{
		"fk_oidc_client_role_client", "fk_oidc_client_permission_client",
		"fk_oidc_client_role_permission_role", "fk_oidc_client_role_permission_permission",
		"fk_user_oidc_client_role_user", "fk_user_oidc_client_role_role",
	} {
		assertCount(t, database, `SELECT COUNT(*) FROM information_schema.referential_constraints WHERE constraint_schema = ? AND constraint_name = ?`, 1, databaseName, constraint)
	}

	for _, table := range []string{"role", "permission", "user_has_role", "role_has_permission"} {
		assertCount(t, database, `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = ? AND table_name = ?`, 1, databaseName, table)
	}
	assertCount(t, database, `SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = ? AND table_name IN ('role', 'permission') AND column_name = 'oidc_client_id'`, 0, databaseName)

	assertMySQLConstraintError(t, database, 1062,
		`INSERT INTO oidc_client_role (id, oidc_client_id, name, is_active, created_by) VALUES
		 ('20000000-0000-4000-8000-000000000001', ?, 'schema_unique_role', TRUE, 'test'),
		 ('20000000-0000-4000-8000-000000000002', ?, 'schema_unique_role', TRUE, 'test')`,
		integrationClientA, integrationClientA,
	)
	assertMySQLConstraintError(t, database, 1062,
		`INSERT INTO oidc_client_permission (id, oidc_client_id, name, is_active, created_by) VALUES
		 ('20000000-0000-4000-8000-000000000003', ?, 'schema:unique', TRUE, 'test'),
		 ('20000000-0000-4000-8000-000000000004', ?, 'schema:unique', TRUE, 'test')`,
		integrationClientA, integrationClientA,
	)

	mustExec(t, database, `INSERT INTO oidc_client_role (id, oidc_client_id, name, is_active, created_by) VALUES (?, ?, 'schema_role_a', TRUE, 'test')`, "20000000-0000-4000-8000-000000000005", integrationClientA)
	mustExec(t, database, `INSERT INTO oidc_client_role (id, oidc_client_id, name, is_active, created_by) VALUES (?, ?, 'schema_role_b', TRUE, 'test')`, "20000000-0000-4000-8000-000000000006", integrationClientB)
	mustExec(t, database, `INSERT INTO oidc_client_permission (id, oidc_client_id, name, is_active, created_by) VALUES (?, ?, 'schema:permission:a', TRUE, 'test')`, "20000000-0000-4000-8000-000000000007", integrationClientA)
	mustExec(t, database, `INSERT INTO oidc_client_permission (id, oidc_client_id, name, is_active, created_by) VALUES (?, ?, 'schema:permission:b', TRUE, 'test')`, "20000000-0000-4000-8000-000000000008", integrationClientB)

	assertMySQLConstraintError(t, database, 1452,
		`INSERT INTO oidc_client_role_has_permission (id, oidc_client_id, oidc_client_role_id, oidc_client_permission_id, created_by) VALUES (?, ?, ?, ?, 'test')`,
		"20000000-0000-4000-8000-000000000009", integrationClientA,
		"20000000-0000-4000-8000-000000000005", "20000000-0000-4000-8000-000000000008",
	)
	mustExec(t, database,
		`INSERT INTO oidc_client_role_has_permission (id, oidc_client_id, oidc_client_role_id, oidc_client_permission_id, created_by) VALUES (?, ?, ?, ?, 'test')`,
		"20000000-0000-4000-8000-000000000010", integrationClientA,
		"20000000-0000-4000-8000-000000000005", "20000000-0000-4000-8000-000000000007",
	)
	assertMySQLConstraintError(t, database, 1062,
		`INSERT INTO oidc_client_role_has_permission (id, oidc_client_id, oidc_client_role_id, oidc_client_permission_id, created_by) VALUES (?, ?, ?, ?, 'test')`,
		"20000000-0000-4000-8000-000000000011", integrationClientA,
		"20000000-0000-4000-8000-000000000005", "20000000-0000-4000-8000-000000000007",
	)

	assertMySQLConstraintError(t, database, 1452,
		`INSERT INTO user_has_oidc_client_role (id, oidc_client_id, user_id, oidc_client_role_id, created_by) VALUES (?, ?, ?, ?, 'test')`,
		"20000000-0000-4000-8000-000000000012", integrationClientA, integrationUser,
		"20000000-0000-4000-8000-000000000006",
	)
	mustExec(t, database,
		`INSERT INTO user_has_oidc_client_role (id, oidc_client_id, user_id, oidc_client_role_id, created_by) VALUES (?, ?, ?, ?, 'test')`,
		"20000000-0000-4000-8000-000000000013", integrationClientA, integrationUser,
		"20000000-0000-4000-8000-000000000005",
	)
	assertMySQLConstraintError(t, database, 1062,
		`INSERT INTO user_has_oidc_client_role (id, oidc_client_id, user_id, oidc_client_role_id, created_by) VALUES (?, ?, ?, ?, 'test')`,
		"20000000-0000-4000-8000-000000000014", integrationClientA, integrationUser,
		"20000000-0000-4000-8000-000000000005",
	)
}

func verifyAuthorizationConcurrency(t *testing.T, fixture *managementIntegrationFixture) {
	t.Helper()
	for iteration := 0; iteration < 5; iteration++ {
		t.Run(fmt.Sprintf("assign permission versus delete role %d", iteration), func(t *testing.T) {
			role := createRole(t, fixture, integrationClientA, fmt.Sprintf("race_role_%d", iteration))
			permission := createPermission(t, fixture, integrationClientA, fmt.Sprintf("race:role:%d", iteration))
			runRace(t,
				func() error {
					_, err := fixture.service.AssignRolePermission(fixture.createContext, role.ID, permission.ID)
					return err
				},
				func() error { return fixture.service.DeleteRole(fixture.updateContext, role.ID) },
			)
			assertNoActiveAuthorizationOrphans(t, fixture.database)
		})

		t.Run(fmt.Sprintf("assign permission versus delete permission %d", iteration), func(t *testing.T) {
			role := createRole(t, fixture, integrationClientA, fmt.Sprintf("race_permission_role_%d", iteration))
			permission := createPermission(t, fixture, integrationClientA, fmt.Sprintf("race:permission:%d", iteration))
			runRace(t,
				func() error {
					_, err := fixture.service.AssignRolePermission(fixture.createContext, role.ID, permission.ID)
					return err
				},
				func() error { return fixture.service.DeletePermission(fixture.updateContext, permission.ID) },
			)
			assertNoActiveAuthorizationOrphans(t, fixture.database)
		})

		t.Run(fmt.Sprintf("assign user role versus delete role %d", iteration), func(t *testing.T) {
			role := createRole(t, fixture, integrationClientA, fmt.Sprintf("race_user_role_%d", iteration))
			runRace(t,
				func() error {
					_, err := fixture.service.AssignUserRole(fixture.createContext, integrationClientA, integrationUser, role.ID)
					return err
				},
				func() error { return fixture.service.DeleteRole(fixture.updateContext, role.ID) },
			)
			assertNoActiveAuthorizationOrphans(t, fixture.database)
		})
	}
}

func runRace(t *testing.T, first, second func() error) {
	t.Helper()
	start := make(chan struct{})
	errorsChannel := make(chan error, 2)
	var waitGroup sync.WaitGroup
	for _, operation := range []func() error{first, second} {
		waitGroup.Add(1)
		go func(operation func() error) {
			defer waitGroup.Done()
			<-start
			errorsChannel <- operation()
		}(operation)
	}
	close(start)
	waitGroup.Wait()
	close(errorsChannel)
	for err := range errorsChannel {
		if err == nil || errors.Is(err, apperror.EntityNotFound) {
			continue
		}
		t.Errorf("unexpected concurrent operation error: %v", err)
	}
}

func assertNoActiveAuthorizationOrphans(t *testing.T, database *sql.DB) {
	t.Helper()
	assertCount(t, database, `
		SELECT COUNT(*)
		FROM oidc_client_role_has_permission relation
		LEFT JOIN oidc_client_role role
		  ON role.id = relation.oidc_client_role_id
		 AND role.oidc_client_id = relation.oidc_client_id
		 AND role.deleted_at IS NULL
		LEFT JOIN oidc_client_permission permission
		  ON permission.id = relation.oidc_client_permission_id
		 AND permission.oidc_client_id = relation.oidc_client_id
		 AND permission.deleted_at IS NULL
		WHERE relation.deleted_at IS NULL
		  AND (role.id IS NULL OR permission.id IS NULL)
	`, 0)
	assertCount(t, database, `
		SELECT COUNT(*)
		FROM user_has_oidc_client_role assignment
		LEFT JOIN user user_record
		  ON user_record.id = assignment.user_id
		 AND user_record.deleted_at IS NULL
		LEFT JOIN oidc_client_role role
		  ON role.id = assignment.oidc_client_role_id
		 AND role.oidc_client_id = assignment.oidc_client_id
		 AND role.deleted_at IS NULL
		WHERE assignment.deleted_at IS NULL
		  AND (user_record.id IS NULL OR role.id IS NULL)
	`, 0)
}

func createRole(t *testing.T, fixture *managementIntegrationFixture, clientID, name string) *entity.OIDCClientRole {
	t.Helper()
	role, err := fixture.service.CreateRole(fixture.createContext, clientID, &entity.OIDCClientRoleInput{Name: name, IsActive: true})
	if err != nil {
		t.Fatalf("create role %q: %v", name, err)
	}
	return role
}

func createPermission(t *testing.T, fixture *managementIntegrationFixture, clientID, name string) *entity.OIDCClientPermission {
	t.Helper()
	permission, err := fixture.service.CreatePermission(fixture.createContext, clientID, &entity.OIDCClientPermissionInput{Name: name, IsActive: true})
	if err != nil {
		t.Fatalf("create permission %q: %v", name, err)
	}
	return permission
}

func assertDeletedAudit(t *testing.T, database *sql.DB, table, id, actor string) {
	t.Helper()
	if table != "oidc_client_role" && table != "oidc_client_permission" {
		t.Fatalf("refuse unexpected audit table %q", table)
	}
	var deletedAt sql.NullTime
	var deletedBy sql.NullString
	query := fmt.Sprintf("SELECT deleted_at, deleted_by FROM %s WHERE id = ?", table)
	if err := database.QueryRow(query, id).Scan(&deletedAt, &deletedBy); err != nil {
		t.Fatalf("read deleted audit from %s: %v", table, err)
	}
	if !deletedAt.Valid || !deletedBy.Valid || deletedBy.String != actor {
		t.Fatalf("deleted audit from %s = (%#v, %#v), want actor %q", table, deletedAt, deletedBy, actor)
	}
}

func assertCount(t *testing.T, database *sql.DB, query string, want int64, args ...any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var count int64
	if err := database.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		t.Fatalf("count query failed: %v", err)
	}
	if count != want {
		t.Fatalf("count = %d, want %d", count, want)
	}
}

func assertMySQLConstraintError(t *testing.T, database *sql.DB, number uint16, query string, args ...any) {
	t.Helper()
	_, err := database.Exec(query, args...)
	var mysqlError *mysqldriver.MySQLError
	if !errors.As(err, &mysqlError) || mysqlError.Number != number {
		t.Fatalf("constraint error = %T %v, want MySQL errno %d", err, err, number)
	}
}

func mustExec(t *testing.T, database *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := database.Exec(query, args...); err != nil {
		t.Fatalf("execute integration fixture statement: %v", err)
	}
}
