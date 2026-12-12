import Home from "../pages/Dashboard/Home";
import SignIn from "../pages/AuthPages/SignIn";
import Forbidden from "../pages/OtherPage/Forbidden";
import NotFound from "../pages/OtherPage/NotFound";
import type { AppRouteDefinition } from "./route";

export const applicationRoutes = [
  { id: "dashboard", path: "/", element: <Home />, index: true },
  { id: "forbidden", path: "/403", element: <Forbidden /> },
] as const satisfies readonly AppRouteDefinition[];

export const publicRoutes = [
  { id: "sign-in", path: "/signin", element: <SignIn /> },
] as const satisfies readonly AppRouteDefinition[];

export const fallbackRouteElement = <NotFound />;
