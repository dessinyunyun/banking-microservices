package entity

import (
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/model"
)

type OIDCClientFilter struct {
	pagination.Params
	IsActive *bool `json:"isActive" query:"isActive" validate:"omitempty"`
}

func (f *OIDCClientFilter) GenerateFilter() {
	if f.IsActive != nil {
		f.AddFilter(pagination.Filter{Field: "is_active", Op: pagination.OperatorEqual, Value: *f.IsActive})
	}
}

type OIDCClientRole struct {
	MetaFields
	OIDCClientID    string
	Name            string
	Description     string
	IsActive        bool
	PermissionCount int64
}

type OIDCClientRoleInput struct {
	Name        string `json:"name" validate:"required,max=100"`
	Description string `json:"description"`
	IsActive    bool   `json:"isActive"`
}

func (i *OIDCClientRoleInput) ToEntity(clientID string) *OIDCClientRole {
	return &OIDCClientRole{OIDCClientID: clientID, Name: i.Name, Description: i.Description, IsActive: i.IsActive}
}

func OIDCClientRoleFromModel(record *model.OIDCClientRole) *OIDCClientRole {
	if record == nil {
		return nil
	}
	return &OIDCClientRole{
		MetaFields: MetaFieldsFromModel(record.Fields), OIDCClientID: record.OIDCClientID,
		Name: record.Name, Description: record.Description, IsActive: record.IsActive,
		PermissionCount: record.PermissionCount,
	}
}

type OIDCClientPermission struct {
	MetaFields
	OIDCClientID string
	Name         string
	Description  string
	IsActive     bool
	RoleCount    int64
}

type OIDCClientPermissionInput struct {
	Name        string `json:"name" validate:"required,max=100"`
	Description string `json:"description"`
	IsActive    bool   `json:"isActive"`
}

func (i *OIDCClientPermissionInput) ToEntity(clientID string) *OIDCClientPermission {
	return &OIDCClientPermission{OIDCClientID: clientID, Name: i.Name, Description: i.Description, IsActive: i.IsActive}
}

func OIDCClientPermissionFromModel(record *model.OIDCClientPermission) *OIDCClientPermission {
	if record == nil {
		return nil
	}
	return &OIDCClientPermission{
		MetaFields: MetaFieldsFromModel(record.Fields), OIDCClientID: record.OIDCClientID,
		Name: record.Name, Description: record.Description, IsActive: record.IsActive, RoleCount: record.RoleCount,
	}
}

type OIDCClientAuthorizationFilter struct{ pagination.Params }

type OIDCClientRolePermission struct {
	MetaFields
	OIDCClientID   string
	RoleID         string
	PermissionID   string
	PermissionName string
}

type OIDCClientRolePermissionInput struct {
	PermissionID string `json:"permissionId" validate:"required,uuid"`
}

type UserOIDCClientRoleAssignment struct {
	MetaFields
	OIDCClientID string
	UserID       string
	Username     string
	RoleID       string
	RoleName     string
}

type UserOIDCClientRoleAssignmentInput struct {
	UserID string `json:"userId" validate:"required,uuid"`
	RoleID string `json:"roleId" validate:"required,uuid"`
}

type ClientIDParam struct {
	ClientID string `uri:"clientID" validate:"required,uuid"`
}
type RoleIDParam struct {
	RoleID string `uri:"roleID" validate:"required,uuid"`
}
type PermissionIDParam struct {
	PermissionID string `uri:"permissionID" validate:"required,uuid"`
}
type RolePermissionParam struct {
	RoleID       string `uri:"roleID" validate:"required,uuid"`
	PermissionID string `uri:"permissionID" validate:"required,uuid"`
}
type ClientAssignmentParam struct {
	ClientID     string `uri:"clientID" validate:"required,uuid"`
	AssignmentID string `uri:"assignmentID" validate:"required,uuid"`
}
