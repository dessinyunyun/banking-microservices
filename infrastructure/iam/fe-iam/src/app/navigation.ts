import {
  BoxCubeIcon,
  GridIcon,
  GroupIcon,
  LockIcon,
  TableIcon,
} from "../icons";
import type { SidebarNavigationItem } from "../layout/AppSidebar";
import { applicationAuthorizationRoutes } from "../modules/applications/routes";
import { permissionRoutes } from "../modules/permissions/routes";
import { roleRoutes } from "../modules/roles/routes";
import { userRoutes } from "../modules/users/routes";
import type { AccessPolicy } from "../types/access";
import type { AppRouteDefinition } from "./route";
import { applicationRoutes, publicRoutes } from "./routes";

const navigationRoutes = [
  ...applicationRoutes,
  ...applicationAuthorizationRoutes,
  ...userRoutes,
  ...roleRoutes,
  ...permissionRoutes,
  ...publicRoutes,
];

type AppRouteId = (typeof navigationRoutes)[number]["id"];

interface NavigationDestination {
  id: AppRouteId;
  path: string;
  access?: AccessPolicy;
}

export function getNavigationRouteById(
  routeId: AppRouteId,
): AppRouteDefinition {
  const route = navigationRoutes.find(({ id }) => id === routeId);

  if (!route) {
    throw new Error(`Unknown navigation route: ${routeId}`);
  }

  return route;
}

function destination(routeId: AppRouteId): NavigationDestination {
  const route = getNavigationRouteById(routeId);

  return {
    id: routeId,
    path: route.path,
    access: route.access,
  };
}

export const appNavigation = Object.freeze({
  main: [
    {
      ...destination("dashboard"),
      name: "Dashboard",
      icon: GridIcon,
    },
    {
      ...destination("applications"),
      name: "Applications",
      icon: BoxCubeIcon,
    },
    {
      ...destination("users"),
      name: "Users",
      icon: TableIcon,
    },
    {
      ...destination("roles"),
      name: "Roles",
      icon: GroupIcon,
    },
    {
      ...destination("permissions"),
      name: "Permissions",
      icon: LockIcon,
    },
  ] satisfies readonly SidebarNavigationItem[],
  others: [] satisfies readonly SidebarNavigationItem[],
});
