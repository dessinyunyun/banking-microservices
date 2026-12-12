import type { AppRouteDefinition } from "../../app/route";
import { itemPermissions } from "./permissions";
import ItemListPage from "./pages/ItemListPage";
export const itemRoutes = [
  { id: "items", path: "/items", element: <ItemListPage />, permission: itemPermissions.read },
] as const satisfies readonly AppRouteDefinition[];
