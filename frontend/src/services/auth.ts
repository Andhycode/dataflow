import type {
  AuthUser,
  LoginPayload,
  LoginResponse,
  MeResponse,
  RegisterPayload,
  RegisterResponse,
} from '../types/api';
import { apiClient } from './api';

export async function registerAccount(payload: RegisterPayload): Promise<AuthUser> {
  const response = await apiClient.post<RegisterResponse>('/api/v1/auth/register', payload);
  return response.data.data;
}

export async function loginAccount(payload: LoginPayload): Promise<LoginResponse['data']> {
  const response = await apiClient.post<LoginResponse>('/api/v1/auth/login', payload);
  return response.data.data;
}

export async function getCurrentUser(): Promise<AuthUser> {
  const response = await apiClient.get<MeResponse>('/api/v1/auth/me');
  return response.data.data;
}
