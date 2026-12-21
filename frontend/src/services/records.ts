import type {
  RecordCategory,
  RecordStatus,
  RecordsOrder,
  RecordsResponse,
  RecordsSort,
} from '../types/api';
import { apiClient } from './api';

export interface RecordsQueryParams {
  limit: number;
  cursor?: string;
  category?: RecordCategory;
  status?: RecordStatus;
  q?: string;
  sort: RecordsSort;
  order: RecordsOrder;
}

export async function fetchRecords(
  params: RecordsQueryParams,
  signal?: AbortSignal,
): Promise<RecordsResponse> {
  const query: Record<string, string | number> = {
    limit: params.limit,
    sort: params.sort,
    order: params.order,
  };

  if (params.cursor) {
    query.cursor = params.cursor;
  }
  if (params.category) {
    query.category = params.category;
  }
  if (params.status) {
    query.status = params.status;
  }
  if (params.q) {
    query.q = params.q;
  }

  const response = await apiClient.get<RecordsResponse>('/api/v1/records', {
    params: query,
    signal,
  });
  return response.data;
}
