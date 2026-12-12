import { BrowserRouter, Route, Routes } from "react-router";

import { ScrollToTop } from "../components/common/ScrollToTop";
import RequirePermission from "../authorization/RequirePermission";
import { appConfig } from "../config/app";
import OIDCCallbackPage from "../auth/OIDCCallbackPage";
import SignedOutPage from "../auth/SignedOutPage";
import AppLayout from "../layout/AppLayout";
import { itemRoutes } from "../modules/items/routes";
import { noteRoutes } from "../modules/notes/routes";
import { appNavigation, getNavigationRouteById } from "./navigation";
import { applicationRoutes, fallbackRouteElement } from "./routes";
import RequireAuthenticated from "../session/RequireAuthenticated";
import SessionMenu from "../session/SessionMenu";

const routes = [...applicationRoutes, ...itemRoutes, ...noteRoutes];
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

function routeElement(route: (typeof routes)[number]) {
  return "permission" in route && route.permission ? (
    <RequirePermission permission={route.permission}>
      {route.element}
    </RequirePermission>
  ) : route.element;
}

export default function AppRouter() {
  return (
    <BrowserRouter>
      <ScrollToTop />

      <Routes>
        <Route path="/auth/callback" element={<OIDCCallbackPage />} />
        <Route path="/auth/signed-out" element={<SignedOutPage />} />
        <Route
          element={
            <RequireAuthenticated>
              <AppLayout
                brand={shellBrand}
                navItems={appNavigation.main}
                othersItems={appNavigation.others}
                breadcrumbRoot={breadcrumbRoot}
                userMenu={<SessionMenu />}
              />
            </RequireAuthenticated>
          }
        >
          {routes.map((route) =>
            "index" in route && route.index ? (
              <Route key={route.id} index element={routeElement(route)} />
            ) : (
              <Route key={route.id} path={route.path} element={routeElement(route)} />
            ),
          )}
        </Route>
        <Route
          path="*"
          element={
            <RequireAuthenticated>{fallbackRouteElement}</RequireAuthenticated>
          }
        />
      </Routes>
    </BrowserRouter>
  );
}
