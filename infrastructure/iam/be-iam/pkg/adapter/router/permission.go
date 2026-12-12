package router

import (
	"github.com/dessinyunyun/iam/pkg/middleware"
	"github.com/dessinyunyun/iam/pkg/module/permission"
	"github.com/gofiber/fiber/v3"
)

func RegisterHandlersPermission(router fiber.Router, authMiddleware *middleware.AuthMiddleware, permissionMiddleware *middleware.PermissionMiddleware, svc permission.Service) {
	permissions := router.Group("/permissions", authMiddleware.Authenticate)
	permissions.Get("", permissionMiddleware.AuthorizeAny("permission:read", "role:assign_permission"), permission.GetAllHandler(svc))
	permissions.Post("", permissionMiddleware.Authorize("permission:create"), permission.CreateHandler(svc))
	permissions.Get("/:id", permissionMiddleware.Authorize("permission:read"), permission.GetPermissionByIDHandler(svc))
	permissions.Put("/:id", permissionMiddleware.Authorize("permission:update"), permission.UpdateHandler(svc))
	permissions.Delete("/:id", permissionMiddleware.Authorize("permission:delete"), permission.DeleteHandler(svc))

	myPermissions := router.Group("/me/permissions", authMiddleware.Authenticate)
	myPermissions.Get("", permission.GetMyPermissionsHandler(svc))
	myPermissions.Post("", permissionMiddleware.Authorize("permission:create"), permission.CreateHandler(svc))
}
