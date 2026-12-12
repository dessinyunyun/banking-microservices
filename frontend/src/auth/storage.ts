import type {
  AuthorizationTransaction,
  RelyingPartySession,
} from "./types";

const AUTHORIZATION_TRANSACTION_KEY = "oidc.authorization_transaction";
const RP_SESSION_KEY = "oidc.rp_session";

export const SESSION_CHANGED_EVENT = "oidc-rp-session-changed";

function notifySessionChanged() {
  window.dispatchEvent(new Event(SESSION_CHANGED_EVENT));
}

function stringArray(value: unknown): string[] {
  if (!Array.isArray(value) || !value.every((item) => typeof item === "string")) {
    return [];
  }
  return value;
}

export function storeAuthorizationTransaction(
  transaction: AuthorizationTransaction,
) {
  sessionStorage.setItem(
    AUTHORIZATION_TRANSACTION_KEY,
    JSON.stringify(transaction),
  );
}

export function getAuthorizationTransaction(): AuthorizationTransaction | null {
  const raw = sessionStorage.getItem(AUTHORIZATION_TRANSACTION_KEY);
  if (!raw) {
    return null;
  }

  try {
    const value = JSON.parse(raw) as Partial<AuthorizationTransaction>;
    if (
      typeof value.state !== "string" ||
      typeof value.nonce !== "string" ||
      typeof value.codeVerifier !== "string" ||
      typeof value.returnPath !== "string"
    ) {
      throw new Error("invalid authorization transaction");
    }
    return value as AuthorizationTransaction;
  } catch {
    clearAuthorizationTransaction();
    return null;
  }
}

export function clearAuthorizationTransaction() {
  sessionStorage.removeItem(AUTHORIZATION_TRANSACTION_KEY);
}

export function storeSession(session: RelyingPartySession) {
  sessionStorage.setItem(RP_SESSION_KEY, JSON.stringify(session));
  notifySessionChanged();
}

export function getStoredSession(): RelyingPartySession | null {
  const raw = sessionStorage.getItem(RP_SESSION_KEY);
  if (!raw) {
    return null;
  }

  try {
    const value = JSON.parse(raw) as Partial<RelyingPartySession>;
    if (
      typeof value.accessToken !== "string" ||
      typeof value.idToken !== "string" ||
      typeof value.expiresAt !== "number" ||
      typeof value.principal?.id !== "string" ||
      typeof value.principal.displayName !== "string" ||
      value.expiresAt <= Date.now()
    ) {
      throw new Error("invalid or expired session");
    }
    return {
      accessToken: value.accessToken,
      idToken: value.idToken,
      expiresAt: value.expiresAt,
      principal: value.principal,
      roles: stringArray(value.roles),
      permissions: stringArray(value.permissions),
    };
  } catch {
    sessionStorage.removeItem(RP_SESSION_KEY);
    notifySessionChanged();
    return null;
  }
}

export function clearSession() {
  sessionStorage.removeItem(RP_SESSION_KEY);
  notifySessionChanged();
}
