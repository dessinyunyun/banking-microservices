package model

import gormmodel "github.com/dessinyunyun/go-common/gormx/model"

type UserHasRole struct {
	gormmodel.Fields
	UserID string
	User   User
	RoleID string
	Role   Role
}
