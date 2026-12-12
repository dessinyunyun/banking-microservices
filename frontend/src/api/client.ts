import axios from "axios";

import { appConfig } from "../config/app";
import { getAccessToken, logoutLocal } from "../auth/oidc";

export function createApiClient() {
  return axios.create({
    baseURL: appConfig.api.baseUrl,
    timeout: 30000,
    headers: {
      "Content-Type": "application/json",
    },
  });
}

const api = createApiClient();

api.interceptors.request.use((request) => {
  request.headers.set("X-Correlation-ID", crypto.randomUUID());
  const accessToken = getAccessToken();
  if (accessToken) {
    request.headers.set("Authorization", `Bearer ${accessToken}`);
  }
  return request;
});

api.interceptors.response.use(
  (response) => response,
  (error: unknown) => {
    if (axios.isAxiosError(error) && error.response?.status === 401) {
      logoutLocal();
    }
    return Promise.reject(error);
  },
);

export default api;
