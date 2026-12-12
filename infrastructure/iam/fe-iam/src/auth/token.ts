import { createApiClient } from "../api/client";
import { authStorage } from "./storage";
import type { TokenRefreshResponse } from "./types";

const tokenApi = createApiClient();

export async function refreshAccessToken(): Promise<string> {
  const refreshToken = authStorage.getRefreshToken();

  if (!refreshToken) {
    throw new Error("Refresh token not found");
  }

  const response = await tokenApi.post<TokenRefreshResponse>("/auth/refresh", {
    refresh_token: refreshToken,
  });
  const tokens = response.data.data;

  authStorage.updateSessionTokens(tokens);

  return tokens.access_token;
}
