import type { BaseEntity, SortDirection } from "../../api/types";

export interface Application extends BaseEntity {
  clientId: string;
  name: string;
  isActive: boolean;
  accessTokenAudience: string;
  redirectUris: string[];
  postLogoutRedirectUris: string[];
  allowedScopes: string[];
}

export interface ApplicationRole extends BaseEntity {
  oidcClientId: string;
  name: string;
  description: string;
  isActive: boolean;
  permissionCount: number;
}

export interface ApplicationPermission extends BaseEntity {
  oidcClientId: string;
  name: string;
  description: string;
  isActive: boolean;
  roleCount: number;
}

export interface RolePermissionAssignment extends BaseEntity {
  oidcClientId: string;
  roleId: string;
  permissionId: string;
  permissionName: string;
}

export interface UserRoleAssignment extends BaseEntity {
  oidcClientId: string;
  userId: string;
  username: string;
  roleId: string;
  roleName: string;
}

export interface ApplicationRoleInput {
  name: string;
  description: string;
  isActive: boolean;
}

export interface ApplicationPermissionInput {
  name: string;
  description: string;
  isActive: boolean;
}

export type ApplicationSortField =
  | "name"
  | "clientId"
  | "createdAt"
  | "updatedAt";

export interface ApplicationListRequest {
  page?: number;
  size?: number;
  query?: string;
  isActive?: boolean;
  sortBy?: ApplicationSortField;
  sortDir?: SortDirection;
}

export interface AuthorizationListRequest {
  page?: number;
  size?: number;
  query?: string;
  sortBy?: "name" | "username" | "roleName" | "createdAt" | "updatedAt";
  sortDir?: SortDirection;
}
