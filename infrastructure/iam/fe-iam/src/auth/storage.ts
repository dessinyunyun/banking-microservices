import type { AuthSession, TokenRefreshData } from "./types";

const AUTH_SESSION_KEY = "auth_session";
const LEGACY_ACCESS_TOKEN_KEY = "access_token";
const LEGACY_REFRESH_TOKEN_KEY = "refresh_token";

export const AUTH_SESSION_UPDATED_EVENT = "auth-session-updated";

function readSession(): AuthSession | null {
  const rawSession = localStorage.getItem(AUTH_SESSION_KEY);

  if (!rawSession) return null;

  try {
    return JSON.parse(rawSession) as AuthSession;
  } catch {
    localStorage.removeItem(AUTH_SESSION_KEY);
    return null;
  }
}

function emitSessionUpdate() {
  window.dispatchEvent(new Event(AUTH_SESSION_UPDATED_EVENT));
}

export const authStorage = {
  getSession: readSession,

  getAccessToken() {
    return (
      readSession()?.access_token ??
      localStorage.getItem(LEGACY_ACCESS_TOKEN_KEY)
    );
  },

  getRefreshToken() {
    return (
      readSession()?.refresh_token ??
      localStorage.getItem(LEGACY_REFRESH_TOKEN_KEY)
    );
  },

  setSession(session: AuthSession) {
    localStorage.setItem(AUTH_SESSION_KEY, JSON.stringify(session));
    localStorage.removeItem(LEGACY_ACCESS_TOKEN_KEY);
    localStorage.removeItem(LEGACY_REFRESH_TOKEN_KEY);
  },

  updateSessionTokens(tokens: TokenRefreshData) {
    const session = readSession();

    if (!session) {
      throw new Error("Authenticated session not found");
    }

    this.setSession({ ...session, ...tokens });
    emitSessionUpdate();
  },

  clear() {
    localStorage.removeItem(AUTH_SESSION_KEY);
    localStorage.removeItem(LEGACY_ACCESS_TOKEN_KEY);
    localStorage.removeItem(LEGACY_REFRESH_TOKEN_KEY);
    emitSessionUpdate();
  },
};
