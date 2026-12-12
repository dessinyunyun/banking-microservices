import type { BaseEntity, SortDirection } from "../../api/types";
import type { Permission } from "../permissions/types";
import type { User } from "../users/types";

export interface Role extends BaseEntity {
  name: string;
  description: string;
  permissionCount: number;
  userCount: number;
}

export interface RoleInput {
  name: string;
  description: string;
}

export type RoleSortField = "createdAt" | "updatedAt";

export interface RoleListRequest {
  page?: number;
  size?: number;
  query?: string;
  sortBy?: RoleSortField;
  sortDir?: SortDirection;
}

export interface RolePermissionRelation extends BaseEntity {
  roleID: string;
  permissionID: string;
  permission: Permission;
}

export interface RoleUserRelation extends BaseEntity {
  roleID: string;
  userID: string;
  role: Role;
  user: User;
}
