package entity

import (
	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/model"
)

type PermissionDto struct {
	gormmodel.Fields
	Name        string
	Module      string
	Description string
}

type PermissionInputDto struct {
	Name        string `json:"name" validate:"required"`
	Module      string `json:"module" validate:"required"`
	Description string `json:"description"`
}

func (i *PermissionInputDto) InputToDto() *PermissionDto {
	return &PermissionDto{
		Name:        i.Name,
		Module:      i.Module,
		Description: i.Description,
	}
}

func (i *PermissionInputDto) InputToDtoWithID(id string) *PermissionDto {
	permission := i.InputToDto()
	permission.ID = id
	return permission
}

func (i *PermissionDto) DtoToModel() *model.Permission {
	if i == nil {
		return nil
	}
	return &model.Permission{
		Fields: gormmodel.Fields{
			ID: i.ID,
		},
		Name:        i.Name,
		Module:      i.Module,
		Description: i.Description,
	}
}

func (i *PermissionDto) ModelToDto(m *model.Permission) *PermissionDto {
	if m == nil {
		return nil
	}

	i.Fields = m.Fields

	i.Name = m.Name
	i.Module = m.Module
	i.Description = m.Description
	return i
}

type PermissionFilterDto struct {
	pagination.Params
	RoleIDs []string `json:"role_ids" query:"role_ids" validate:"omitempty,dive,uuid"`
	Name    string   `json:"name" query:"name" validate:"omitempty"`
	Module  string   `json:"module" query:"module" validate:"omitempty"`
}

func (f *PermissionFilterDto) GenerateFilter() {
	if f.Name != "" {
		f.AddFilter(pagination.Filter{
			Field: "name",
			Op:    "eq",
			Value: f.Name,
		})
	}
	if f.Module != "" {
		f.AddFilter(pagination.Filter{
			Field: "module",
			Op:    "eq",
			Value: f.Module,
		})
	}
}
