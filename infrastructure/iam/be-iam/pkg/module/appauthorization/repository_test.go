package appauthorization

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/entity"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestFindApplicationRolesSupportsNameAndDescriptionSearch(t *testing.T) {
	db, mock := newRepositoryTestDatabase(t)
	mock.ExpectQuery("SELECT count\\(\\*\\) FROM `oidc_client_role` WHERE oidc_client_id = \\? AND \\(\\(name LIKE \\? OR description LIKE \\?\\)\\) AND `oidc_client_role`\\.`deleted_at` IS NULL").
		WithArgs("client-1", "%viewer%", "%viewer%").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("(?s)SELECT oidc_client_role\\.\\*,.*FROM `oidc_client_role` WHERE oidc_client_id = \\? AND \\(\\(name LIKE \\? OR description LIKE \\?\\)\\) AND `oidc_client_role`\\.`deleted_at` IS NULL ORDER BY description asc LIMIT \\?").
		WithArgs("client-1", "%viewer%", "%viewer%", 20).
		WillReturnRows(sqlmock.NewRows([]string{"id", "oidc_client_id", "name", "description", "is_active", "permission_count"}).
			AddRow("role-1", "client-1", "project_viewer", "Read-only project access", true, 5))

	result, err := NewRepository(db).FindRoles(context.Background(), "client-1", &entity.OIDCClientAuthorizationFilter{
		Params: pagination.Params{Page: 1, Size: 20, Query: "viewer", SortBy: "description", SortDir: "asc"},
	})
	if err != nil {
		t.Fatalf("find application roles: %v", err)
	}
	if result.Count != 1 || len(result.Data) != 1 || result.Data[0].Name != "project_viewer" {
		t.Fatalf("application roles = %#v", result)
	}
}

func TestFindApplicationPermissionsSupportsNameAndDescriptionSearch(t *testing.T) {
	db, mock := newRepositoryTestDatabase(t)
	mock.ExpectQuery("SELECT count\\(\\*\\) FROM `oidc_client_permission` WHERE oidc_client_id = \\? AND \\(\\(name LIKE \\? OR description LIKE \\?\\)\\) AND `oidc_client_permission`\\.`deleted_at` IS NULL").
		WithArgs("client-1", "%project%", "%project%").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("(?s)SELECT oidc_client_permission\\.\\*,.*FROM `oidc_client_permission` WHERE oidc_client_id = \\? AND \\(\\(name LIKE \\? OR description LIKE \\?\\)\\) AND `oidc_client_permission`\\.`deleted_at` IS NULL ORDER BY description desc LIMIT \\?").
		WithArgs("client-1", "%project%", "%project%", 20).
		WillReturnRows(sqlmock.NewRows([]string{"id", "oidc_client_id", "name", "description", "is_active", "role_count"}).
			AddRow("permission-1", "client-1", "project:read", "Read projects", true, 1))

	result, err := NewRepository(db).FindPermissions(context.Background(), "client-1", &entity.OIDCClientAuthorizationFilter{
		Params: pagination.Params{Page: 1, Size: 20, Query: "project", SortBy: "description", SortDir: "desc"},
	})
	if err != nil {
		t.Fatalf("find application permissions: %v", err)
	}
	if result.Count != 1 || len(result.Data) != 1 || result.Data[0].Name != "project:read" {
		t.Fatalf("application permissions = %#v", result)
	}
}

func TestFindUserAuthorizationReturnsOnlyActiveClientScopedClaims(t *testing.T) {
	database, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("open sqlmock database: %v", err)
	}
	t.Cleanup(func() {
		mock.ExpectClose()
		if err := database.Close(); err != nil {
			t.Errorf("close sqlmock database: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("database expectations: %v", err)
		}
	})

	db, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      database,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{NamingStrategy: schema.NamingStrategy{
		SingularTable: true,
		NameReplacer:  strings.NewReplacer("OIDC", "Oidc"),
	}})
	if err != nil {
		t.Fatalf("open GORM database: %v", err)
	}

	mock.ExpectQuery(`(?s)SELECT DISTINCT.*FROM user_has_oidc_client_role assignments.*clients.client_id = \?.*clients.is_active = TRUE.*clients.deleted_at IS NULL.*roles.is_active = TRUE.*roles.deleted_at IS NULL.*role_permissions.deleted_at IS NULL.*permissions.is_active = TRUE.*permissions.deleted_at IS NULL.*assignments.user_id = \?.*assignments.deleted_at IS NULL.*ORDER BY roles.name, permissions.name`).
		WithArgs("project-a", "user-1").
		WillReturnRows(sqlmock.NewRows([]string{"role_id", "role_name", "permission_name"}).
			AddRow("role-project-admin", "project_admin", "project:create").
			AddRow("role-project-admin", "project_admin", "project:read").
			AddRow("role-project-viewer", "project_viewer", nil))

	authorization, err := NewRepository(db).FindUserAuthorization(context.Background(), "user-1", "project-a")
	if err != nil {
		t.Fatalf("find user authorization: %v", err)
	}
	if len(authorization.RoleIDs) != 2 || authorization.RoleIDs[0] != "role-project-admin" || authorization.RoleIDs[1] != "role-project-viewer" {
		t.Fatalf("role IDs = %v", authorization.RoleIDs)
	}
	if len(authorization.Roles) != 2 || authorization.Roles[0] != "project_admin" || authorization.Roles[1] != "project_viewer" {
		t.Fatalf("roles = %v", authorization.Roles)
	}
	if len(authorization.Permissions) != 2 || authorization.Permissions[0] != "project:create" || authorization.Permissions[1] != "project:read" {
		t.Fatalf("permissions = %v", authorization.Permissions)
	}
}

