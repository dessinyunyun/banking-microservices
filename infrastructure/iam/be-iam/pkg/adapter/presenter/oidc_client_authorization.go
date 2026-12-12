package presenter

import "github.com/dessinyunyun/iam/pkg/entity"

type OIDCClientResp struct {
	MetaFields
	ClientID               string   `json:"clientId"`
	Name                   string   `json:"name"`
	IsActive               bool     `json:"isActive"`
	AccessTokenAudience    string   `json:"accessTokenAudience"`
	RedirectURIs           []string `json:"redirectUris"`
	PostLogoutRedirectURIs []string `json:"postLogoutRedirectUris"`
	AllowedScopes          []string `json:"allowedScopes"`
}

func OIDCClientToResp(value *entity.OIDCClient) *OIDCClientResp {
	if value == nil {
		return nil
	}
	return &OIDCClientResp{MetaFields: NewMetaFields(value.MetaFields), ClientID: value.ClientID, Name: value.Name,
		IsActive: value.IsActive, AccessTokenAudience: value.AccessTokenAudience,
		RedirectURIs: value.RedirectURIs, PostLogoutRedirectURIs: value.PostLogoutRedirectURIs, AllowedScopes: value.AllowedScopes}
}

type OIDCClientRoleResp struct {
	MetaFields
	OIDCClientID    string `json:"oidcClientId"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	IsActive        bool   `json:"isActive"`
	PermissionCount int64  `json:"permissionCount"`
}

func OIDCClientRoleToResp(value *entity.OIDCClientRole) *OIDCClientRoleResp {
	if value == nil {
		return nil
	}
	return &OIDCClientRoleResp{MetaFields: NewMetaFields(value.MetaFields), OIDCClientID: value.OIDCClientID,
		Name: value.Name, Description: value.Description, IsActive: value.IsActive, PermissionCount: value.PermissionCount}
}

type OIDCClientPermissionResp struct {
	MetaFields
	OIDCClientID string `json:"oidcClientId"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	IsActive     bool   `json:"isActive"`
	RoleCount    int64  `json:"roleCount"`
}

func OIDCClientPermissionToResp(value *entity.OIDCClientPermission) *OIDCClientPermissionResp {
	if value == nil {
		return nil
	}
	return &OIDCClientPermissionResp{MetaFields: NewMetaFields(value.MetaFields), OIDCClientID: value.OIDCClientID,
		Name: value.Name, Description: value.Description, IsActive: value.IsActive, RoleCount: value.RoleCount}
}

type OIDCClientRolePermissionResp struct {
	MetaFields
	OIDCClientID   string `json:"oidcClientId"`
	RoleID         string `json:"roleId"`
	PermissionID   string `json:"permissionId"`
	PermissionName string `json:"permissionName"`
}

func OIDCClientRolePermissionToResp(value *entity.OIDCClientRolePermission) *OIDCClientRolePermissionResp {
	if value == nil {
		return nil
	}
	return &OIDCClientRolePermissionResp{MetaFields: NewMetaFields(value.MetaFields), OIDCClientID: value.OIDCClientID,
		RoleID: value.RoleID, PermissionID: value.PermissionID, PermissionName: value.PermissionName}
}

type UserOIDCClientRoleAssignmentResp struct {
	MetaFields
	OIDCClientID string `json:"oidcClientId"`
	UserID       string `json:"userId"`
	Username     string `json:"username"`
	RoleID       string `json:"roleId"`
	RoleName     string `json:"roleName"`
}

func UserOIDCClientRoleAssignmentToResp(value *entity.UserOIDCClientRoleAssignment) *UserOIDCClientRoleAssignmentResp {
	if value == nil {
		return nil
	}
	return &UserOIDCClientRoleAssignmentResp{MetaFields: NewMetaFields(value.MetaFields), OIDCClientID: value.OIDCClientID,
		UserID: value.UserID, Username: value.Username, RoleID: value.RoleID, RoleName: value.RoleName}
}
