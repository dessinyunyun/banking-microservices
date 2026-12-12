package presenter

import "github.com/dessinyunyun/iam/pkg/entity"

type RoleResp struct {
	ResponseFields
	Name            string `json:"name"`
	Description     string `json:"description"`
	PermissionCount int64  `json:"permissionCount"`
	UserCount       int64  `json:"userCount"`
}

func (r *RoleResp) DtoToResp(dto *entity.RoleDto) *RoleResp {

	r.ResponseFields = responseFields(dto.Fields)

	r.Name = dto.Name
	r.Description = dto.Description
	r.PermissionCount = dto.PermissionCount
	r.UserCount = dto.UserCount
	return r
}
