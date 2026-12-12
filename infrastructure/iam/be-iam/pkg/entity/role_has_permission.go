package entity

import (
	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/model"
)

type RoleHasPermissionDto struct {
	gormmodel.Fields
	RoleID       string
	PermissionID string
	Permission   PermissionDto
	Role         RoleDto
}

type RoleHasPermissionInputDto struct {
	RoleID       string `json:"role_id" validate:"required,uuid"`
	PermissionID string `json:"permission_id" validate:"required,uuid"`
}

type ReplaceRolePermissionsInputDto struct {
	PermissionIDs []string `json:"permission_ids" validate:"omitempty,dive,uuid"`
}

func (i *RoleHasPermissionInputDto) InputToDto() *RoleHasPermissionDto {
	return &RoleHasPermissionDto{
		RoleID:       i.RoleID,
		PermissionID: i.PermissionID,
	}
}

func (r *RoleHasPermissionDto) DtoToModel() *model.RoleHasPermission {
	return &model.RoleHasPermission{
		Fields: gormmodel.Fields{
			ID: r.ID,
		},
		RoleID:       r.RoleID,
		PermissionID: r.PermissionID,
	}
}

func (i *RoleHasPermissionDto) ModelToDto(m *model.RoleHasPermission) *RoleHasPermissionDto {
	if m == nil {
		return nil
	}
	i.Fields = m.Fields
	i.RoleID = m.RoleID
	i.PermissionID = m.PermissionID
	i.Permission = *new(PermissionDto).ModelToDto(&m.Permission)
	i.Role = *new(RoleDto).ModelToDto(&m.Role)

	return i
}

type RoleHasPermissionFilterDto struct {
	pagination.Params
	RoleID  string   `json:"role_id" query:"role_id" validate:"omitempty"`
	RoleIDs []string `json:"role_ids" query:"role_ids" validate:"omitempty,dive"`
}

func (f *RoleHasPermissionFilterDto) GenerateFilter() {
	if f.RoleID != "" {
		f.AddFilter(pagination.Filter{
			Field: "role_id",
			Op:    "eq",
			Value: f.RoleID,
		})
	}

}
