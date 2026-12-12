package role_has_permission

import (
	"net/http"

	requesttransport "github.com/dessinyunyun/go-common/fiberx/request"
	"github.com/dessinyunyun/go-common/fiberx/response"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/adapter/presenter"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/gofiber/fiber/v3"
)

func AssignRoleToPermissionHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(entity.RoleHasPermissionInputDto)
		if err := requesttransport.Body(c, req); err != nil {
			return err
		}

		if _, err := svc.Create(c.Context(), req.InputToDto()); err != nil {
			return err
		}

		return response.Send(c, http.StatusCreated, nil)
	}
}

func GetPermissionsByRoleIDHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.IDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}

		paginationInfo, err := svc.FindAll(c.Context(), &entity.RoleHasPermissionFilterDto{RoleID: params.ID})
		if err != nil {
			return err
		}
		resp := pagination.Map(paginationInfo, func(relation entity.RoleHasPermissionDto) presenter.RoleHasPermissionResp {
			return *new(presenter.RoleHasPermissionResp).DtoToResp(&relation)
		})
		return response.Send(c, http.StatusOK, resp)
	}
}

func ReplacePermissionsForRoleHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.IDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}

		req := new(entity.ReplaceRolePermissionsInputDto)
		if err := requesttransport.Body(c, req); err != nil {
			return err
		}
		if err := svc.ReplaceForRole(c.Context(), params.ID, req.PermissionIDs); err != nil {
			return err
		}
		return response.Send(c, http.StatusNoContent, nil)
	}
}
