import axios from 'axios';
import { normalizeApiError } from '../utils/apiError';
import { getAuthToken, notifySessionExpired } from './authSession';

const configuredBaseUrl = import.meta.env.VITE_API_BASE_URL?.trim() ?? '';

export const apiClient = axios.create({
  baseURL: configuredBaseUrl.replace(/\/+$/, ''),
  timeout: 10_000,
  headers: {
    Accept: 'application/json',
  },
});

apiClient.interceptors.request.use((config) => {
  const token = getAuthToken();
  if (token) {
    config.headers.set('Authorization', `Bearer ${token}`);
  }
  return config;
});

apiClient.interceptors.response.use(
  (response) => response,
  (error: unknown) => {
    const normalized = normalizeApiError(error);
    const requestUrl = axios.isAxiosError(error) ? (error.config?.url ?? '') : '';
    const isLoginRequest = requestUrl.endsWith('/api/v1/auth/login');

    if (normalized.status === 401 && !isLoginRequest) {
      notifySessionExpired();
    }

    return Promise.reject(normalized);
  },
);
