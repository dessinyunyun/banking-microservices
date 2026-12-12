import api from "../../api/client";
import type { ApiResponse, PaginatedResponse } from "../../api/types";
import type {
  Application,
  ApplicationListRequest,
  ApplicationPermission,
  ApplicationPermissionInput,
  ApplicationRole,
  ApplicationRoleInput,
  AuthorizationListRequest,
  RolePermissionAssignment,
  UserRoleAssignment,
} from "./types";

const applications = "/oidc-clients";
const roles = "/oidc-client-roles";
const permissions = "/oidc-client-permissions";

export async function getApplications(
  params: ApplicationListRequest = {},
  signal?: AbortSignal,
): Promise<PaginatedResponse<Application>> {
  const response = await api.get<ApiResponse<PaginatedResponse<Application>>>(
    applications,
    { params, signal },
  );
  return response.data.data;
}

export async function getApplication(
  applicationId: string,
  signal?: AbortSignal,
): Promise<Application> {
  const response = await api.get<ApiResponse<Application>>(
    `${applications}/${applicationId}`,
    { signal },
  );
  return response.data.data;
}

export async function getApplicationRoles(
  applicationId: string,
  params: AuthorizationListRequest = {},
  signal?: AbortSignal,
): Promise<PaginatedResponse<ApplicationRole>> {
  const response = await api.get<ApiResponse<PaginatedResponse<ApplicationRole>>>(
    `${applications}/${applicationId}/roles`,
    { params, signal },
  );
  return response.data.data;
}

export async function createApplicationRole(
  applicationId: string,
  payload: ApplicationRoleInput,
): Promise<ApplicationRole> {
  const response = await api.post<ApiResponse<ApplicationRole>>(
    `${applications}/${applicationId}/roles`,
    payload,
  );
  return response.data.data;
}

export async function updateApplicationRole(
  roleId: string,
  payload: ApplicationRoleInput,
): Promise<ApplicationRole> {
  const response = await api.put<ApiResponse<ApplicationRole>>(
    `${roles}/${roleId}`,
    payload,
  );
  return response.data.data;
}

export async function deleteApplicationRole(roleId: string): Promise<void> {
  await api.delete(`${roles}/${roleId}`);
}

export async function getApplicationPermissions(
  applicationId: string,
  params: AuthorizationListRequest = {},
  signal?: AbortSignal,
): Promise<PaginatedResponse<ApplicationPermission>> {
  const response = await api.get<
    ApiResponse<PaginatedResponse<ApplicationPermission>>
  >(`${applications}/${applicationId}/permissions`, { params, signal });
  return response.data.data;
}

export async function createApplicationPermission(
  applicationId: string,
  payload: ApplicationPermissionInput,
): Promise<ApplicationPermission> {
  const response = await api.post<ApiResponse<ApplicationPermission>>(
    `${applications}/${applicationId}/permissions`,
    payload,
  );
  return response.data.data;
}

export async function updateApplicationPermission(
  permissionId: string,
  payload: ApplicationPermissionInput,
): Promise<ApplicationPermission> {
  const response = await api.put<ApiResponse<ApplicationPermission>>(
    `${permissions}/${permissionId}`,
    payload,
  );
  return response.data.data;
}

export async function deleteApplicationPermission(
  permissionId: string,
): Promise<void> {
  await api.delete(`${permissions}/${permissionId}`);
}

export async function getRolePermissions(
  roleId: string,
  params: AuthorizationListRequest = {},
  signal?: AbortSignal,
): Promise<PaginatedResponse<RolePermissionAssignment>> {
  const response = await api.get<
    ApiResponse<PaginatedResponse<RolePermissionAssignment>>
  >(`${roles}/${roleId}/permissions`, { params, signal });
  return response.data.data;
}

export async function assignRolePermission(
  roleId: string,
  permissionId: string,
): Promise<RolePermissionAssignment> {
  const response = await api.post<ApiResponse<RolePermissionAssignment>>(
    `${roles}/${roleId}/permissions`,
    { permissionId },
  );
  return response.data.data;
}

export async function removeRolePermission(
  roleId: string,
  permissionId: string,
): Promise<void> {
  await api.delete(`${roles}/${roleId}/permissions/${permissionId}`);
}

export async function getUserRoleAssignments(
  applicationId: string,
  params: AuthorizationListRequest = {},
  signal?: AbortSignal,
): Promise<PaginatedResponse<UserRoleAssignment>> {
  const response = await api.get<ApiResponse<PaginatedResponse<UserRoleAssignment>>>(
    `${applications}/${applicationId}/user-role-assignments`,
    { params, signal },
  );
  return response.data.data;
}

export async function assignUserRole(
  applicationId: string,
  userId: string,
  roleId: string,
): Promise<UserRoleAssignment> {
  const response = await api.post<ApiResponse<UserRoleAssignment>>(
    `${applications}/${applicationId}/user-role-assignments`,
    { userId, roleId },
  );
  return response.data.data;
}

export async function removeUserRole(
  applicationId: string,
  assignmentId: string,
): Promise<void> {
  await api.delete(
    `${applications}/${applicationId}/user-role-assignments/${assignmentId}`,
  );
}

export async function getAllApplicationRoles(
  applicationId: string,
  signal?: AbortSignal,
): Promise<ApplicationRole[]> {
  const first = await getApplicationRoles(
    applicationId,
    { page: 1, size: 100, sortBy: "name", sortDir: "asc" },
    signal,
  );
  const results = [...first.contents];
  for (let page = 2; page <= first.totalPages; page += 1) {
    const next = await getApplicationRoles(
      applicationId,
      { page, size: 100, sortBy: "name", sortDir: "asc" },
      signal,
    );
    results.push(...next.contents);
  }
  return results;
}

export async function getAllApplicationPermissions(
  applicationId: string,
  signal?: AbortSignal,
): Promise<ApplicationPermission[]> {
  const first = await getApplicationPermissions(
    applicationId,
    { page: 1, size: 100, sortBy: "name", sortDir: "asc" },
    signal,
  );
  const results = [...first.contents];
  for (let page = 2; page <= first.totalPages; page += 1) {
    const next = await getApplicationPermissions(
      applicationId,
      { page, size: 100, sortBy: "name", sortDir: "asc" },
      signal,
    );
    results.push(...next.contents);
  }
  return results;
}

export async function getAllRolePermissions(
  roleId: string,
  signal?: AbortSignal,
): Promise<RolePermissionAssignment[]> {
  const first = await getRolePermissions(roleId, { page: 1, size: 100 }, signal);
  const results = [...first.contents];
  for (let page = 2; page <= first.totalPages; page += 1) {
    const next = await getRolePermissions(roleId, { page, size: 100 }, signal);
    results.push(...next.contents);
  }
  return results;
}
