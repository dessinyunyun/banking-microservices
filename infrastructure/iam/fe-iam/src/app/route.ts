import type { ReactElement } from "react";

import type { AccessPolicy } from "../types/access";

export interface AppRouteDefinition {
  id: string;
  path: string;
  element: ReactElement;
  index?: boolean;
  access?: AccessPolicy;
}
