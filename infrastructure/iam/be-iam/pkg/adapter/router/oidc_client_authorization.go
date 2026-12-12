package router

import (
	"github.com/dessinyunyun/iam/pkg/middleware"
	"github.com/dessinyunyun/iam/pkg/module/appauthorization"
	"github.com/dessinyunyun/iam/pkg/module/oidcclient"
	"github.com/gofiber/fiber/v3"
)

func RegisterHandlersOIDCClientAuthorization(router fiber.Router, auth *middleware.AuthMiddleware, permissions *middleware.PermissionMiddleware, clients oidcclient.Service, authorization appauthorization.Service) {
	applications := router.Group("/oidc-clients", auth.Authenticate)
	applications.Get("", permissions.Authorize("application:read"), oidcclient.GetAllHandler(clients))
	applications.Get("/:clientID", permissions.Authorize("application:read"), oidcclient.GetByIDHandler(clients))
	applications.Get("/:clientID/roles", permissions.Authorize("application_role:read"), appauthorization.GetRolesHandler(authorization))
	applications.Post("/:clientID/roles", permissions.Authorize("application_role:create"), appauthorization.CreateRoleHandler(authorization))
	applications.Get("/:clientID/permissions", permissions.Authorize("application_permission:read"), appauthorization.GetPermissionsHandler(authorization))
	applications.Post("/:clientID/permissions", permissions.Authorize("application_permission:create"), appauthorization.CreatePermissionHandler(authorization))
	applications.Get("/:clientID/user-role-assignments", permissions.Authorize("application:read"), appauthorization.GetUserRoleAssignmentsHandler(authorization))
	applications.Post("/:clientID/user-role-assignments", permissions.Authorize("application_authorization:assign"), appauthorization.AssignUserRoleHandler(authorization))
	applications.Delete("/:clientID/user-role-assignments/:assignmentID", permissions.Authorize("application_authorization:assign"), appauthorization.RemoveUserRoleAssignmentHandler(authorization))

	roles := router.Group("/oidc-client-roles", auth.Authenticate)
	roles.Get("/:roleID", permissions.Authorize("application_role:read"), appauthorization.GetRoleHandler(authorization))
	roles.Put("/:roleID", permissions.Authorize("application_role:update"), appauthorization.UpdateRoleHandler(authorization))
	roles.Delete("/:roleID", permissions.Authorize("application_role:delete"), appauthorization.DeleteRoleHandler(authorization))
	roles.Get("/:roleID/permissions", permissions.Authorize("application_role:read"), appauthorization.GetRolePermissionsHandler(authorization))
	roles.Post("/:roleID/permissions", permissions.Authorize("application_authorization:assign"), appauthorization.AssignRolePermissionHandler(authorization))
	roles.Delete("/:roleID/permissions/:permissionID", permissions.Authorize("application_authorization:assign"), appauthorization.RemoveRolePermissionHandler(authorization))

	applicationPermissions := router.Group("/oidc-client-permissions", auth.Authenticate)
	applicationPermissions.Get("/:permissionID", permissions.Authorize("application_permission:read"), appauthorization.GetPermissionHandler(authorization))
	applicationPermissions.Put("/:permissionID", permissions.Authorize("application_permission:update"), appauthorization.UpdatePermissionHandler(authorization))
	applicationPermissions.Delete("/:permissionID", permissions.Authorize("application_permission:delete"), appauthorization.DeletePermissionHandler(authorization))
}
