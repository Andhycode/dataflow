import axios from 'axios';
import type { ApiErrorPayload } from '../types/api';

const FALLBACK_MESSAGE = 'Terjadi kesalahan saat menghubungi server.';

export class ApiClientError extends Error {
  readonly code: string;
  readonly status?: number;

  constructor(code: string, message: string, status?: number) {
    super(message);
    this.name = 'ApiClientError';
    this.code = code;
    this.status = status;
  }
}

function hasApiErrorPayload(value: unknown): value is ApiErrorPayload {
  if (typeof value !== 'object' || value === null || !('error' in value)) {
    return false;
  }

  const { error } = value as { error: unknown };
  if (typeof error !== 'object' || error === null) {
    return false;
  }

  return (
    'code' in error &&
    'message' in error &&
    typeof (error as { code: unknown }).code === 'string' &&
    typeof (error as { message: unknown }).message === 'string'
  );
}

export function getApiErrorMessage(error: unknown): string {
  if (error instanceof ApiClientError) {
    return error.message;
  }

  if (error instanceof Error && error.message) {
    return error.message;
  }

  return FALLBACK_MESSAGE;
}

export function normalizeApiError(error: unknown): ApiClientError {
  if (error instanceof ApiClientError) {
    return error;
  }

  if (axios.isAxiosError(error)) {
    const status = error.response?.status;
    const payload: unknown = error.response?.data;

    if (hasApiErrorPayload(payload)) {
      return new ApiClientError(payload.error.code, payload.error.message, status);
    }

    if (error.code === 'ERR_CANCELED') {
      return new ApiClientError('CANCELED', 'Permintaan dibatalkan.');
    }

    if (error.code === 'ECONNABORTED' || error.code === 'ETIMEDOUT') {
      return new ApiClientError('TIMEOUT', 'Permintaan ke server melewati batas waktu.');
    }

    if (!error.response) {
      return new ApiClientError('NETWORK_ERROR', 'Tidak dapat terhubung ke backend DataFlow.');
    }

    return new ApiClientError('HTTP_ERROR', FALLBACK_MESSAGE, status);
  }

  if (error instanceof Error && error.message) {
    return new ApiClientError('UNKNOWN_ERROR', error.message);
  }

  return new ApiClientError('UNKNOWN_ERROR', FALLBACK_MESSAGE);
}
