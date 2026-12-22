import type { ChangeEvent } from 'react';
import type { AuthUser, UserRole } from '../../types/api';
import { cn } from '../../utils/cn';
import { formatDateTime } from '../../utils/records';
import { getRoleBadgeVariant, getRoleLabel, USER_ROLES } from '../../utils/roles';
import { Badge } from '../ui/Badge';
import { Button } from '../ui/Button';
import { Select } from '../ui/Select';

const headerCellClass =
  'whitespace-nowrap border-b border-border px-3 py-3 text-meta font-semibold uppercase tracking-[0.08em] text-muted sm:px-4';
const cellClass = 'px-3 py-3.5 sm:px-4';

export interface UsersTableProps {
  users: AuthUser[];
  currentUserId?: number;
  selectedRoles: Record<number, UserRole>;
  pending: boolean;
  pendingUserId?: number;
  onRoleChange: (userId: number, role: UserRole) => void;
  onSaveRole: (user: AuthUser) => void;
}

function UsersTableHead() {
  return (
    <thead className="bg-surface-muted">
      <tr>
        <th scope="col" className={cn(headerCellClass, 'text-left')}>
          Email
        </th>
        <th scope="col" className={cn(headerCellClass, 'text-left')}>
          Peran saat ini
        </th>
        <th scope="col" className={cn(headerCellClass, 'text-left')}>
          Terdaftar
        </th>
        <th scope="col" className={cn(headerCellClass, 'text-left')}>
          Ubah peran
        </th>
      </tr>
    </thead>
  );
}

export function UsersTable({
  users,
  currentUserId,
  selectedRoles,
  pending,
  pendingUserId,
  onRoleChange,
  onSaveRole,
}: UsersTableProps) {
  return (
    <div
      role="region"
      aria-label="Tabel pengguna"
      tabIndex={0}
      className="focus-ring overflow-x-auto"
    >
      <table className="w-full min-w-[44rem] border-collapse text-left">
        <caption className="sr-only">Daftar pengguna DataFlow</caption>
        <UsersTableHead />
        <tbody>
          {users.map((user) => {
            const selectedRole = selectedRoles[user.id] ?? user.role;
            const isDirty = selectedRole !== user.role;
            const isSavingThisRow = pending && pendingUserId === user.id;

            return (
              <tr
                key={user.id}
                className="border-b border-border transition-colors last:border-0 hover:bg-surface-muted/50"
              >
                <td className={cellClass}>
                  <div className="flex min-w-0 items-center gap-2">
                    <span className="break-all text-label font-medium text-foreground">
                      {user.email}
                    </span>
                    {user.id === currentUserId ? <Badge variant="neutral">Anda</Badge> : null}
                  </div>
                </td>
                <td className={cn(cellClass, 'whitespace-nowrap')}>
                  <Badge variant={getRoleBadgeVariant(user.role)}>{getRoleLabel(user.role)}</Badge>
                </td>
                <td className={cn(cellClass, 'whitespace-nowrap text-label text-muted')}>
                  {user.created_at ? (
                    <time dateTime={user.created_at} title={user.created_at}>
                      {formatDateTime(user.created_at)}
                    </time>
                  ) : (
                    '—'
                  )}
                </td>
                <td className={cellClass}>
                  <div className="flex min-w-56 items-center gap-2">
                    <div className="min-w-32 flex-1">
                      <Select
                        label={`Peran untuk ${user.email}`}
                        hideLabel
                        value={selectedRole}
                        disabled={pending}
                        onChange={(event: ChangeEvent<HTMLSelectElement>) =>
                          onRoleChange(user.id, event.target.value as UserRole)
                        }
                      >
                        {USER_ROLES.map((role) => (
                          <option key={role} value={role}>
                            {getRoleLabel(role)}
                          </option>
                        ))}
                      </Select>
                    </div>
                    <Button
                      variant="primary"
                      size="sm"
                      onClick={() => onSaveRole(user)}
                      disabled={pending || !isDirty}
                      aria-label={`Simpan peran ${user.email}`}
                    >
                      {isSavingThisRow ? 'Menyimpan...' : 'Simpan'}
                    </Button>
                  </div>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

const skeletonWidths = ['w-40', 'w-16', 'w-28', 'w-36'];

export function UsersTableSkeleton() {
  return (
    <div role="status" aria-live="polite" aria-busy="true">
      <span className="sr-only">Memuat daftar pengguna...</span>
      <div className="overflow-x-auto" aria-hidden="true">
        <table className="w-full min-w-[44rem] border-collapse text-left">
          <caption className="sr-only">Memuat daftar pengguna</caption>
          <UsersTableHead />
          <tbody>
            {Array.from({ length: 4 }, (_, rowIndex) => (
              <tr key={rowIndex} className="border-b border-border last:border-0">
                {skeletonWidths.map((width, cellIndex) => (
                  <td key={cellIndex} className={cn(cellClass, 'py-4')}>
                    <span
                      className={cn('block h-4 animate-pulse rounded bg-surface-muted', width)}
                    />
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
