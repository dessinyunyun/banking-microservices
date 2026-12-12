export interface SessionPrincipal {
  id: string;
  displayName: string;
}

export type SessionStatus = "loading" | "authenticated" | "anonymous";
