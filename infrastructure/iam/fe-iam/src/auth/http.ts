import type {
  AxiosError,
  AxiosInstance,
  InternalAxiosRequestConfig,
} from "axios";

import { authStorage } from "./storage";
import { refreshAccessToken } from "./token";

interface RetryConfig extends InternalAxiosRequestConfig {
  _retry?: boolean;
  skipAuthRedirect?: boolean;
}

let refreshPromise: Promise<string> | null = null;
const installedClients = new WeakSet<AxiosInstance>();

function getRefreshedAccessToken() {
  if (!refreshPromise) {
    refreshPromise = refreshAccessToken().finally(() => {
      refreshPromise = null;
    });
  }

  return refreshPromise;
}

function clearSessionAndRedirect() {
  authStorage.clear();

  if (window.location.pathname !== "/signin") {
    window.location.replace("/signin");
  }
}

export function installAuthenticatedHttp(client: AxiosInstance) {
  if (installedClients.has(client)) return;

  client.interceptors.request.use((config: InternalAxiosRequestConfig) => {
    const token = authStorage.getAccessToken();

    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }

    return config;
  });

  client.interceptors.response.use(
    (response) => response,
    async (error: AxiosError) => {
      const originalRequest = error.config as RetryConfig;

      if (
        error.response?.status === 401 &&
        originalRequest &&
        !originalRequest.skipAuthRedirect &&
        !originalRequest._retry
      ) {
        originalRequest._retry = true;

        try {
          const newToken = await getRefreshedAccessToken();

          originalRequest.headers.Authorization = `Bearer ${newToken}`;

          return client(originalRequest);
        } catch (refreshError) {
          clearSessionAndRedirect();

          return Promise.reject(refreshError);
        }
      }

      return Promise.reject(error);
    },
  );

  installedClients.add(client);
}
