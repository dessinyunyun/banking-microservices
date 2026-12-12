import { useEffect, useMemo, useState, type ReactNode } from "react";

import { getSession, login, logoutLocal } from "../auth/oidc";
import { SESSION_CHANGED_EVENT } from "../auth/storage";
import { SessionContext } from "./session-context";

interface SessionProviderProps {
  children: ReactNode;
}

export default function SessionProvider({
  children,
}: SessionProviderProps) {
  const [session, setSession] = useState(getSession);

  useEffect(() => {
    const refreshSession = () => setSession(getSession());
    window.addEventListener(SESSION_CHANGED_EVENT, refreshSession);
    return () => window.removeEventListener(SESSION_CHANGED_EVENT, refreshSession);
  }, []);

  useEffect(() => {
    if (!session) {
      return;
    }
    const remaining = Math.max(0, session.expiresAt - Date.now());
    const timeout = window.setTimeout(
      logoutLocal,
      Math.min(remaining, 2_147_483_647),
    );
    return () => window.clearTimeout(timeout);
  }, [session]);

  const value = useMemo(
    () => {
      const permissions = session?.permissions ?? [];
      return {
        principal: session?.principal ?? null,
        roles: session?.roles ?? [],
        permissions,
        status: session ? ("authenticated" as const) : ("anonymous" as const),
        hasPermission: (permission: string) => permissions.includes(permission),
        login,
        logoutLocal,
      };
    },
    [session],
  );

  return (
    <SessionContext.Provider value={value}>
      {children}
    </SessionContext.Provider>
  );
}
