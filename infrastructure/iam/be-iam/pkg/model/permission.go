package model

import gormmodel "github.com/dessinyunyun/go-common/gormx/model"

// Role represents a role that can be assigned to a user
type Permission struct {
	gormmodel.Fields
	Name        string
	Module      string
	Description string
}
