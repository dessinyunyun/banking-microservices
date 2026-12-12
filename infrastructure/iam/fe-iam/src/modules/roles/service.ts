import api from "../../api/client";
import type { ApiResponse, PaginatedResponse } from "../../api/types";
import type {
  Role,
  RoleInput,
  RoleListRequest,
  RolePermissionRelation,
  RoleUserRelation,
} from "./types";

const roles = "/roles";

export async function getRoles(
  params: RoleListRequest = {},
  signal?: AbortSignal,
): Promise<PaginatedResponse<Role>> {
  const response = await api.get<ApiResponse<PaginatedResponse<Role>>>(roles, {
    params,
    signal,
  });
  return response.data.data;
}

export async function getRoleById(
  id: string,
  signal?: AbortSignal,
): Promise<Role> {
  const response = await api.get<ApiResponse<Role>>(`${roles}/${id}`, { signal });
  return response.data.data;
}

export async function createRole(payload: RoleInput): Promise<void> {
  await api.post<ApiResponse<null>>(roles, payload);
}

export async function updateRole(id: string, payload: RoleInput): Promise<Role> {
  const response = await api.put<ApiResponse<Role>>(`${roles}/${id}`, payload);
  return response.data.data;
}

export async function deleteRole(id: string): Promise<void> {
  await api.delete<ApiResponse<null>>(`${roles}/${id}`);
}

export async function getRolePermissions(
  id: string,
  signal?: AbortSignal,
): Promise<RolePermissionRelation[]> {
  const response = await api.get<
    ApiResponse<PaginatedResponse<RolePermissionRelation>>
  >(`${roles}/${id}/permissions`, {
    params: { page: 1, size: 100 },
    signal,
  });
  return response.data.data.contents;
}

export async function replaceRolePermissions(
  id: string,
  permissionIds: string[],
): Promise<void> {
  await api.put<ApiResponse<null>>(`${roles}/${id}/permissions`, {
    permission_ids: permissionIds,
  });
}

export async function getRoleUsers(
  id: string,
  signal?: AbortSignal,
): Promise<RoleUserRelation[]> {
  const response = await api.get<ApiResponse<PaginatedResponse<RoleUserRelation>>>(
    `${roles}/${id}/users`,
    { params: { page: 1, size: 100 }, signal },
  );
  return response.data.data.contents;
}