func TestCreateApplicationRoleRejectsAnActiveHistoricalRow(t *testing.T) {
	db, mock := newRepositoryTestDatabase(t)
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT \\* FROM `oidc_client_role` WHERE oidc_client_id = \\? AND name = \\? ORDER BY `oidc_client_role`.`id` LIMIT \\? FOR UPDATE").
		WithArgs("client-1", "project_admin", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "deleted_at"}).AddRow("role-1", nil))
	mock.ExpectRollback()

	_, err := NewRepository(db).CreateRole(context.Background(), &entity.OIDCClientRole{
		OIDCClientID: "client-1",
		Name:         "project_admin",
		IsActive:     true,
	})
	if !errors.Is(err, ErrAlreadyActive) {
		t.Fatalf("error = %v, want duplicate", err)
	}
}

func TestCreateApplicationRoleRestoresHistoricalRowAndPreservesIdentity(t *testing.T) {
	db, mock := newRepositoryTestDatabase(t)
	createdAt := time.Date(2026, time.August, 1, 1, 2, 3, 0, time.UTC)
	deletedAt := time.Date(2026, time.August, 2, 1, 2, 3, 0, time.UTC)
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT \\* FROM `oidc_client_role` WHERE oidc_client_id = \\? AND name = \\? ORDER BY `oidc_client_role`.`id` LIMIT \\? FOR UPDATE").
		WithArgs("client-1", "project_admin", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "oidc_client_id", "name", "created_at", "created_by", "deleted_at"}).
			AddRow("role-1", "client-1", "project_admin", createdAt, "creator-1", deletedAt))
	mock.ExpectExec("UPDATE `oidc_client_role` SET .* WHERE id = \\?").
		WithArgs(nil, nil, "restored", true, sqlmock.AnyArg(), "role-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectQuery("(?s)SELECT oidc_client_role\\.\\*,.*FROM `oidc_client_role` WHERE id = \\? AND `oidc_client_role`\\.`deleted_at` IS NULL ORDER BY `oidc_client_role`\\.`id` LIMIT \\?").
		WithArgs("role-1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "oidc_client_id", "name", "description", "is_active", "created_at", "created_by", "permission_count"}).
			AddRow("role-1", "client-1", "project_admin", "restored", true, createdAt, "creator-1", 0))

	restored, err := NewRepository(db).CreateRole(context.Background(), &entity.OIDCClientRole{
		OIDCClientID: "client-1",
		Name:         "project_admin",
		Description:  "restored",
		IsActive:     true,
	})
	if err != nil {
		t.Fatalf("restore role: %v", err)
	}
	if restored.ID != "role-1" || restored.CreatedBy != "creator-1" || !restored.CreatedAt.Equal(createdAt) {
		t.Fatalf("restored role did not preserve identity/audit: %#v", restored)
	}
}

