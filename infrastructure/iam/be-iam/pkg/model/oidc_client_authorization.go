package model

import gormmodel "github.com/dessinyunyun/go-common/gormx/model"

type OIDCClientRole struct {
	gormmodel.Fields
	OIDCClientID    string
	Name            string
	Description     string
	IsActive        bool
	PermissionCount int64 `gorm:"column:permission_count;->"`
}

type OIDCClientPermission struct {
	gormmodel.Fields
	OIDCClientID string
	Name         string
	Description  string
	IsActive     bool
	RoleCount    int64 `gorm:"column:role_count;->"`
}

type OIDCClientRoleHasPermission struct {
	gormmodel.Fields
	OIDCClientID           string
	OIDCClientRoleID       string
	OIDCClientPermissionID string
	Permission             OIDCClientPermission `gorm:"foreignKey:OIDCClientPermissionID"`
}

type UserHasOIDCClientRole struct {
	gormmodel.Fields
	OIDCClientID     string
	UserID           string
	OIDCClientRoleID string
	User             User           `gorm:"foreignKey:UserID"`
	Role             OIDCClientRole `gorm:"foreignKey:OIDCClientRoleID"`
}
