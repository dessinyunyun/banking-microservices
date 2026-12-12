import { useCallback, useMemo } from "react";

import type { AccessClaim, AccessPolicy } from "../types/access";
import useSession from "../session/useSession";

function normalizePermission(permission: string) {
  return permission.trim().toLowerCase();
}

function normalizeRole(role: string) {
  return role.trim().toUpperCase();
}

export default function usePermission() {
  const { permissions, roles } = useSession();

  const permissionSet = useMemo(
    () => new Set(permissions.map(normalizePermission)),
    [permissions],
  );
  const roleSet = useMemo(
    () => new Set(roles.map(normalizeRole)),
    [roles],
  );

  const hasPermission = useCallback(
    (permission: string) =>
      permissionSet.has(normalizePermission(permission)),
    [permissionSet],
  );

  const can = useCallback(
    (permission: string) => hasPermission(permission),
    [hasPermission],
  );

  const hasAnyPermission = useCallback(
    (...requiredPermissions: string[]) =>
      requiredPermissions.some(hasPermission),
    [hasPermission],
  );

  const hasAllPermissions = useCallback(
    (...requiredPermissions: string[]) =>
      requiredPermissions.every(hasPermission),
    [hasPermission],
  );

  const hasRole = useCallback(
    (role: string) => roleSet.has(normalizeRole(role)),
    [roleSet],
  );

  const hasClaim = useCallback(
    (claim: AccessClaim) =>
      claim.type === "permission"
        ? hasPermission(claim.value)
        : hasRole(claim.value),
    [hasPermission, hasRole],
  );

  const canAccess = useCallback(
    (policy?: AccessPolicy) => {
      if (!policy) return true;

      const matchesAny =
        !policy.anyOf?.length || policy.anyOf.some(hasClaim);
      const matchesAll =
        !policy.allOf?.length || policy.allOf.every(hasClaim);

      return matchesAny && matchesAll;
    },
    [hasClaim],
  );

  return {
    permissions,
    roles,
    can,
    hasPermission,
    hasAnyPermission,
    hasAllPermissions,
    hasRole,
    canAccess,
  };
}
