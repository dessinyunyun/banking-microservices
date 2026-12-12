package entity

import (
	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/model"
)

type RoleDto struct {
	gormmodel.Fields
	Name            string
	Description     string
	PermissionCount int64
	UserCount       int64
}

type RoleInputDto struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
}

func (i *RoleInputDto) InputToDto() *RoleDto {
	return &RoleDto{
		Name:        i.Name,
		Description: i.Description,
	}
}

func (i *RoleInputDto) InputToDtoWithID(id string) *RoleDto {
	role := i.InputToDto()
	role.ID = id
	return role
}

func (i *RoleDto) DtoToModel() *model.Role {
	if i == nil {
		return nil
	}
	return &model.Role{
		Fields: gormmodel.Fields{
			ID: i.ID,
		},
		Name:        i.Name,
		Description: i.Description,
	}
}

func (i *RoleDto) ModelToDto(m *model.Role) *RoleDto {
	if m == nil {
		return nil
	}

	i.Fields = m.Fields

	i.Name = m.Name
	i.Description = m.Description
	i.PermissionCount = m.PermissionCount
	i.UserCount = m.UserCount
	return i
}

type RoleFilterDto struct {
	pagination.Params
	Name string `json:"name" query:"name" validate:"omitempty"`
}

func (f *RoleFilterDto) GenerateFilter() {
	if f.Name != "" {
		f.AddFilter(pagination.Filter{
			Field: "name",
			Op:    "eq",
			Value: f.Name,
		})
	}
}
