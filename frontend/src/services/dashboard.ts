import type { DashboardData, DashboardResponse } from '../types/api';
import { apiClient } from './api';

// Backend memberi timeout agregasi dashboard 15 detik; client diberi ruang
// tambahan agar agregasi cold (~9 detik) dan jaringan tidak terputus lebih dulu.
export const DASHBOARD_TIMEOUT_MS = 25_000;

export async function fetchDashboard(signal?: AbortSignal): Promise<DashboardData> {
  const response = await apiClient.get<DashboardResponse>('/api/v1/dashboard', {
    signal,
    timeout: DASHBOARD_TIMEOUT_MS,
  });
  return response.data.data;
}
