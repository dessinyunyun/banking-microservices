import type { AppRouteDefinition } from "../../app/route";
import { ACCESS_POLICIES } from "../../config/access";
import PermissionDetailPage from "./pages/PermissionDetailPage";
import PermissionListPage from "./pages/PermissionListPage";

export const permissionRoutes = [
  {
    id: "permissions",
    path: "/permissions",
    element: <PermissionListPage />,
    access: ACCESS_POLICIES.PERMISSION_READ,
  },
  {
    id: "permission-detail",
    path: "/permissions/:id",
    element: <PermissionDetailPage />,
    access: ACCESS_POLICIES.PERMISSION_READ,
  },
] as const satisfies readonly AppRouteDefinition[];
