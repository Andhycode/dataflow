import type {
  RecordCategory,
  RecordsCountResponse,
  RecordStatus,
  RecordsDirection,
  RecordsOrder,
  RecordsResponse,
  RecordsSort,
} from '../types/api';
import { apiClient } from './api';

export interface RecordsQueryParams {
  limit: number;
  cursor?: string;
  page?: number;
  direction?: RecordsDirection;
  category?: RecordCategory;
  status?: RecordStatus;
  q?: string;
  sort: RecordsSort;
  order: RecordsOrder;
}

export interface RecordsCountParams {
  category?: RecordCategory;
  status?: RecordStatus;
  q?: string;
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

  if (params.page !== undefined) {
    query.page = params.page;
  } else if (params.cursor) {
    query.cursor = params.cursor;
  }
  if (params.direction) {
    query.direction = params.direction;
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

export async function fetchRecordsCount(
  params: RecordsCountParams,
  signal?: AbortSignal,
): Promise<RecordsCountResponse> {
  const query: Record<string, string> = {};

  if (params.category) {
    query.category = params.category;
  }
  if (params.status) {
    query.status = params.status;
  }
  if (params.q) {
    query.q = params.q;
  }

  const response = await apiClient.get<RecordsCountResponse>('/api/v1/records/count', {
    params: query,
    signal,
  });
  return response.data;
}
