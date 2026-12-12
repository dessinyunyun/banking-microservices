import { BrowserRouter, Route, Routes } from "react-router";

import { ScrollToTop } from "../components/common/ScrollToTop";
import UserDropdown from "../components/header/UserDropdown";
import { appConfig } from "../config/app";
import AppLayout from "../layout/AppLayout";
import {
  applicationAuthorizationRoutes,
  applicationDetailRoute,
} from "../modules/applications/routes";
import { permissionRoutes } from "../modules/permissions/routes";
import { roleRoutes } from "../modules/roles/routes";
import { userRoutes } from "../modules/users/routes";
import PermissionRoute from "../routes/PermissionRoute";
import RequireAuthenticated from "../session/RequireAuthenticated";
import { appNavigation, getNavigationRouteById } from "./navigation";
import {
  applicationRoutes,
  fallbackRouteElement,
  publicRoutes,
} from "./routes";

const protectedRoutes = [
  ...applicationRoutes,
  ...applicationAuthorizationRoutes,
  ...userRoutes,
  ...roleRoutes,
  ...permissionRoutes,
];
const dashboardRoute = getNavigationRouteById("dashboard");
const shellBrand = Object.freeze({
  name: appConfig.name,
  compactMark: appConfig.name.slice(0, 1).toUpperCase(),
  homePath: dashboardRoute.path,
});
const breadcrumbRoot = Object.freeze({
  label: "Home",
  path: dashboardRoute.path,
});

export default function AppRouter() {
  return (
    <BrowserRouter>
      <ScrollToTop />

      <Routes>
        <Route
          element={
            <RequireAuthenticated>
              <AppLayout
                brand={shellBrand}
                navItems={appNavigation.main}
                othersItems={appNavigation.others}
                userMenu={<UserDropdown />}
                breadcrumbRoot={breadcrumbRoot}
              />
            </RequireAuthenticated>
          }
        >
          {protectedRoutes.map((route) => {
            const access = "access" in route ? route.access : undefined;
            const element = (
              <PermissionRoute access={access}>
                {route.element}
              </PermissionRoute>
            );

            return "index" in route && route.index ? (
              <Route key={route.id} index element={element} />
            ) : (
              <Route key={route.id} path={route.path} element={element} />
            );
          })}

          <Route
            path={applicationDetailRoute.path}
            element={
              <PermissionRoute access={applicationDetailRoute.access}>
                {applicationDetailRoute.element}
              </PermissionRoute>
            }
          >
            {applicationDetailRoute.children.map((route) => {
              const element = (
                <PermissionRoute access={route.access}>
                  {route.element}
                </PermissionRoute>
              );

              return "path" in route ? (
                <Route key={route.id} path={route.path} element={element} />
              ) : (
                <Route key={route.id} index element={element} />
              );
            })}
          </Route>
        </Route>

        {publicRoutes.map((route) => (
          <Route key={route.id} path={route.path} element={route.element} />
        ))}
        <Route path="*" element={fallbackRouteElement} />
      </Routes>
    </BrowserRouter>
  );
}
