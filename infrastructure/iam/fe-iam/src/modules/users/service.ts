import api from "../../api/client";
import { ApiResponse, PaginatedResponse } from "../../api/types";
import {
  CreateUserRequest,
  UpdateUserRequest,
  User,
  UserListRequest,
  UserRoleRelation,
} from "./types";

const users = "/users";

export async function getUsers(
  params: UserListRequest = {},
  signal?: AbortSignal,
): Promise<PaginatedResponse<User>> {
  const response = await api.get<ApiResponse<PaginatedResponse<User>>>(users, {
    params,
    signal,
  });

  return response.data.data;
}

export async function getUserById(
  id: string,
  signal?: AbortSignal,
): Promise<User> {
  const response = await api.get<ApiResponse<User>>(`${users}/${id}`, {
    signal,
  });

  return response.data.data;
}

export async function createUser(payload: CreateUserRequest): Promise<void> {
  await api.post<ApiResponse<null>>(users, payload);
}

export async function updateUser(
  id: string,
  payload: UpdateUserRequest,
): Promise<User> {
  const response = await api.put<ApiResponse<User>>(`${users}/${id}`, payload);

  return response.data.data;
}

export async function deleteUser(id: string): Promise<void> {
  await api.delete<ApiResponse<null>>(`${users}/${id}`);
}

export async function getUserRoles(
  id: string,
  signal?: AbortSignal,
): Promise<UserRoleRelation[]> {
  const response = await api.get<ApiResponse<PaginatedResponse<UserRoleRelation>>>(
    `${users}/${id}/roles`,
    { params: { page: 1, size: 100 }, signal },
  );

  return response.data.data.contents;
}

export async function replaceUserRoles(
  id: string,
  roleIds: string[],
): Promise<void> {
  await api.put<ApiResponse<null>>(`${users}/${id}/roles`, {
    role_ids: roleIds,
  });
}
