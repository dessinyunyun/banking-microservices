package appauthorization

import (
	"net/http"

	requesttransport "github.com/dessinyunyun/go-common/fiberx/request"
	"github.com/dessinyunyun/go-common/fiberx/response"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/adapter/presenter"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/gofiber/fiber/v3"
)

func GetRolesHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.ClientIDParam)
		filter := new(entity.OIDCClientAuthorizationFilter)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := requesttransport.Query(c, filter); err != nil {
			return err
		}
		result, err := service.FindRoles(c.Context(), params.ClientID, filter)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusOK, pagination.Map(result, func(value entity.OIDCClientRole) presenter.OIDCClientRoleResp {
			return *presenter.OIDCClientRoleToResp(&value)
		}))
	}
}

func CreateRoleHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.ClientIDParam)
		input := new(entity.OIDCClientRoleInput)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := requesttransport.Body(c, input); err != nil {
			return err
		}
		created, err := service.CreateRole(c.Context(), params.ClientID, input)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusCreated, presenter.OIDCClientRoleToResp(created))
	}
}

func GetRoleHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.RoleIDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		found, err := service.FindRoleByID(c.Context(), params.RoleID)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusOK, presenter.OIDCClientRoleToResp(found))
	}
}

func UpdateRoleHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.RoleIDParam)
		input := new(entity.OIDCClientRoleInput)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := requesttransport.Body(c, input); err != nil {
			return err
		}
		updated, err := service.UpdateRole(c.Context(), params.RoleID, input)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusOK, presenter.OIDCClientRoleToResp(updated))
	}
}

func DeleteRoleHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.RoleIDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := service.DeleteRole(c.Context(), params.RoleID); err != nil {
			return err
		}
		return response.Send(c, http.StatusNoContent, nil)
	}
}

func GetPermissionsHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.ClientIDParam)
		filter := new(entity.OIDCClientAuthorizationFilter)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := requesttransport.Query(c, filter); err != nil {
			return err
		}
		result, err := service.FindPermissions(c.Context(), params.ClientID, filter)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusOK, pagination.Map(result, func(value entity.OIDCClientPermission) presenter.OIDCClientPermissionResp {
			return *presenter.OIDCClientPermissionToResp(&value)
		}))
	}
}

func CreatePermissionHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.ClientIDParam)
		input := new(entity.OIDCClientPermissionInput)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := requesttransport.Body(c, input); err != nil {
			return err
		}
		created, err := service.CreatePermission(c.Context(), params.ClientID, input)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusCreated, presenter.OIDCClientPermissionToResp(created))
	}
}

func GetPermissionHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.PermissionIDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		found, err := service.FindPermissionByID(c.Context(), params.PermissionID)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusOK, presenter.OIDCClientPermissionToResp(found))
	}
}

func UpdatePermissionHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.PermissionIDParam)
		input := new(entity.OIDCClientPermissionInput)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := requesttransport.Body(c, input); err != nil {
			return err
		}
		updated, err := service.UpdatePermission(c.Context(), params.PermissionID, input)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusOK, presenter.OIDCClientPermissionToResp(updated))
	}
}

func DeletePermissionHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.PermissionIDParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := service.DeletePermission(c.Context(), params.PermissionID); err != nil {
			return err
		}
		return response.Send(c, http.StatusNoContent, nil)
	}
}

func GetRolePermissionsHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.RoleIDParam)
		filter := new(entity.OIDCClientAuthorizationFilter)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := requesttransport.Query(c, filter); err != nil {
			return err
		}
		result, err := service.FindRolePermissions(c.Context(), params.RoleID, filter)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusOK, pagination.Map(result, func(value entity.OIDCClientRolePermission) presenter.OIDCClientRolePermissionResp {
			return *presenter.OIDCClientRolePermissionToResp(&value)
		}))
	}
}

func AssignRolePermissionHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.RoleIDParam)
		input := new(entity.OIDCClientRolePermissionInput)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := requesttransport.Body(c, input); err != nil {
			return err
		}
		assigned, err := service.AssignRolePermission(c.Context(), params.RoleID, input.PermissionID)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusCreated, presenter.OIDCClientRolePermissionToResp(assigned))
	}
}

func RemoveRolePermissionHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.RolePermissionParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := service.RemoveRolePermission(c.Context(), params.RoleID, params.PermissionID); err != nil {
			return err
		}
		return response.Send(c, http.StatusNoContent, nil)
	}
}

func GetUserRoleAssignmentsHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.ClientIDParam)
		filter := new(entity.OIDCClientAuthorizationFilter)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := requesttransport.Query(c, filter); err != nil {
			return err
		}
		result, err := service.FindUserRoleAssignments(c.Context(), params.ClientID, filter)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusOK, pagination.Map(result, func(value entity.UserOIDCClientRoleAssignment) presenter.UserOIDCClientRoleAssignmentResp {
			return *presenter.UserOIDCClientRoleAssignmentToResp(&value)
		}))
	}
}

func AssignUserRoleHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.ClientIDParam)
		input := new(entity.UserOIDCClientRoleAssignmentInput)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := requesttransport.Body(c, input); err != nil {
			return err
		}
		assigned, err := service.AssignUserRole(c.Context(), params.ClientID, input.UserID, input.RoleID)
		if err != nil {
			return err
		}
		return response.Send(c, http.StatusCreated, presenter.UserOIDCClientRoleAssignmentToResp(assigned))
	}
}

func RemoveUserRoleAssignmentHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		params := new(entity.ClientAssignmentParam)
		if err := requesttransport.URI(c, params); err != nil {
			return err
		}
		if err := service.RemoveUserRoleAssignment(c.Context(), params.ClientID, params.AssignmentID); err != nil {
			return err
		}
		return response.Send(c, http.StatusNoContent, nil)
	}
}
