package entity

import (
	"time"

	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	"github.com/dessinyunyun/iam/pkg/model"
	"github.com/golang-jwt/jwt/v5"
)

type AuthenticationDto struct {
	gormmodel.Fields
	AccessToken     string
	RefreshToken    string
	TokenType       string
	IsRevoked       bool
	ExpiredAt       time.Time
	UserAgent       string
	IPAddress       string
	UserDto         *UserDto
	UserHasRoleDto  []UserHasRoleDto
	PermissionRoles []RoleHasPermissionDto
}

type RegisterInput struct {
	Password string `json:"password" validate:"required"`
	Username string `json:"username" validate:"required"`
}

type LoginInput struct {
	Password   string `json:"password" validate:"required"`
	Identifier string `json:"identifier" validate:"required"`
	IPAddress  string `json:"-"`
	UserAgent  string `json:"-"`
}

type LogoutInput struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type RefreshTokenInput struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type CustomClaims struct {
	UserID  string
	RoleIDs []string
	jwt.RegisteredClaims
}

func (i *AuthenticationDto) InputToDto() *AuthenticationDto {
	return &AuthenticationDto{
		AccessToken:  i.AccessToken,
		RefreshToken: i.RefreshToken,
		TokenType:    i.TokenType,
		IsRevoked:    i.IsRevoked,
		ExpiredAt:    i.ExpiredAt,
		UserAgent:    i.UserAgent,
		IPAddress:    i.IPAddress,
		UserDto:      i.UserDto,
	}
}

func (i *AuthenticationDto) ModelToDto(m *model.RefreshToken) *AuthenticationDto {
	if m == nil {
		return nil
	}

	i.Fields = m.Fields
	i.AccessToken = ""
	i.RefreshToken = m.TokenHash
	i.ExpiredAt = m.ExpiredAt
	i.UserAgent = m.UserAgent
	i.IsRevoked = m.IsRevoked
	i.IPAddress = m.IPAddress

	return i
}

func (i *AuthenticationDto) DtoToModel() *model.RefreshToken {
	if i == nil || i.UserDto == nil {
		return nil
	}

	return &model.RefreshToken{
		Fields: gormmodel.Fields{
			ID: i.ID,
		},
		UserID:    i.UserDto.ID,
		TokenHash: i.RefreshToken,
		ExpiredAt: i.ExpiredAt,
		UserAgent: i.UserAgent,
		IPAddress: i.IPAddress,
		IsRevoked: i.IsRevoked,
	}
}

func (i *RegisterInput) InputRegisterToDtoUser() *UserDto {
	return &UserDto{
		Username: i.Username,
		Password: i.Password,
	}
}

func (i *AuthenticationDto) DtoToModelUser(m *model.User) *AuthenticationDto {
	if m == nil {
		return nil
	}
	i.UserDto = new(UserDto).ModelToDto(m)

	return i
}
