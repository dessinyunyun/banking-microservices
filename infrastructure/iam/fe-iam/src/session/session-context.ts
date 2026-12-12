import { createContext } from "react";

import type { SessionPrincipal, SignInRequest } from "./types";

export interface SessionContextValue {
  principal: SessionPrincipal | null;
  roles: readonly string[];
  permissions: readonly string[];
  loading: boolean;
  isAuthenticated: boolean;
  signIn(request: SignInRequest): Promise<void>;
  signOut(): Promise<void>;
}

export const SessionContext = createContext<SessionContextValue | null>(null);
