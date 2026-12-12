interface ApplicationEnvironment {
  appName: string;
  apiBaseUrl: string;
  locale: string;
  timeZone: string;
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

export const environment: Readonly<ApplicationEnvironment> = Object.freeze({
  appName: readEnvironmentValue(import.meta.env.VITE_APP_NAME, "IAM"),
  apiBaseUrl: readApiBaseUrl(import.meta.env.VITE_API_URL),
  locale: readEnvironmentValue(import.meta.env.VITE_LOCALE, "id-ID"),
  timeZone: readEnvironmentValue(
    import.meta.env.VITE_TIME_ZONE,
    "Asia/Jakarta",
  ),
});
