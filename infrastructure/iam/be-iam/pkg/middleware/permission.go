package middleware

import (
	"errors"

	"github.com/dessinyunyun/go-common/apperror"
	"github.com/dessinyunyun/go-common/requestctx"
	permissionmodule "github.com/dessinyunyun/iam/pkg/module/permission"
	"github.com/gofiber/fiber/v3"
)

type PermissionMiddleware struct {
	permissionService permissionmodule.Service
}

func NewPermissionMiddleware(permissionService permissionmodule.Service) *PermissionMiddleware {
	return &PermissionMiddleware{permissionService: permissionService}
}

func (m *PermissionMiddleware) Authorize(permission string) fiber.Handler {
	return m.AuthorizeAny(permission)
}

func (m *PermissionMiddleware) AuthorizeAny(permissions ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		roleIDs, _ := requestctx.RoleIDs(c.Context())
		if len(roleIDs) == 0 {
			return apperror.Forbidden
		}

		for _, permission := range permissions {
			hasPermission, err := m.permissionService.HasForRoles(c.Context(), roleIDs, permission)
			if err != nil {
				return err
			}
			if hasPermission {
				return c.Next()
			}
		}

		const message = "required permission not granted"
		return apperror.Wrap(
			apperror.Forbidden,
			errors.New(message),
			apperror.WithPublicMessage(message),
		)
	}
}