func TestCreateApplicationPermissionRestoresHistoricalRowAndPreservesIdentity(t *testing.T) {
	db, mock := newRepositoryTestDatabase(t)
	createdAt := time.Date(2026, time.August, 1, 1, 2, 3, 0, time.UTC)
	deletedAt := time.Date(2026, time.August, 2, 1, 2, 3, 0, time.UTC)
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT \\* FROM `oidc_client_permission` WHERE oidc_client_id = \\? AND name = \\? ORDER BY `oidc_client_permission`.`id` LIMIT \\? FOR UPDATE").
		WithArgs("client-1", "project:read", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "oidc_client_id", "name", "created_at", "created_by", "deleted_at"}).
			AddRow("permission-1", "client-1", "project:read", createdAt, "creator-1", deletedAt))
	mock.ExpectExec("UPDATE `oidc_client_permission` SET .* WHERE id = \\?").
		WithArgs(nil, nil, "restored", true, sqlmock.AnyArg(), "permission-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectQuery("(?s)SELECT oidc_client_permission\\.\\*,.*FROM `oidc_client_permission` WHERE id = \\? AND `oidc_client_permission`\\.`deleted_at` IS NULL ORDER BY `oidc_client_permission`\\.`id` LIMIT \\?").
		WithArgs("permission-1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "oidc_client_id", "name", "description", "is_active", "created_at", "created_by", "role_count"}).
			AddRow("permission-1", "client-1", "project:read", "restored", true, createdAt, "creator-1", 0))

	restored, err := NewRepository(db).CreatePermission(context.Background(), &entity.OIDCClientPermission{
		OIDCClientID: "client-1",
		Name:         "project:read",
		Description:  "restored",
		IsActive:     true,
	})
	if err != nil {
		t.Fatalf("restore permission: %v", err)
	}
	if restored.ID != "permission-1" || restored.CreatedBy != "creator-1" || !restored.CreatedAt.Equal(createdAt) {
		t.Fatalf("restored permission did not preserve identity/audit: %#v", restored)
	}
}

