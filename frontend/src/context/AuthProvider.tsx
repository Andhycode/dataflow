import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react';
import { getCurrentUser, loginAccount, registerAccount } from '../services/auth';
import {
  clearAuthToken,
  getAuthToken,
  storeAuthToken,
  subscribeToUnauthorized,
} from '../services/authSession';
import type { AuthUser, LoginPayload, RegisterPayload } from '../types/api';
import { AuthContext, AUTH_ME_QUERY_KEY, type AuthContextValue, type AuthStatus } from './authContext';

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
      queryClient.removeQueries({ queryKey: AUTH_ME_QUERY_KEY });
    }
  }, [queryClient, token]);

  // Respons 401 sudah ditangani terpusat oleh apiClient (notifySessionExpired);
  // error lain (429/500/jaringan) tidak boleh menghapus token/sesi.
  const meQuery = useQuery({
    queryKey: AUTH_ME_QUERY_KEY,
    queryFn: getCurrentUser,
    enabled: Boolean(token),
    retry: false,
    staleTime: Infinity,
    refetchOnWindowFocus: 'always',
    refetchOnReconnect: 'always',
  });

  const login = useCallback(
    async (credentials: LoginPayload) => {
      const result = await loginAccount(credentials);
      storeAuthToken(result.token);
      queryClient.setQueryData<AuthUser>(AUTH_ME_QUERY_KEY, {
        id: result.user.id,
        email: result.user.email,
        role: result.user.role,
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
  } else if (meQuery.data) {
    // Data terakhir tetap dipakai bila refetch background gagal sementara;
    // sesi hanya diakhiri oleh respons 401.
    status = 'authenticated';
  } else if (meQuery.isPending) {
    status = 'checking';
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
