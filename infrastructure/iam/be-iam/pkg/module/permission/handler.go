package permission

import (
	"net/http"

	requesttransport "github.com/dessinyunyun/go-common/fiberx/request"
	"github.com/dessinyunyun/go-common/fiberx/response"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/go-common/requestctx"
	"github.com/dessinyunyun/iam/pkg/adapter/presenter"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/gofiber/fiber/v3"
)

func GetAllHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(entity.PermissionFilterDto)
		if err := requesttransport.Query(c, req); err != nil {
			return err
		}

		paginationInfo, err := svc.FindAll(c.Context(), req)
		if err != nil {
			return err
		}

		return response.Send(c, http.StatusOK, presentPermissions(paginationInfo))
	}
}

func CreateHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(entity.PermissionInputDto)
		if err := requesttransport.Body(c, req); err != nil {
			return err
		}

		if _, err := svc.Create(c.Context(), req.InputToDto()); err != nil {
			return err
		}

		return response.Send(c, http.StatusCreated, nil)
	}
}

func GetPermissionByIDHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.IDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		foundPermission, err := svc.FindByID(c.Context(), params.ID)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusOK, new(presenter.PermissionResp).DtoToResp(foundPermission))
	}
}

func UpdateHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.IDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		req := new(entity.PermissionInputDto)
		if err := requesttransport.Body(c, req); err != nil {
			return err
		}
		updatedPermission, err := svc.Update(c.Context(), req.InputToDtoWithID(params.ID))
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusOK, new(presenter.PermissionResp).DtoToResp(updatedPermission))
	}
}

func DeleteHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.IDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := svc.Delete(c.Context(), params.ID); err != nil {
			return err
		}
		return response.Send(c, http.StatusNoContent, nil)
	}
}

func GetMyPermissionsHandler(svc Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(entity.PermissionFilterDto)
		if err := requesttransport.Query(c, req); err != nil {
			return err
		}

		req.RoleIDs, _ = requestctx.RoleIDs(c.Context())
		paginationInfo, err := svc.FindAll(c.Context(), req)
		if err != nil {
			return err
		}

		return response.Send(c, http.StatusOK, presentPermissions(paginationInfo))
	}
}

func presentPermissions(paginationInfo *pagination.Result[entity.PermissionDto]) *pagination.Result[presenter.PermissionResp] {
	return pagination.Map(paginationInfo, func(permission entity.PermissionDto) presenter.PermissionResp {
		return *new(presenter.PermissionResp).DtoToResp(&permission)
	})
}
