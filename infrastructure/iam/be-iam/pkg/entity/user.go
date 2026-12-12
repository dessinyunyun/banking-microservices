package entity

import (
	"time"

	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/model"
)

type UserDto struct {
	gormmodel.Fields
	Username string
	Password string
	Email    string
	Fullname string
	Roles    []RoleDto
}

type UserInputDto struct {
	Username string `json:"username" validate:"required"`
	Email    string `json:"email" validate:"email"`
	Password string `json:"password" validate:"required,min=6"`
	Fullname string `json:"fullname" validate:"omitempty"`
}

type UserUpdateInputDto struct {
	Username string `json:"username" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
}

func (i *UserInputDto) InputToDto() *UserDto {
	return &UserDto{
		Username: i.Username,
		Email:    i.Email,
		Password: i.Password,
		Fullname: i.Fullname,
	}
}

func (i *UserUpdateInputDto) InputToDto(id string) *UserDto {
	return &UserDto{
		Fields:   gormmodel.Fields{ID: id},
		Username: i.Username,
		Email:    i.Email,
	}
}

func (i *UserDto) DtoToModel() *model.User {
	if i == nil {
		return nil
	}
	return &model.User{
		Fields: gormmodel.Fields{
			ID: i.ID,
		},
		Username: i.Username,
		Password: i.Password,
		Email:    i.Email,
	}
}

func (i *UserDto) ModelToDto(m *model.User) *UserDto {
	if m == nil {
		return nil
	}

	i.Fields = m.Fields

	i.Username = m.Username
	i.Email = m.Email
	i.Password = m.Password
	i.Roles = make([]RoleDto, 0, len(m.UserHasRoles))
	for _, relation := range m.UserHasRoles {
		if relation.Role.ID != "" {
			i.Roles = append(i.Roles, *new(RoleDto).ModelToDto(&relation.Role))
		}
	}

	return i
}

type UserFilterDto struct {
	pagination.Params
	ID          string   `json:"id" query:"id" validate:"omitempty,uuid"`
	IDs         []string `json:"ids" query:"ids" validate:"omitempty,dive,uuid"`
	Email       string   `json:"email" query:"email" validate:"omitempty"`
	Username    string   `json:"username" query:"username" validate:"omitempty"`
	CreatedFrom string   `json:"createdFrom" query:"createdFrom" validate:"omitempty,datetime=2006-01-02"`
	CreatedTo   string   `json:"createdTo" query:"createdTo" validate:"omitempty,datetime=2006-01-02"`
}

func (f *UserFilterDto) GenerateFilter() {
	if f.ID != "" {
		f.AddFilter(pagination.Filter{
			Field: "id",
			Op:    "eq",
			Value: f.ID,
		})
	}
	if f.Email != "" {
		f.AddFilter(pagination.Filter{
			Field: "email",
			Op:    "eq",
			Value: f.Email,
		})
	}
	if f.Username != "" {
		f.AddFilter(pagination.Filter{
			Field: "username",
			Op:    "eq",
			Value: f.Username,
		})
	}
	if f.CreatedFrom != "" {
		f.AddFilter(pagination.Filter{
			Field: "createdAt",
			Op:    "gte",
			Value: f.CreatedFrom + " 00:00:00",
		})
	}
	if f.CreatedTo != "" {
		createdTo, err := time.Parse(time.DateOnly, f.CreatedTo)
		if err == nil {
			f.AddFilter(pagination.Filter{
				Field: "createdAt",
				Op:    "lt",
				Value: createdTo.AddDate(0, 0, 1).Format(time.DateOnly) + " 00:00:00",
			})
		}
	}

}
