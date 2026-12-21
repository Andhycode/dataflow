export interface ApiErrorPayload {
  error: {
    code: string;
    message: string;
  };
}

export interface HealthResponse {
  status: 'ok' | 'unavailable';
  checks: {
    database: 'ok' | 'unavailable';
  };
}

export interface AuthUser {
  id: number;
  email: string;
  created_at?: string;
}

export interface LoginPayload {
  email: string;
  password: string;
}

export interface RegisterPayload {
  email: string;
  password: string;
}

export interface RegisterResponse {
  data: AuthUser;
}

export interface LoginResponse {
  data: {
    token: string;
    token_type: 'Bearer';
    expires_at: string;
    user: Pick<AuthUser, 'id' | 'email'>;
  };
}

export interface MeResponse {
  data: AuthUser;
}
