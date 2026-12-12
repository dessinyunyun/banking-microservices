import { FolderIcon, TaskIcon } from "../icons";
import type { SidebarNavigationItem } from "../layout/AppSidebar";
import { itemRoutes } from "../modules/items/routes";
import { itemPermissions } from "../modules/items/permissions";
import { notePermissions } from "../modules/notes/permissions";
import { noteRoutes } from "../modules/notes/routes";
import type { AppRouteDefinition } from "./route";
import { applicationRoutes } from "./routes";

const navigationRoutes = [
  ...applicationRoutes,
  ...itemRoutes,
  ...noteRoutes,
];

type AppRouteId = (typeof navigationRoutes)[number]["id"];

interface NavigationDestination {
  id: AppRouteId;
  path: string;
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
  };
}

export const appNavigation = Object.freeze({
  main: [
    {
      ...destination("items"),
      name: "Items",
      icon: FolderIcon,
      permission: itemPermissions.read,
    },
    {
      ...destination("notes"),
      name: "Notes",
      icon: TaskIcon,
      permission: notePermissions.read,
    },
  ] satisfies readonly SidebarNavigationItem[],
  others: [] satisfies readonly SidebarNavigationItem[],
});
