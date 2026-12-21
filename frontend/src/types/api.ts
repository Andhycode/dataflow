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

export type RecordCategory =
  | 'electronics'
  | 'fashion'
  | 'home'
  | 'books'
  | 'sports'
  | 'toys'
  | 'food'
  | 'health';

export type RecordStatus = 'active' | 'inactive' | 'pending';

export type RecordsSort = 'created_at' | 'amount';

export type RecordsOrder = 'asc' | 'desc';

export interface RecordItem {
  id: number;
  code: string;
  name: string;
  category: RecordCategory;
  status: RecordStatus;
  amount: string;
  created_at: string;
}

export interface RecordsPageInfo {
  limit: number;
  has_more: boolean;
  next_cursor: string;
}

export interface RecordsResponse {
  data: RecordItem[];
  page: RecordsPageInfo;
}
