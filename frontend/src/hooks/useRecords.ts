import { useQuery } from '@tanstack/react-query';
import {
  fetchRecords,
  fetchRecordsCount,
  type RecordsCountParams,
  type RecordsQueryParams,
} from '../services/records';

export function recordsQueryKey(params: RecordsQueryParams) {
  return [
    'records',
    params.limit,
    params.cursor ?? '',
    params.page ?? '',
    params.direction ?? 'forward',
    params.category ?? '',
    params.status ?? '',
    params.q ?? '',
    params.sort,
    params.order,
  ] as const;
}

export function recordsQueryOptions(params: RecordsQueryParams) {
  return {
    queryKey: recordsQueryKey(params),
    queryFn: ({ signal }: { signal: AbortSignal }) => fetchRecords(params, signal),
    retry: false,
  };
}

export function useRecordsQuery(params: RecordsQueryParams) {
  return useQuery(recordsQueryOptions(params));
}

export function useRecordsCountQuery(params: RecordsCountParams) {
  return useQuery({
    queryKey: [
      'records',
      'count',
      params.category ?? '',
      params.status ?? '',
      params.q ?? '',
    ],
    queryFn: ({ signal }) => fetchRecordsCount(params, signal),
    retry: false,
  });
}
