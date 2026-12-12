import type { AppRouteDefinition } from "../../app/route";
import { notePermissions } from "./permissions";
import NoteListPage from "./pages/NoteListPage";
export const noteRoutes = [
  { id: "notes", path: "/notes", element: <NoteListPage />, permission: notePermissions.read },
] as const satisfies readonly AppRouteDefinition[];
