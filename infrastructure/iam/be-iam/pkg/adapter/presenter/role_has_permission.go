package presenter

import "github.com/dessinyunyun/iam/pkg/entity"

type RoleHasPermissionResp struct {
	ResponseFields
	RoleID       string         `json:"roleID"`
	PermissionID string         `json:"permissionID"`
	Permission   PermissionResp `json:"permission"`
}

func (r *RoleHasPermissionResp) DtoToResp(dto *entity.RoleHasPermissionDto) *RoleHasPermissionResp {
	r.ResponseFields = responseFields(dto.Fields)
	r.RoleID = dto.RoleID
	r.PermissionID = dto.PermissionID
	r.Permission = *new(PermissionResp).DtoToResp(&dto.Permission)
	return r
}
