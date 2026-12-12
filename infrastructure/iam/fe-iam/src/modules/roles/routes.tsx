import type { AppRouteDefinition } from "../../app/route";
import { ACCESS_POLICIES } from "../../config/access";
import RoleDetailPage from "./pages/RoleDetailPage";
import RoleListPage from "./pages/RoleListPage";
import RolePermissionAssignmentPage from "./pages/RolePermissionAssignmentPage";

export const roleRoutes = [
  {
    id: "roles",
    path: "/roles",
    element: <RoleListPage />,
    access: ACCESS_POLICIES.ROLE_READ,
  },
  {
    id: "role-permission-assignment",
    path: "/roles/:id/permissions",
    element: <RolePermissionAssignmentPage />,
    access: ACCESS_POLICIES.ROLE_MANAGE_PERMISSIONS,
  },
  {
    id: "role-detail",
    path: "/roles/:id",
    element: <RoleDetailPage />,
    access: ACCESS_POLICIES.ROLE_READ,
  },
] as const satisfies readonly AppRouteDefinition[];
