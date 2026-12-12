import { environment } from "./env";

export const appConfig = Object.freeze({
  name: environment.appName,
  api: Object.freeze({
    baseUrl: environment.apiBaseUrl,
  }),
  oidc: Object.freeze({
    issuer: environment.oidcIssuer,
    clientId: environment.oidcClientId,
    redirectUri: environment.oidcRedirectUri,
    postLogoutRedirectUri: environment.oidcPostLogoutRedirectUri,
    defaultRoute: environment.oidcDefaultRoute,
  }),
  presentation: Object.freeze({
    locale: environment.locale,
    timeZone: environment.timeZone,
  }),
});
