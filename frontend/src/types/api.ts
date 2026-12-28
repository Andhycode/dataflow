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

export type UserRole = 'admin' | 'operator' | 'viewer';

export interface AuthUser {
  id: number;
  email: string;
  role: UserRole;
  created_at?: string;
}

export interface UsersPageInfo {
  limit: number;
  has_more: boolean;
  next_cursor: string;
}

export interface UsersResponse {
  data: AuthUser[];
  page: UsersPageInfo;
}

export interface UpdateUserRoleResponse {
  data: AuthUser;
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
    user: Pick<AuthUser, 'id' | 'email' | 'role'>;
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

export type RecordsDirection = 'forward' | 'reverse';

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
  has_more_forward: boolean;
  has_more_reverse: boolean;
  next_cursor: string;
  prev_cursor: string;
}

export interface RecordsResponse {
  data: RecordItem[];
  page: RecordsPageInfo;
}

export interface RecordsCountResponse {
  count: number;
}

export interface DashboardSummary {
  total: number;
  active: number;
  inactive: number;
  pending: number;
}

export interface DashboardCategoryCount {
  category: RecordCategory;
  count: number;
}

export interface DashboardStatusCount {
  status: RecordStatus;
  count: number;
}

export interface DashboardData {
  summary: DashboardSummary;
  categories: DashboardCategoryCount[];
  statuses: DashboardStatusCount[];
  recent_records: RecordItem[];
}

export interface DashboardResponse {
  data: DashboardData;
}
