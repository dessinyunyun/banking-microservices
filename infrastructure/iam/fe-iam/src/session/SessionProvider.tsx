import { useEffect, useState, type ReactNode } from "react";

import { login, logout, logoutBrowserSession } from "../auth/service";
import {
  AUTH_SESSION_UPDATED_EVENT,
  authStorage,
} from "../auth/storage";
import type { AuthSession } from "../auth/types";
import { SessionContext } from "./session-context";
import type { SignInRequest } from "./types";

const EMPTY_CLAIMS: readonly string[] = [];

interface SessionProviderProps {
  children: ReactNode;
}

export default function SessionProvider({ children }: SessionProviderProps) {
  const [session, setSession] = useState<AuthSession | null>(() =>
    authStorage.getSession(),
  );
  const [loading, setLoading] = useState(true);

  async function signIn(request: SignInRequest) {
    const authSession = await login(request);

    authStorage.setSession(authSession);
    setSession(authSession);
  }

  async function signOut() {
    try {
      const results = await Promise.allSettled([
        logout(),
        logoutBrowserSession(),
      ]);
      const failure = results.find(
        (result): result is PromiseRejectedResult => result.status === "rejected",
      );
      if (failure) throw failure.reason;
    } finally {
      authStorage.clear();
      setSession(null);
    }
  }

  useEffect(() => {
    function syncSessionFromStorage() {
      setSession(authStorage.getSession());
    }

    syncSessionFromStorage();
    window.addEventListener(
      AUTH_SESSION_UPDATED_EVENT,
      syncSessionFromStorage,
    );

    setLoading(false);

    return () => {
      window.removeEventListener(
        AUTH_SESSION_UPDATED_EVENT,
        syncSessionFromStorage,
      );
    };
  }, []);

  return (
    <SessionContext.Provider
      value={{
        principal: session?.user ?? null,
        roles: session?.roles ?? EMPTY_CLAIMS,
        permissions: session?.permissions ?? EMPTY_CLAIMS,
        loading,
        isAuthenticated: session !== null,
        signIn,
        signOut,
      }}
    >
      {children}
    </SessionContext.Provider>
  );
}
