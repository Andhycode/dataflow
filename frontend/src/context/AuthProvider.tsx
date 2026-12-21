import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react';
import { getCurrentUser, loginAccount, registerAccount } from '../services/auth';
import {
  clearAuthToken,
  getAuthToken,
  notifySessionExpired,
  storeAuthToken,
  subscribeToUnauthorized,
} from '../services/authSession';
import type { AuthUser, LoginPayload, RegisterPayload } from '../types/api';
import { ApiClientError } from '../utils/apiError';
import { AuthContext, type AuthContextValue, type AuthStatus } from './authContext';

const ME_QUERY_KEY = ['auth', 'me'] as const;

async function fetchSessionUser(): Promise<AuthUser> {
  try {
    return await getCurrentUser();
  } catch (error) {
    if (!(error instanceof ApiClientError && error.status === 401)) {
      notifySessionExpired();
    }
    throw error;
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient();
  const [token, setToken] = useState<string | null>(() => getAuthToken());

  useEffect(
    () =>
      subscribeToUnauthorized(() => {
        setToken(null);
      }),
    [],
  );

  useEffect(() => {
    if (token === null) {
      queryClient.removeQueries({ queryKey: ME_QUERY_KEY });
    }
  }, [queryClient, token]);

  const meQuery = useQuery({
    queryKey: ME_QUERY_KEY,
    queryFn: fetchSessionUser,
    enabled: Boolean(token),
    retry: false,
    staleTime: Infinity,
  });

  const login = useCallback(
    async (credentials: LoginPayload) => {
      const result = await loginAccount(credentials);
      storeAuthToken(result.token);
      queryClient.setQueryData<AuthUser>(ME_QUERY_KEY, {
        id: result.user.id,
        email: result.user.email,
      });
      setToken(result.token);
    },
    [queryClient],
  );

  const register = useCallback(async (credentials: RegisterPayload) => {
    return registerAccount(credentials);
  }, []);

  const logout = useCallback(() => {
    clearAuthToken();
    setToken(null);
  }, []);

  let status: AuthStatus;
  if (!token) {
    status = 'unauthenticated';
  } else if (meQuery.isPending) {
    status = 'checking';
  } else if (meQuery.isSuccess) {
    status = 'authenticated';
  } else {
    status = 'unauthenticated';
  }

  const user = status === 'authenticated' ? (meQuery.data ?? null) : null;

  const value = useMemo<AuthContextValue>(
    () => ({ status, user, login, register, logout }),
    [status, user, login, register, logout],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}
