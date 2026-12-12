package router

import (
	"github.com/dessinyunyun/iam/pkg/middleware"
	"github.com/dessinyunyun/iam/pkg/module/user"
	userhasrole "github.com/dessinyunyun/iam/pkg/module/user/user_has_role"
	"github.com/gofiber/fiber/v3"
)

func RegisterHandlersUser(router fiber.Router, authMiddleware *middleware.AuthMiddleware, permissionMiddleware *middleware.PermissionMiddleware, svc user.Service, userHasRoleService userhasrole.Service) {
	users := router.Group("/users", authMiddleware.Authenticate)

	users.Get("", permissionMiddleware.Authorize("user:read"), user.GetAllHandler(svc))
	users.Post("", permissionMiddleware.Authorize("user:create"), user.CreateHandler(svc))
	users.Get("/:id", permissionMiddleware.Authorize("user:read"), user.GetUserByIDHandler(svc))
	users.Put("/:id", permissionMiddleware.Authorize("user:update"), user.UpdateHandler(svc))
	users.Delete("/:id", permissionMiddleware.Authorize("user:delete"), user.DeleteHandler(svc))
	users.Get("/:id/roles", permissionMiddleware.Authorize("user:read"), userhasrole.GetUserRolesByUserID(userHasRoleService))
	users.Put("/:id/roles", permissionMiddleware.Authorize("user:assign_role"), userhasrole.ReplaceRolesForUserHandler(userHasRoleService))
	users.Post("/roles/assign", permissionMiddleware.Authorize("user:assign_role"), userhasrole.AssignRoleToUserHandler(userHasRoleService))
}
