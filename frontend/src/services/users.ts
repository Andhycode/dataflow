import type { AuthUser, UpdateUserRoleResponse, UsersResponse, UserRole } from '../types/api';
import { apiClient } from './api';

export interface UsersQueryParams {
  limit: number;
  cursor?: string;
}

export async function fetchUsers(
  params: UsersQueryParams,
  signal?: AbortSignal,
): Promise<UsersResponse> {
  const response = await apiClient.get<UsersResponse>('/api/v1/users', {
    params: {
      limit: params.limit,
      cursor: params.cursor,
    },
    signal,
  });
  return response.data;
}

export async function updateUserRole(userId: number, role: UserRole): Promise<AuthUser> {
  const response = await apiClient.patch<UpdateUserRoleResponse>(
    `/api/v1/users/${userId}/role`,
    { role },
  );
  return response.data.data;
}
