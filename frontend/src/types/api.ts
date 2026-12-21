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
