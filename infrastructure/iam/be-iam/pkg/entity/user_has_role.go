package entity

import (
	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/model"
)

type UserHasRoleDto struct {
	gormmodel.Fields
	UserID string
	RoleID string
	Role   RoleDto
	User   UserDto
}

type UserHasRoleInputDto struct {
	UserID string `json:"user_id" validate:"required,uuid"`
	RoleID string `json:"role_id" validate:"required,uuid"`
}

type ReplaceUserRolesInputDto struct {
	RoleIDs []string `json:"role_ids" validate:"omitempty,dive,uuid"`
}

func (i *UserHasRoleInputDto) InputToDto() *UserHasRoleDto {
	return &UserHasRoleDto{
		UserID: i.UserID,
		RoleID: i.RoleID,
	}
}

func (i *UserHasRoleDto) DtoToModel() *model.UserHasRole {
	if i == nil {
		return nil
	}
	return &model.UserHasRole{
		Fields: gormmodel.Fields{
			ID: i.ID,
		},
		UserID: i.UserID,
		RoleID: i.RoleID,
	}
}

func (i *UserHasRoleDto) ModelToDto(m *model.UserHasRole) *UserHasRoleDto {
	if m == nil {
		return nil
	}

	i.Fields = m.Fields

	i.UserID = m.UserID
	i.RoleID = m.RoleID
	i.Role = *new(RoleDto).ModelToDto(&m.Role)
	i.User = *new(UserDto).ModelToDto(&m.User)

	return i
}

type UserHasRoleFilterDto struct {
	pagination.Params
	UserID string `json:"user_id" query:"user_id" validate:"omitempty"`
	RoleID string `json:"role_id" query:"role_id" validate:"omitempty"`
}

func (f *UserHasRoleFilterDto) GenerateFilter() {
	if f.UserID != "" {
		f.AddFilter(pagination.Filter{
			Field: "user_id",
			Op:    "eq",
			Value: f.UserID,
		})
	}
	if f.RoleID != "" {
		f.AddFilter(pagination.Filter{
			Field: "role_id",
			Op:    "eq",
			Value: f.RoleID,
		})
	}
}
