export interface SignInRequest {
  identifier: string;
  password: string;
}

export interface SessionPrincipal {
  username: string;
  email: string;
}
