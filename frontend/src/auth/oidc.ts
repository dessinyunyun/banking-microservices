import { appConfig } from "../config/app";
import {
  clearAuthorizationTransaction,
  clearSession,
  getAuthorizationTransaction,
  getStoredSession,
  storeAuthorizationTransaction,
  storeSession,
} from "./storage";
import type {
  CallbackResult,
  OIDCDiscoveryDocument,
  OIDCTokenResponse,
} from "./types";
import { decodeAccessTokenAuthorization, validateIDToken } from "./jwt";

const DISCOVERY_PATH = "/.well-known/openid-configuration";

let discoveryRequest: Promise<OIDCDiscoveryDocument> | null = null;
let loginRequest: Promise<void> | null = null;
let callbackRequest:
  | { search: string; promise: Promise<CallbackResult> }
  | null = null;

function base64URL(bytes: Uint8Array) {
  let value = "";
  for (const byte of bytes) {
    value += String.fromCharCode(byte);
  }
  return btoa(value).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}

function randomValue(byteLength: number) {
  return base64URL(crypto.getRandomValues(new Uint8Array(byteLength)));
}

async function codeChallenge(verifier: string) {
  const digest = await crypto.subtle.digest(
    "SHA-256",
    new TextEncoder().encode(verifier),
  );
  return base64URL(new Uint8Array(digest));
}

function localReturnPath(candidate?: string | null) {
  if (!candidate) {
    return appConfig.oidc.defaultRoute;
  }
  const target = new URL(candidate, window.location.origin);
  if (target.origin !== window.location.origin || target.pathname === "/auth/callback") {
    return appConfig.oidc.defaultRoute;
  }
  return `${target.pathname}${target.search}${target.hash}`;
}

function assertApplicationRedirectURI() {
  const redirectURI = new URL(appConfig.oidc.redirectUri);
  const postLogoutRedirectURI = new URL(appConfig.oidc.postLogoutRedirectUri);
  if (
    redirectURI.origin !== window.location.origin ||
    postLogoutRedirectURI.origin !== window.location.origin
  ) {
    throw new Error(
      "OIDC redirect URIs must use the current application origin.",
    );
  }
}

function isAbsoluteHttpEndpoint(value: unknown): value is string {
  if (typeof value !== "string" || !value) {
    return false;
  }
  try {
    const endpoint = new URL(value);
    return (
      (endpoint.protocol === "http:" || endpoint.protocol === "https:") &&
      !endpoint.username &&
      !endpoint.password
    );
  } catch {
    return false;
  }
}

async function loadDiscovery() {
  if (!discoveryRequest) {
    discoveryRequest = (async () => {
      const response = await fetch(
        `${appConfig.oidc.issuer}${DISCOVERY_PATH}`,
        { headers: { Accept: "application/json" } },
      );
      if (!response.ok) {
        throw new Error("Unable to load IAM OpenID configuration.");
      }
      const document = (await response.json()) as OIDCDiscoveryDocument;
      if (
        document.issuer !== appConfig.oidc.issuer ||
        !isAbsoluteHttpEndpoint(document.authorization_endpoint) ||
        !isAbsoluteHttpEndpoint(document.token_endpoint) ||
        !isAbsoluteHttpEndpoint(document.end_session_endpoint) ||
        !isAbsoluteHttpEndpoint(document.jwks_uri) ||
        !document.code_challenge_methods_supported?.includes("S256") ||
        !document.id_token_signing_alg_values_supported?.includes("RS256")
      ) {
        throw new Error("The IAM OpenID configuration is incompatible.");
      }
      return document;
    })().catch((error) => {
      discoveryRequest = null;
      throw error;
    });
  }
  return discoveryRequest;
}

export function login(returnPath?: string) {
  if (!loginRequest) {
    loginRequest = (async () => {
      assertApplicationRedirectURI();
      const discovery = await loadDiscovery();
      const state = randomValue(32);
      const nonce = randomValue(32);
      const codeVerifier = randomValue(64);
      const challenge = await codeChallenge(codeVerifier);

      clearAuthorizationTransaction();
      storeAuthorizationTransaction({
        state,
        nonce,
        codeVerifier,
        returnPath: localReturnPath(returnPath),
      });

      const authorizationURL = new URL(discovery.authorization_endpoint);
      authorizationURL.search = new URLSearchParams({
        response_type: "code",
        client_id: appConfig.oidc.clientId,
        redirect_uri: appConfig.oidc.redirectUri,
        scope: "openid",
        state,
        nonce,
        code_challenge: challenge,
        code_challenge_method: "S256",
      }).toString();
      window.location.assign(authorizationURL.toString());
    })().catch((error) => {
      loginRequest = null;
      clearAuthorizationTransaction();
      throw error;
    });
  }
  return loginRequest;
}

