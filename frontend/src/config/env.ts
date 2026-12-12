interface ApplicationEnvironment {
  appName: string;
  apiBaseUrl: string;
  locale: string;
  timeZone: string;
  oidcIssuer: string;
  oidcClientId: string;
  oidcRedirectUri: string;
  oidcPostLogoutRedirectUri: string;
  oidcDefaultRoute: string;
}

function readEnvironmentValue(value: string | undefined, fallback: string) {
  const normalized = value?.trim();
  return normalized || fallback;
}

function readApiBaseUrl(value: string | undefined) {
  const apiBaseUrl = readEnvironmentValue(
    value,
    "http://localhost:8080/api/v1",
  );
  const parsed = new URL(apiBaseUrl);

  if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
    throw new Error("VITE_API_URL must use http or https");
  }

  return apiBaseUrl.replace(/\/+$/, "");
}

function readAbsoluteHttpUrl(
  name: string,
  value: string | undefined,
  fallback: string,
) {
  const normalized = readEnvironmentValue(value, fallback);
  const parsed = new URL(normalized);

  if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
    throw new Error(`${name} must use http or https`);
  }
  if (parsed.username || parsed.password || parsed.search || parsed.hash) {
    throw new Error(`${name} must not contain credentials, query, or fragment`);
  }

  return normalized.replace(/\/+$/, "");
}

function readApplicationRoute(value: string | undefined) {
  const route = readEnvironmentValue(value, "/");
  if (!route.startsWith("/") || route.startsWith("//")) {
    throw new Error("VITE_OIDC_DEFAULT_ROUTE must be an application-local path");
  }
  return route;
}

export const environment: Readonly<ApplicationEnvironment> = Object.freeze({
  appName: readEnvironmentValue(
    import.meta.env.VITE_APP_NAME,
    "Banking Microservices",
  ),
  apiBaseUrl: readApiBaseUrl(import.meta.env.VITE_API_URL),
  locale: readEnvironmentValue(import.meta.env.VITE_LOCALE, "id-ID"),
  timeZone: readEnvironmentValue(
    import.meta.env.VITE_TIME_ZONE,
    "Asia/Jakarta",
  ),
  oidcIssuer: readAbsoluteHttpUrl(
    "VITE_OIDC_ISSUER",
    import.meta.env.VITE_OIDC_ISSUER,
    "http://iam.localhost:8081",
  ),
  oidcClientId: readEnvironmentValue(
    import.meta.env.VITE_OIDC_CLIENT_ID,
    "banking-frontend",
  ),
  oidcRedirectUri: readAbsoluteHttpUrl(
    "VITE_OIDC_REDIRECT_URI",
    import.meta.env.VITE_OIDC_REDIRECT_URI,
    "http://iam.localhost:5174/auth/callback",
  ),
  oidcPostLogoutRedirectUri: readAbsoluteHttpUrl(
    "VITE_OIDC_POST_LOGOUT_REDIRECT_URI",
    import.meta.env.VITE_OIDC_POST_LOGOUT_REDIRECT_URI,
    "http://iam.localhost:5174/auth/signed-out",
  ),
  oidcDefaultRoute: readApplicationRoute(
    import.meta.env.VITE_OIDC_DEFAULT_ROUTE,
  ),
});
