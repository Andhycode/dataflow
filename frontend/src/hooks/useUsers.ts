import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AUTH_ME_QUERY_KEY } from '../context/authContext';
import { fetchUsers, updateUserRole, type UsersQueryParams } from '../services/users';
import type { AuthUser, UserRole, UsersResponse } from '../types/api';

export function useUsersQuery(params: UsersQueryParams) {
  return useQuery({
    queryKey: ['users', params.limit, params.cursor ?? ''],
    queryFn: ({ signal }) => fetchUsers(params, signal),
    retry: false,
  });
}

interface UpdateUserRoleVariables {
  userId: number;
  role: UserRole;
}

export function useUpdateUserRoleMutation() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ userId, role }: UpdateUserRoleVariables) => updateUserRole(userId, role),
    onSuccess: (updated) => {
      const currentUser = queryClient.getQueryData<AuthUser>(AUTH_ME_QUERY_KEY);
      if (currentUser && currentUser.id === updated.id) {
        queryClient.setQueryData<AuthUser>(AUTH_ME_QUERY_KEY, updated);
      }
      queryClient.setQueriesData<UsersResponse>({ queryKey: ['users'] }, (current) => {
        if (!current) {
          return current;
        }
        return {
          ...current,
          data: current.data.map((user) => (user.id === updated.id ? updated : user)),
        };
      });
      void queryClient.invalidateQueries({ queryKey: ['users'] });
    },
  });
}
