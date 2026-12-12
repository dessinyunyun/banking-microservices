import axios from "axios";

import { appConfig } from "../config/app";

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

export default api;
