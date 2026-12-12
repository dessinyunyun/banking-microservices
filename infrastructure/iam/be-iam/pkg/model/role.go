package model

import gormmodel "github.com/dessinyunyun/go-common/gormx/model"

// Role represents a role that can be assigned to a user
type Role struct {
	gormmodel.Fields
	Name            string
	Description     string
	PermissionCount int64 `gorm:"column:permission_count;->"`
	UserCount       int64 `gorm:"column:user_count;->"`
}
