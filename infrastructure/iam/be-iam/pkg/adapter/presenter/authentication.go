package presenter

import (
	"time"

	"github.com/dessinyunyun/iam/pkg/entity"
)

type AuthResp struct {
	User         *UserResp `json:"user,omitempty"`
	Roles        []string  `json:"roles,omitempty"`
	Permissions  []string  `json:"permissions,omitempty"`
	AccessToken  string    `json:"access_token,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	ExpiredAt    time.Time `json:"expired_at,omitempty"`
	TokenType    string    `json:"token_type,omitempty"`
}

func (r *AuthResp) DtoToResp(dto *entity.AuthenticationDto) *AuthResp {

	userHasRoleResps := make([]string, len(dto.UserHasRoleDto))
	if dto.UserHasRoleDto == nil {
		userHasRoleResps = []string{}
	} else {
		for i, userHasRoleDto := range dto.UserHasRoleDto {
			userHasRoleResps[i] = userHasRoleDto.Role.Name
		}
	}

	permissionRoles := make([]string, len(dto.PermissionRoles))
	if dto.PermissionRoles == nil {
		permissionRoles = []string{}
	} else {
		for i, permissionRole := range dto.PermissionRoles {
			permissionRoles[i] = permissionRole.Permission.Name
		}
	}

	var user *UserResp
	if dto.UserDto != nil {
		user = new(UserResp).DtoToResp(dto.UserDto)
	}

	return &AuthResp{
		User:         user,
		Roles:        userHasRoleResps,
		Permissions:  permissionRoles,
		AccessToken:  dto.AccessToken,
		RefreshToken: dto.RefreshToken,
		ExpiredAt:    dto.ExpiredAt,
		TokenType:    dto.TokenType,
	}
}
