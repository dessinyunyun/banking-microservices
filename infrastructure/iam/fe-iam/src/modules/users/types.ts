import type { BaseEntity, SortDirection } from "../../api/types";
import type { Role } from "../roles/types";

export interface User extends BaseEntity {
  username: string;
  email: string;
  roles: Role[];
}

export interface UserRoleRelation extends BaseEntity {
  userID: string;
  roleID: string;
  user: User;
  role: Role;
}

export interface CreateUserRequest {
  username: string;
  email: string;
  password: string;
}

export interface UpdateUserRequest {
  username: string;
  email: string;
}

export type UserSortField = "createdAt" | "updatedAt";

export interface UserListRequest {
  page?: number;
  size?: number;
  query?: string;
  createdFrom?: string;
  createdTo?: string;
  sortBy?: UserSortField;
  sortDir?: SortDirection;
}
