package router

import (
	"github.com/dessinyunyun/iam/pkg/middleware"
	"github.com/dessinyunyun/iam/pkg/module/role"
	rolehaspermission "github.com/dessinyunyun/iam/pkg/module/role/role_has_permission"
	userhasrole "github.com/dessinyunyun/iam/pkg/module/user/user_has_role"
	"github.com/gofiber/fiber/v3"
)

func RegisterHandlersRole(router fiber.Router, authMiddleware *middleware.AuthMiddleware, permissionMiddleware *middleware.PermissionMiddleware, svc role.Service, roleHasPermissionService rolehaspermission.Service, userHasRoleService userhasrole.Service) {
	roles := router.Group("/roles", authMiddleware.Authenticate)
	roles.Get("", permissionMiddleware.AuthorizeAny("role:read", "user:assign_role"), role.GetAllHandler(svc))
	roles.Post("", permissionMiddleware.Authorize("role:create"), role.CreateHandler(svc))
	roles.Get("/:id", permissionMiddleware.Authorize("role:read"), role.GetRoleByIDHandler(svc))
	roles.Put("/:id", permissionMiddleware.Authorize("role:update"), role.UpdateRoleHandler(svc))
	roles.Delete("/:id", permissionMiddleware.Authorize("role:delete"), role.DeleteRoleHandler(svc))
	roles.Get("/:id/permissions", permissionMiddleware.Authorize("role:read"), rolehaspermission.GetPermissionsByRoleIDHandler(roleHasPermissionService))
	roles.Put("/:id/permissions", permissionMiddleware.Authorize("role:assign_permission"), rolehaspermission.ReplacePermissionsForRoleHandler(roleHasPermissionService))
	roles.Get("/:id/users", permissionMiddleware.Authorize("role:read"), userhasrole.GetUsersByRoleID(userHasRoleService))
	roles.Post("/permissions/assign", permissionMiddleware.Authorize("role:assign_permission"), rolehaspermission.AssignRoleToPermissionHandler(roleHasPermissionService))
}
