import { useQuery } from '@tanstack/react-query';
import { getHealth } from '../services/health';

export function useHealthCheck() {
  return useQuery({
    queryKey: ['health'],
    queryFn: getHealth,
    retry: false,
  });
}
