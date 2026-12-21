import type { HealthResponse } from '../types/api';
import { apiClient } from './api';

export async function getHealth(): Promise<HealthResponse> {
  const response = await apiClient.get<HealthResponse>('/healthz', {
    validateStatus: (status) => status === 200 || status === 503,
  });
  return response.data;
}
