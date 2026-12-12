import { appConfig } from "../config/app";
import type {
  IDTokenClaims,
  OIDCDiscoveryDocument,
} from "./types";

interface JWTHeader {
  alg?: string;
  kid?: string;
}

interface JSONWebKey extends JsonWebKey {
  kid?: string;
  use?: string;
  alg?: string;
}

interface JSONWebKeySet {
  keys: JSONWebKey[];
}

interface AccessTokenAuthorizationClaims {
  roles?: unknown;
  permissions?: unknown;
}

function decodeBase64URL(value: string) {
  const normalized = value.replace(/-/g, "+").replace(/_/g, "/");
  const padded = normalized.padEnd(
    normalized.length + ((4 - (normalized.length % 4)) % 4),
    "=",
  );
  const bytes = Uint8Array.from(atob(padded), (character) =>
    character.charCodeAt(0),
  );
  return bytes;
}

function decodeJSON<T>(value: string): T {
  const bytes = decodeBase64URL(value);
  return JSON.parse(new TextDecoder().decode(bytes)) as T;
}

function stringArray(value: unknown): string[] {
  if (!Array.isArray(value) || !value.every((item) => typeof item === "string")) {
    return [];
  }
  return value;
}

export function decodeAccessTokenAuthorization(token: string) {
  try {
    const segments = token.split(".");
    if (segments.length !== 3) {
      return { roles: [], permissions: [] };
    }
    const claims = decodeJSON<AccessTokenAuthorizationClaims>(segments[1]);
    return {
      roles: stringArray(claims.roles),
      permissions: stringArray(claims.permissions),
    };
  } catch {
    return { roles: [], permissions: [] };
  }
}

function audienceContainsClient(audience: string | string[]) {
  return Array.isArray(audience)
    ? audience.includes(appConfig.oidc.clientId)
    : audience === appConfig.oidc.clientId;
}

async function loadSigningKey(discovery: OIDCDiscoveryDocument, kid: string) {
  const response = await fetch(discovery.jwks_uri, {
    headers: { Accept: "application/json" },
  });
  if (!response.ok) {
    throw new Error("Unable to load the IAM signing keys.");
  }

  const keySet = (await response.json()) as JSONWebKeySet;
  const key = keySet.keys?.find((candidate) => candidate.kid === kid);
  if (
    !key ||
    key.kty !== "RSA" ||
    (key.use && key.use !== "sig") ||
    (key.alg && key.alg !== "RS256")
  ) {
    throw new Error("The ID token signing key is not trusted.");
  }

  return crypto.subtle.importKey(
    "jwk",
    key,
    { name: "RSASSA-PKCS1-v1_5", hash: "SHA-256" },
    false,
    ["verify"],
  );
}

export async function validateIDToken(
  token: string,
  expectedNonce: string,
  discovery: OIDCDiscoveryDocument,
) {
  const segments = token.split(".");
  if (segments.length !== 3) {
    throw new Error("The IAM returned a malformed ID token.");
  }

  const [encodedHeader, encodedClaims, encodedSignature] = segments;
  const header = decodeJSON<JWTHeader>(encodedHeader);
  const claims = decodeJSON<Partial<IDTokenClaims>>(encodedClaims);
  if (header.alg !== "RS256" || !header.kid) {
    throw new Error("The ID token must use a known RS256 signing key.");
  }

  const signingKey = await loadSigningKey(discovery, header.kid);
  const validSignature = await crypto.subtle.verify(
    "RSASSA-PKCS1-v1_5",
    signingKey,
    decodeBase64URL(encodedSignature),
    new TextEncoder().encode(`${encodedHeader}.${encodedClaims}`),
  );
  if (!validSignature) {
    throw new Error("The ID token signature is invalid.");
  }

  if (
    claims.iss !== appConfig.oidc.issuer ||
    !claims.aud ||
    !audienceContainsClient(claims.aud) ||
    typeof claims.exp !== "number" ||
    claims.exp <= Math.floor(Date.now() / 1000) ||
    claims.nonce !== expectedNonce ||
    typeof claims.sub !== "string" ||
    claims.sub.length === 0
  ) {
    throw new Error("The ID token identity claims are invalid.");
  }

  return claims as IDTokenClaims;
}
