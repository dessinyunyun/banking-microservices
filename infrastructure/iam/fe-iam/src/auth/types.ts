import type { User } from "../modules/users/types";
import type { ApiResponse } from "../api/types";

export interface AuthSession {
  user: User;
  roles: string[];
  permissions: string[];
  access_token: string;
  refresh_token: string;
  expired_at: string;
  token_type: string;
}

export type AuthResponse = ApiResponse<AuthSession>;

export type TokenRefreshData = Pick<
  AuthSession,
  "access_token" | "refresh_token" | "expired_at" | "token_type"
>;

export type TokenRefreshResponse = ApiResponse<TokenRefreshData>;

export interface AuthorizationLoginRequest {
  identifier: string;
  password: string;
  authorization_transaction: string;
}

export interface AuthorizationLoginResult {
  redirect_url: string;
}

export type AuthorizationLoginResponse = ApiResponse<AuthorizationLoginResult>;
