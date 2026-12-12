package user_has_role

import (
	"net/http"

	requesttransport "github.com/dessinyunyun/go-common/fiberx/request"
	"github.com/dessinyunyun/go-common/fiberx/response"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/adapter/presenter"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/gofiber/fiber/v3"
)

func AssignRoleToUserHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(entity.UserHasRoleInputDto)
		if err := requesttransport.Body(c, req); err != nil {
			return err
		}

		if _, err := svc.Create(c.Context(), req.InputToDto()); err != nil {
			return err
		}

		return response.Send(c, http.StatusCreated, nil)
	}
}

func GetUserRolesByUserID(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.IDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}

		req := &entity.UserHasRoleFilterDto{UserID: params.ID}
		paginationInfo, err := svc.FindAll(c.Context(), req)
		if err != nil {
			return err
		}

		resp := pagination.Map(paginationInfo, func(userRole entity.UserHasRoleDto) presenter.UserHasRoleResp {
			return *new(presenter.UserHasRoleResp).DtoToResp(&userRole)
		})

		return response.Send(c, http.StatusOK, resp)
	}
}

func GetUsersByRoleID(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.IDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}

		paginationInfo, err := svc.FindAll(c.Context(), &entity.UserHasRoleFilterDto{RoleID: params.ID})
		if err != nil {
			return err
		}

		resp := pagination.Map(paginationInfo, func(relation entity.UserHasRoleDto) presenter.UserHasRoleResp {
			return *new(presenter.UserHasRoleResp).DtoToResp(&relation)
		})
		return response.Send(c, http.StatusOK, resp)
	}
}

func ReplaceRolesForUserHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.IDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}

		req := new(entity.ReplaceUserRolesInputDto)
		if err := requesttransport.Body(c, req); err != nil {
			return err
		}
		if err := svc.ReplaceForUser(c.Context(), params.ID, req.RoleIDs); err != nil {
			return err
		}
		return response.Send(c, http.StatusNoContent, nil)
	}
}
