import api from "../../api/client";
import type { ApiResponse, PaginatedResponse } from "../../api/types";
import type {
  Permission,
  PermissionInput,
  PermissionListRequest,
} from "./types";

const permissions = "/permissions";

export async function getPermissions(
  params: PermissionListRequest = {},
  signal?: AbortSignal,
): Promise<PaginatedResponse<Permission>> {
  const response = await api.get<ApiResponse<PaginatedResponse<Permission>>>(
    permissions,
    { params, signal },
  );
  return response.data.data;
}

export async function getPermissionById(
  id: string,
  signal?: AbortSignal,
): Promise<Permission> {
  const response = await api.get<ApiResponse<Permission>>(`${permissions}/${id}`, {
    signal,
  });
  return response.data.data;
}

export async function createPermission(payload: PermissionInput): Promise<void> {
  await api.post<ApiResponse<null>>(permissions, payload);
}

export async function updatePermission(
  id: string,
  payload: PermissionInput,
): Promise<Permission> {
  const response = await api.put<ApiResponse<Permission>>(
    `${permissions}/${id}`,
    payload,
  );
  return response.data.data;
}

export async function deletePermission(id: string): Promise<void> {
  await api.delete<ApiResponse<null>>(`${permissions}/${id}`);
}
