import api, { createApiClient } from "../api/client";
import type { SignInRequest } from "../session/types";
import { authStorage } from "./storage";
import type {
  AuthResponse,
  AuthSession,
  AuthorizationLoginRequest,
  AuthorizationLoginResponse,
  AuthorizationLoginResult,
} from "./types";

const browserSessionApi = createApiClient();

export async function login(request: SignInRequest): Promise<AuthSession> {
  const response = await api.post<AuthResponse>("/auth/login", request, {
    skipAuthRedirect: true,
  });

  return response.data.data;
}

export async function logout(): Promise<void> {
  const refreshToken = authStorage.getRefreshToken();

  if (!refreshToken) return;

  await api.post("/auth/logout", {
    refresh_token: refreshToken,
  });
}

export async function loginForAuthorization(
  request: AuthorizationLoginRequest,
): Promise<AuthorizationLoginResult> {
  const response = await browserSessionApi.post<AuthorizationLoginResponse>(
    "/oidc/session/login",
    request,
    {
      withCredentials: true,
      skipAuthRedirect: true,
    },
  );

  return response.data.data;
}

export async function logoutBrowserSession(): Promise<void> {
  await browserSessionApi.post(
    "/oidc/session/logout",
    {},
    {
      withCredentials: true,
      skipAuthRedirect: true,
    },
  );
}
