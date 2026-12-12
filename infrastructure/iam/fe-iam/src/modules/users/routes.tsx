import { ACCESS_POLICIES } from "../../config/access";
import type { AppRouteDefinition } from "../../app/route";
import UserCreatePage from "./pages/UserCreatePage";
import UserDetailPage from "./pages/UserDetailPage";
import UserEditPage from "./pages/UserEditPage";
import UserListPage from "./pages/UserListPage";

export const userRoutes = [
  {
    id: "users",
    path: "/users",
    element: <UserListPage />,
    access: ACCESS_POLICIES.USER_READ,
  },
  {
    id: "users-legacy",
    path: "/basic-tables",
    element: <UserListPage />,
    access: ACCESS_POLICIES.USER_READ,
  },
  {
    id: "users-testing-legacy",
    path: "/testing",
    element: <UserListPage />,
    access: ACCESS_POLICIES.USER_READ,
  },
  {
    id: "user-create",
    path: "/users/create",
    element: <UserCreatePage />,
    access: ACCESS_POLICIES.USER_CREATE,
  },
  {
    id: "user-detail",
    path: "/users/:id",
    element: <UserDetailPage />,
    access: ACCESS_POLICIES.USER_READ,
  },
  {
    id: "user-edit",
    path: "/users/:id/edit",
    element: <UserEditPage />,
    access: ACCESS_POLICIES.USER_UPDATE,
  },
  {
    id: "user-create-testing-legacy",
    path: "/testing/create",
    element: <UserCreatePage />,
    access: ACCESS_POLICIES.USER_CREATE,
  },
  {
    id: "user-detail-testing-legacy",
    path: "/testing/:id",
    element: <UserDetailPage />,
    access: ACCESS_POLICIES.USER_READ,
  },
  {
    id: "user-edit-testing-legacy",
    path: "/testing/:id/edit",
    element: <UserEditPage />,
    access: ACCESS_POLICIES.USER_UPDATE,
  },
] as const satisfies readonly AppRouteDefinition[];