func TestAssignRolePermissionRejectsAnActiveHistoricalRow(t *testing.T) {
	db, mock := newRepositoryTestDatabase(t)
	mock.ExpectBegin()
	expectRoleLock(mock)
	expectPermissionLock(mock)
	mock.ExpectQuery("SELECT \\* FROM `oidc_client_role_has_permission` WHERE oidc_client_id = \\? AND oidc_client_role_id = \\? AND oidc_client_permission_id = \\? ORDER BY `oidc_client_role_has_permission`.`id` LIMIT \\? FOR UPDATE").
		WithArgs("client-1", "role-1", "permission-1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "deleted_at"}).AddRow("relation-1", nil))
	mock.ExpectRollback()

	_, err := NewRepository(db).AssignRolePermission(context.Background(), "client-1", "role-1", "permission-1")
	if !errors.Is(err, ErrAlreadyActive) {
		t.Fatalf("error = %v, want duplicate", err)
	}
}

func TestAssignRolePermissionRestoresHistoricalRelationship(t *testing.T) {
	db, mock := newRepositoryTestDatabase(t)
	deletedAt := time.Date(2026, time.August, 2, 1, 2, 3, 0, time.UTC)
	mock.ExpectBegin()
	expectRoleLock(mock)
	expectPermissionLock(mock)
	mock.ExpectQuery("SELECT \\* FROM `oidc_client_role_has_permission` WHERE oidc_client_id = \\? AND oidc_client_role_id = \\? AND oidc_client_permission_id = \\? ORDER BY `oidc_client_role_has_permission`.`id` LIMIT \\? FOR UPDATE").
		WithArgs("client-1", "role-1", "permission-1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "oidc_client_id", "oidc_client_role_id", "oidc_client_permission_id", "deleted_at"}).
			AddRow("relation-1", "client-1", "role-1", "permission-1", deletedAt))
	mock.ExpectExec("UPDATE `oidc_client_role_has_permission` SET .* WHERE id = \\?").
		WithArgs(nil, nil, sqlmock.AnyArg(), "relation-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectQuery("SELECT \\* FROM `oidc_client_role_has_permission` WHERE id = \\? AND `oidc_client_role_has_permission`\\.`deleted_at` IS NULL ORDER BY `oidc_client_role_has_permission`\\.`id` LIMIT \\?").
		WithArgs("relation-1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "oidc_client_id", "oidc_client_role_id", "oidc_client_permission_id"}).
			AddRow("relation-1", "client-1", "role-1", "permission-1"))
	mock.ExpectQuery("SELECT \\* FROM `oidc_client_permission` WHERE `oidc_client_permission`\\.`id` = \\? AND `oidc_client_permission`\\.`deleted_at` IS NULL").
		WithArgs("permission-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow("permission-1", "project:read"))

	restored, err := NewRepository(db).AssignRolePermission(context.Background(), "client-1", "role-1", "permission-1")
	if err != nil {
		t.Fatalf("restore role permission: %v", err)
	}
	if restored.ID != "relation-1" || restored.PermissionName != "project:read" {
		t.Fatalf("restored relationship = %#v", restored)
	}
}

func TestAssignUserRoleRestoresHistoricalRelationship(t *testing.T) {
	db, mock := newRepositoryTestDatabase(t)
	deletedAt := time.Date(2026, time.August, 2, 1, 2, 3, 0, time.UTC)
	mock.ExpectBegin()
	expectRoleLock(mock)
	mock.ExpectQuery("SELECT `id` FROM `user` WHERE id = \\? AND `user`\\.`deleted_at` IS NULL ORDER BY `user`\\.`id` LIMIT \\? FOR UPDATE").
		WithArgs("user-1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("user-1"))
	mock.ExpectQuery("SELECT \\* FROM `user_has_oidc_client_role` WHERE oidc_client_id = \\? AND user_id = \\? AND oidc_client_role_id = \\? ORDER BY `user_has_oidc_client_role`.`id` LIMIT \\? FOR UPDATE").
		WithArgs("client-1", "user-1", "role-1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "oidc_client_id", "user_id", "oidc_client_role_id", "deleted_at"}).
			AddRow("assignment-1", "client-1", "user-1", "role-1", deletedAt))
	mock.ExpectExec("UPDATE `user_has_oidc_client_role` SET .* WHERE id = \\?").
		WithArgs(nil, nil, sqlmock.AnyArg(), "assignment-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectQuery("SELECT \\* FROM `user_has_oidc_client_role` WHERE id = \\? AND `user_has_oidc_client_role`\\.`deleted_at` IS NULL ORDER BY `user_has_oidc_client_role`\\.`id` LIMIT \\?").
		WithArgs("assignment-1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "oidc_client_id", "user_id", "oidc_client_role_id"}).
			AddRow("assignment-1", "client-1", "user-1", "role-1"))
	mock.ExpectQuery("SELECT \\* FROM `oidc_client_role` WHERE `oidc_client_role`\\.`id` = \\? AND `oidc_client_role`\\.`deleted_at` IS NULL").
		WithArgs("role-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow("role-1", "project_admin"))
	mock.ExpectQuery("SELECT \\* FROM `user` WHERE `user`\\.`id` = \\? AND `user`\\.`deleted_at` IS NULL").
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "username"}).AddRow("user-1", "superadmin"))

	restored, err := NewRepository(db).AssignUserRole(context.Background(), "client-1", "user-1", "role-1")
	if err != nil {
		t.Fatalf("restore user role: %v", err)
	}
	if restored.ID != "assignment-1" || restored.Username != "superadmin" || restored.RoleName != "project_admin" {
		t.Fatalf("restored assignment = %#v", restored)
	}
}

func newRepositoryTestDatabase(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	database, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("open sqlmock database: %v", err)
	}
	t.Cleanup(func() {
		mock.ExpectClose()
		if err := database.Close(); err != nil {
			t.Errorf("close sqlmock database: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("database expectations: %v", err)
		}
	})

	db, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      database,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{NamingStrategy: schema.NamingStrategy{
		SingularTable: true,
		NameReplacer:  strings.NewReplacer("OIDC", "Oidc"),
	}})
	if err != nil {
		t.Fatalf("open GORM database: %v", err)
	}
	return db, mock
}

func expectRoleLock(mock sqlmock.Sqlmock) {
	mock.ExpectQuery("SELECT `id` FROM `oidc_client_role` WHERE id = \\? AND oidc_client_id = \\? AND `oidc_client_role`\\.`deleted_at` IS NULL ORDER BY `oidc_client_role`\\.`id` LIMIT \\? FOR UPDATE").
		WithArgs("role-1", "client-1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("role-1"))
}

func expectPermissionLock(mock sqlmock.Sqlmock) {
	mock.ExpectQuery("SELECT `id` FROM `oidc_client_permission` WHERE id = \\? AND oidc_client_id = \\? AND `oidc_client_permission`\\.`deleted_at` IS NULL ORDER BY `oidc_client_permission`\\.`id` LIMIT \\? FOR UPDATE").
		WithArgs("permission-1", "client-1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("permission-1"))
}

func TestDeleteRolePropagatesTransactionFailures(t *testing.T) {
	for _, stage := range []string{"begin", "callback", "commit"} {
		t.Run(stage, func(t *testing.T) {
			db, mock := newRepositoryTestDatabase(t)
			cause := errors.New("PRIVATE transaction error")
			if stage == "begin" {
				mock.ExpectBegin().WillReturnError(cause)
			} else {
				mock.ExpectBegin()
				if stage == "callback" {
					mock.ExpectQuery("SELECT").WillReturnError(cause)
					mock.ExpectRollback()
				} else {
					mock.ExpectQuery("SELECT").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("role"))
					for i := 0; i < 3; i++ {
						mock.ExpectExec("UPDATE").WillReturnResult(sqlmock.NewResult(0, 1))
					}
					mock.ExpectCommit().WillReturnError(cause)
				}
			}
			if err := NewRepository(db).DeleteRole(context.Background(), "role"); !errors.Is(err, cause) {
				t.Fatalf("cause lost: %v", err)
			}
		})
	}
}
