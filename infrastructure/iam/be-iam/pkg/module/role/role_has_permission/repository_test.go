package role_has_permission

import (
	"context"
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestFindAllByRoleIDsReturnsMoreThanDefaultPageSize(t *testing.T) {
	database, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("open sqlmock: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	mock.ExpectQuery(`SELECT VERSION\(\)`).WillReturnRows(sqlmock.NewRows([]string{"VERSION()"}).AddRow("8.4.0"))
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: database}), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		t.Fatalf("open gorm: %v", err)
	}
	mock.MatchExpectationsInOrder(false)

	relationRows := sqlmock.NewRows([]string{"id", "role_id", "permission_id"})
	permissionRows := sqlmock.NewRows([]string{"id", "name", "module"})
	for index := 1; index <= 24; index++ {
		permissionID := fmt.Sprintf("permission-%02d", index)
		relationRows.AddRow(fmt.Sprintf("relation-%02d", index), "super-admin-role", permissionID)
		permissionRows.AddRow(permissionID, fmt.Sprintf("permission:%02d", index), "test")
	}
	relationRows.AddRow("application-read-relation", "super-admin-role", "application-read-permission")
	permissionRows.AddRow("application-read-permission", "application:read", "application")
	relationRows.AddRow("application-role-update-relation", "super-admin-role", "application-role-update-permission")
	permissionRows.AddRow("application-role-update-permission", "application_role:update", "application_role")

	mock.ExpectQuery("SELECT \\* FROM `permission` WHERE `permission`.`id` IN \\(.+\\) AND `permission`.`deleted_at` IS NULL").
		WillReturnRows(permissionRows)
	mock.ExpectQuery("SELECT \\* FROM `role` WHERE `role`.`id` = \\? AND `role`.`deleted_at` IS NULL").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow("super-admin-role", "super_admin"))
	mock.ExpectQuery("SELECT .* FROM `role_has_permission` JOIN role AS assigned_roles .* ORDER BY assigned_permissions.name ASC,role_has_permission.permission_id ASC,role_has_permission.role_id ASC$").
		WillReturnRows(relationRows)

	result, err := NewRepository(db).FindAllByRoleIDs(context.Background(), []string{"super-admin-role"})
	if err != nil {
		t.Fatalf("find all by role IDs: %v", err)
	}
	if len(result) != 26 {
		t.Fatalf("permission relation count = %d, want 26", len(result))
	}
	if result[24].Permission.Name != "application:read" {
		t.Fatalf("permission beyond item 20 = %q, want application:read", result[24].Permission.Name)
	}
	if result[25].Permission.Name != "application_role:update" {
		t.Fatalf("later application role permission = %q, want application_role:update", result[25].Permission.Name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("database expectations: %v", err)
	}
}
