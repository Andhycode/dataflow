import { useQuery } from '@tanstack/react-query';
import { fetchDashboard } from '../services/dashboard';

export const DASHBOARD_QUERY_KEY = ['dashboard'] as const;

export function useDashboardQuery() {
  return useQuery({
    queryKey: DASHBOARD_QUERY_KEY,
    queryFn: ({ signal }) => fetchDashboard(signal),
    retry: false,
  });
}
