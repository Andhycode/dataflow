import { useQuery } from '@tanstack/react-query';
import { fetchRecords, type RecordsQueryParams } from '../services/records';

export function useRecordsQuery(params: RecordsQueryParams) {
  return useQuery({
    queryKey: [
      'records',
      params.limit,
      params.cursor ?? '',
      params.category ?? '',
      params.status ?? '',
      params.q ?? '',
      params.sort,
      params.order,
    ],
    queryFn: ({ signal }) => fetchRecords(params, signal),
    retry: false,
  });
}
