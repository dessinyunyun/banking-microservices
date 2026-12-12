import type { BaseEntity, SortDirection } from "../../api/types";

export interface Permission extends BaseEntity {
  name: string;
  module: string;
  description: string;
}

export interface PermissionInput {
  name: string;
  module: string;
  description: string;
}

export type PermissionSortField = "createdAt" | "updatedAt";

export interface PermissionListRequest {
  page?: number;
  size?: number;
  query?: string;
  sortBy?: PermissionSortField;
  sortDir?: SortDirection;
}
