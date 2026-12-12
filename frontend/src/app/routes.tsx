import { Navigate } from "react-router";
import NotFound from "../pages/OtherPage/NotFound";
import type { AppRouteDefinition } from "./route";
export const applicationRoutes = [
  { id: "dashboard", path: "/", element: <Navigate to="/items" replace />, index: true },
] as const satisfies readonly AppRouteDefinition[];
export const fallbackRouteElement = <NotFound />;
