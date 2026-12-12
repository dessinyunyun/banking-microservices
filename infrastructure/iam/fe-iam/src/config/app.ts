import { environment } from "./env";

export const appConfig = Object.freeze({
  name: environment.appName,
  api: Object.freeze({
    baseUrl: environment.apiBaseUrl,
  }),
  presentation: Object.freeze({
    locale: environment.locale,
    timeZone: environment.timeZone,
  }),
});
