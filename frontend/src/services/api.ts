import axios from 'axios';
import { normalizeApiError } from '../utils/apiError';

const configuredBaseUrl = import.meta.env.VITE_API_BASE_URL?.trim() ?? '';

export const apiClient = axios.create({
  baseURL: configuredBaseUrl.replace(/\/+$/, ''),
  timeout: 10_000,
  headers: {
    Accept: 'application/json',
  },
});

apiClient.interceptors.response.use(
  (response) => response,
  (error: unknown) => Promise.reject(normalizeApiError(error)),
);
