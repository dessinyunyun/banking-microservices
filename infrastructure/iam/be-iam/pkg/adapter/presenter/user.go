package presenter

import "github.com/dessinyunyun/iam/pkg/entity"

type UserResp struct {
	ResponseFields
	Username string     `json:"username"`
	Email    string     `json:"email"`
	Roles    []RoleResp `json:"roles"`
}

func (r *UserResp) DtoToResp(dto *entity.UserDto) *UserResp {

	r.ResponseFields = responseFields(dto.Fields)

	r.Username = dto.Username
	r.Email = dto.Email
	r.Roles = make([]RoleResp, len(dto.Roles))
	for index, role := range dto.Roles {
		r.Roles[index] = *new(RoleResp).DtoToResp(&role)
	}

	return r
}
