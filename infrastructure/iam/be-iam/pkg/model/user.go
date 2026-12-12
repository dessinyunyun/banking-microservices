package model

import gormmodel "github.com/dessinyunyun/go-common/gormx/model"

// User represents someone with access to our system
type User struct {
	gormmodel.Fields
	Username     string
	Email        string
	Password     string
	UserHasRoles []UserHasRole `gorm:"foreignKey:UserID"`
}
