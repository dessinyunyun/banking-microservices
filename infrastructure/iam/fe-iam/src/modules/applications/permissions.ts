import { requirePermission } from "../../config/access";

export const applicationPermissions = {
  read: "application:read",
} as const;

export const applicationRolePermissions = {
  read: "application_role:read",
  create: "application_role:create",
  update: "application_role:update",
  delete: "application_role:delete",
} as const;

export const applicationPermissionPermissions = {
  read: "application_permission:read",
  create: "application_permission:create",
  update: "application_permission:update",
  delete: "application_permission:delete",
} as const;

export const applicationAuthorizationPermissions = {
  assign: "application_authorization:assign",
} as const;

export const applicationAccessPolicies = {
  read: requirePermission(applicationPermissions.read),
  readRoles: requirePermission(applicationRolePermissions.read),
  readPermissions: requirePermission(applicationPermissionPermissions.read),
} as const;

