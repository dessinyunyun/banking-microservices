package model

import (
	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	"gorm.io/gorm"
)

type RoleHasPermission struct {
	gormmodel.Fields
	RoleID       string
	Role         Role
	PermissionID string
	Permission   Permission
}

func (*RoleHasPermission) GetPermission(db *gorm.DB) *gorm.DB {
	return db.Joins("INNER JOIN permission ON permission.id = role_has_permission.permission_id AND permission.deleted_at IS NULL")
}

func (*RoleHasPermission) GetRole(db *gorm.DB) *gorm.DB {
	return db.Joins("INNER JOIN role ON role.id = role_has_permission.role_id AND role.deleted_at IS NULL")
}
