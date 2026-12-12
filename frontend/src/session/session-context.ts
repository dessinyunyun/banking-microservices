import { createContext } from "react";

import type { SessionPrincipal, SessionStatus } from "./types";

export interface SessionContextValue {
  principal: SessionPrincipal | null;
  roles: readonly string[];
  permissions: readonly string[];
  status: SessionStatus;
  hasPermission: (permission: string) => boolean;
  login: (returnPath?: string) => Promise<void>;
  logoutLocal: () => void;
}

export const SessionContext = createContext<SessionContextValue | null>(null);
