package presenter

import "github.com/dessinyunyun/iam/pkg/entity"

type UserHasRoleResp struct {
	ResponseFields
	UserID string   `json:"userID"`
	User   UserResp `json:"user"`
	RoleID string   `json:"roleID"`
	Role   RoleResp `json:"role"`
}

func (r *UserHasRoleResp) DtoToResp(dto *entity.UserHasRoleDto) *UserHasRoleResp {

	r.ResponseFields = responseFields(dto.Fields)

	r.UserID = dto.UserID
	r.User = *new(UserResp).DtoToResp(&dto.User)
	r.RoleID = dto.RoleID
	r.Role = *new(RoleResp).DtoToResp(&dto.Role)

	return r
}
