import type { AccessPolicy } from "../types/access";

export const PERMISSIONS = {
  USER_CREATE: "user:create",
  USER_READ: "user:read",
  USER_UPDATE: "user:update",
  USER_DELETE: "user:delete",
  USER_ASSIGN_ROLE: "user:assign_role",
  ROLE_CREATE: "role:create",
  ROLE_READ: "role:read",
  ROLE_UPDATE: "role:update",
  ROLE_DELETE: "role:delete",
  ROLE_ASSIGN_PERMISSION: "role:assign_permission",
  PERMISSION_READ: "permission:read",
  PERMISSION_CREATE: "permission:create",
  PERMISSION_UPDATE: "permission:update",
  PERMISSION_DELETE: "permission:delete",
} as const;

export type PermissionCode = (typeof PERMISSIONS)[keyof typeof PERMISSIONS];

export const ROLES = {
  SUPER_ADMIN: "SUPER_ADMIN",
} as const;

export function requirePermission(permission: string): AccessPolicy {
  return {
    anyOf: [{ type: "permission", value: permission }],
  };
}

export function requireAllPermissions(
  ...permissions: string[]
): AccessPolicy {
  return {
    allOf: permissions.map((value) => ({ type: "permission", value })),
  };
}

export function requireRole(role: string): AccessPolicy {
  return {
    anyOf: [{ type: "role", value: role }],
  };
}

export const ACCESS_POLICIES = {
  USER_READ: requirePermission(PERMISSIONS.USER_READ),
  USER_CREATE: requirePermission(PERMISSIONS.USER_CREATE),
  USER_UPDATE: requirePermission(PERMISSIONS.USER_UPDATE),
  ROLE_READ: requirePermission(PERMISSIONS.ROLE_READ),
  ROLE_CREATE: requirePermission(PERMISSIONS.ROLE_CREATE),
  ROLE_UPDATE: requirePermission(PERMISSIONS.ROLE_UPDATE),
  ROLE_MANAGE_PERMISSIONS: requireAllPermissions(
    PERMISSIONS.ROLE_READ,
    PERMISSIONS.ROLE_ASSIGN_PERMISSION,
  ),
  PERMISSION_READ: requirePermission(PERMISSIONS.PERMISSION_READ),
  PERMISSION_CREATE: requirePermission(PERMISSIONS.PERMISSION_CREATE),
  PERMISSION_UPDATE: requirePermission(PERMISSIONS.PERMISSION_UPDATE),
} as const;
