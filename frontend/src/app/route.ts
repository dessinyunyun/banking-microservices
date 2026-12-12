import type { ReactElement } from "react";

export interface AppRouteDefinition {
  id: string;
  path: string;
  element: ReactElement;
  index?: boolean;
  permission?: string;
}