async function exchangeAuthorizationCode(
  code: string,
  codeVerifier: string,
  discovery: OIDCDiscoveryDocument,
) {
  const body = new URLSearchParams({
    grant_type: "authorization_code",
    code,
    client_id: appConfig.oidc.clientId,
    redirect_uri: appConfig.oidc.redirectUri,
    code_verifier: codeVerifier,
  });
  const response = await fetch(discovery.token_endpoint, {
    method: "POST",
    headers: {
      Accept: "application/json",
      "Content-Type": "application/x-www-form-urlencoded",
    },
    body,
  });
  if (!response.ok) {
    throw new Error("The IAM rejected the authorization code.");
  }
  return (await response.json()) as OIDCTokenResponse;
}

async function completeCallback(search: string): Promise<CallbackResult> {
  try {
    assertApplicationRedirectURI();
    const transaction = getAuthorizationTransaction();
    const parameters = new URLSearchParams(search);
    const returnedState = parameters.get("state");
    if (!transaction || !returnedState || returnedState !== transaction.state) {
      throw new Error("The authorization response state is invalid.");
    }
    const authorizationError = parameters.get("error");
    if (authorizationError) {
      throw new Error(
        parameters.get("error_description") ||
          `IAM authorization failed: ${authorizationError}`,
      );
    }
    const code = parameters.get("code");
    if (!code) {
      throw new Error("The authorization response contains no code.");
    }

    const discovery = await loadDiscovery();
    const tokenResponse = await exchangeAuthorizationCode(
      code,
      transaction.codeVerifier,
      discovery,
    );
    if (
      !tokenResponse.access_token ||
      !tokenResponse.id_token ||
      typeof tokenResponse.token_type !== "string" ||
      tokenResponse.token_type.toLowerCase() !== "bearer" ||
      !Number.isFinite(tokenResponse.expires_in) ||
      tokenResponse.expires_in <= 0 ||
      !tokenResponse.scope?.split(/\s+/).includes("openid")
    ) {
      throw new Error("The IAM token response is invalid.");
    }

    const claims = await validateIDToken(
      tokenResponse.id_token,
      transaction.nonce,
      discovery,
    );
    const expiresAt = Math.min(
      Date.now() + tokenResponse.expires_in * 1000,
      claims.exp * 1000,
    );
    const authorization = decodeAccessTokenAuthorization(
      tokenResponse.access_token,
    );
    const session = {
      accessToken: tokenResponse.access_token,
      idToken: tokenResponse.id_token,
      expiresAt,
      principal: { id: claims.sub, displayName: claims.sub },
      roles: authorization.roles,
      permissions: authorization.permissions,
    };
    storeSession(session);
    return { returnPath: localReturnPath(transaction.returnPath), session };
  } finally {
    clearAuthorizationTransaction();
  }
}

export function handleCallback(search = window.location.search) {
  if (!callbackRequest || callbackRequest.search !== search) {
    callbackRequest = { search, promise: completeCallback(search) };
  }
  return callbackRequest.promise;
}

export function logoutLocal() {
  clearAuthorizationTransaction();
  clearSession();
  loginRequest = null;
  callbackRequest = null;
}

export async function logoutFromIAM(idTokenHint: string) {
  if (!idTokenHint) {
    throw new Error("The current RP session has no ID token for IAM logout.");
  }
  assertApplicationRedirectURI();
  const discovery = await loadDiscovery();
  const endSessionURL = new URL(discovery.end_session_endpoint);
  endSessionURL.search = new URLSearchParams({
    id_token_hint: idTokenHint,
    post_logout_redirect_uri: appConfig.oidc.postLogoutRedirectUri,
  }).toString();
  window.location.replace(endSessionURL.toString());
}

export function getSession() {
  return getStoredSession();
}

export function getAccessToken() {
  return getStoredSession()?.accessToken ?? null;
}
