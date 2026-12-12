import type { AppRouteDefinition } from "../../app/route";
import ApplicationDetailLayout from "./components/ApplicationDetailLayout";
import { applicationAccessPolicies } from "./permissions";
import ApplicationAssignmentsPage from "./pages/ApplicationAssignmentsPage";
import ApplicationListPage from "./pages/ApplicationListPage";
import ApplicationOverviewPage from "./pages/ApplicationOverviewPage";
import ApplicationPermissionsPage from "./pages/ApplicationPermissionsPage";
import ApplicationRolesPage from "./pages/ApplicationRolesPage";

export const applicationAuthorizationRoutes = [
  {
    id: "applications",
    path: "/applications",
    element: <ApplicationListPage />,
    access: applicationAccessPolicies.read,
  },
] as const satisfies readonly AppRouteDefinition[];

export const applicationDetailRoute = {
  id: "application-detail",
  path: "/applications/:applicationId",
  element: <ApplicationDetailLayout />,
  access: applicationAccessPolicies.read,
  children: [
    {
      id: "application-overview",
      index: true,
      element: <ApplicationOverviewPage />,
      access: applicationAccessPolicies.read,
    },
    {
      id: "application-roles",
      path: "roles",
      element: <ApplicationRolesPage />,
      access: applicationAccessPolicies.readRoles,
    },
    {
      id: "application-permissions",
      path: "permissions",
      element: <ApplicationPermissionsPage />,
      access: applicationAccessPolicies.readPermissions,
    },
    {
      id: "application-assignments",
      path: "assignments",
      element: <ApplicationAssignmentsPage />,
      access: applicationAccessPolicies.read,
    },
  ],
} as const;
