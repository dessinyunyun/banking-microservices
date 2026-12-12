import type { SessionPrincipal } from "../session/types";

export interface OIDCDiscoveryDocument {
  issuer: string;
  authorization_endpoint: string;
  token_endpoint: string;
  end_session_endpoint: string;
  jwks_uri: string;
  code_challenge_methods_supported: string[];
  id_token_signing_alg_values_supported: string[];
}

export interface AuthorizationTransaction {
  state: string;
  nonce: string;
  codeVerifier: string;
  returnPath: string;
}

export interface OIDCTokenResponse {
  access_token: string;
  id_token: string;
  token_type: string;
  expires_in: number;
  scope: string;
}

export interface IDTokenClaims {
  iss: string;
  sub: string;
  aud: string | string[];
  exp: number;
  nonce: string;
}

export interface RelyingPartySession {
  accessToken: string;
  idToken: string;
  expiresAt: number;
  principal: SessionPrincipal;
  roles: string[];
  permissions: string[];
}

export interface CallbackResult {
  returnPath: string;
  session: RelyingPartySession;
}
