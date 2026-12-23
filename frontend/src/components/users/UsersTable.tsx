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
    <thead className="bg-surface-muted/60">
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

function RoleEditor({
  user,
  selectedRole,
  pending,
  isSavingThisRow,
  onRoleChange,
  onSaveRole,
  className,
}: {
  user: AuthUser;
  selectedRole: UserRole;
  pending: boolean;
  isSavingThisRow: boolean;
  onRoleChange: (userId: number, role: UserRole) => void;
  onSaveRole: (user: AuthUser) => void;
  className?: string;
}) {
  const isDirty = selectedRole !== user.role;
  return (
    <div className={cn('flex items-center gap-2', className)}>
      <div className="min-w-0 flex-1">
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
  );
}

function RegisteredAt({ value }: { value?: string }) {
  if (!value) {
    return <span className="text-label text-muted">—</span>;
  }
  return (
    <time dateTime={value} title={value} className="text-label text-muted">
      {formatDateTime(value)}
    </time>
  );
}

function UserMobileCard({
  user,
  isSelf,
  selectedRole,
  pending,
  isSavingThisRow,
  onRoleChange,
  onSaveRole,
}: {
  user: AuthUser;
  isSelf: boolean;
  selectedRole: UserRole;
  pending: boolean;
  isSavingThisRow: boolean;
  onRoleChange: (userId: number, role: UserRole) => void;
  onSaveRole: (user: AuthUser) => void;
}) {
  return (
    <li className="p-4">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="break-all text-label font-medium text-foreground">{user.email}</p>
          <p className="mt-1 text-meta text-muted">
            Terdaftar <RegisteredAt value={user.created_at} />
          </p>
        </div>
        <div className="flex shrink-0 flex-col items-end gap-1.5">
          <Badge variant={getRoleBadgeVariant(user.role)}>{getRoleLabel(user.role)}</Badge>
          {isSelf ? <Badge variant="neutral">Anda</Badge> : null}
        </div>
      </div>
      <RoleEditor
        user={user}
        selectedRole={selectedRole}
        pending={pending}
        isSavingThisRow={isSavingThisRow}
        onRoleChange={onRoleChange}
        onSaveRole={onSaveRole}
        className="mt-4"
      />
    </li>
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
    <>
      <div
        role="region"
        aria-label="Tabel pengguna"
        tabIndex={0}
        className="focus-ring hidden overflow-x-auto md:block"
      >
        <table className="w-full min-w-[46rem] border-collapse text-left">
          <caption className="sr-only">Daftar pengguna DataFlow</caption>
          <UsersTableHead />
          <tbody>
            {users.map((user) => {
              const selectedRole = selectedRoles[user.id] ?? user.role;
              const isSavingThisRow = pending && pendingUserId === user.id;

              return (
                <tr
                  key={user.id}
                  className="border-b border-border/80 transition-colors last:border-0 hover:bg-surface-muted/35"
                >
                  <td className={cellClass}>
                    <div className="flex min-w-0 flex-wrap items-center gap-2">
                      <span className="break-all text-label font-medium text-foreground">
                        {user.email}
                      </span>
                      {user.id === currentUserId ? <Badge variant="neutral">Anda</Badge> : null}
                    </div>
                  </td>
                  <td className={cn(cellClass, 'whitespace-nowrap')}>
                    <Badge variant={getRoleBadgeVariant(user.role)}>
                      {getRoleLabel(user.role)}
                    </Badge>
                  </td>
                  <td className={cn(cellClass, 'whitespace-nowrap')}>
                    <RegisteredAt value={user.created_at} />
                  </td>
                  <td className={cellClass}>
                    <RoleEditor
                      user={user}
                      selectedRole={selectedRole}
                      pending={pending}
                      isSavingThisRow={isSavingThisRow}
                      onRoleChange={onRoleChange}
                      onSaveRole={onSaveRole}
                      className="min-w-56"
                    />
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      <ul aria-label="Daftar pengguna" className="divide-y divide-border/80 md:hidden">
        {users.map((user) => {
          const selectedRole = selectedRoles[user.id] ?? user.role;
          const isSavingThisRow = pending && pendingUserId === user.id;
          return (
            <UserMobileCard
              key={user.id}
              user={user}
              isSelf={user.id === currentUserId}
              selectedRole={selectedRole}
              pending={pending}
              isSavingThisRow={isSavingThisRow}
              onRoleChange={onRoleChange}
              onSaveRole={onSaveRole}
            />
          );
        })}
      </ul>
    </>
  );
}

const skeletonWidths = ['w-40', 'w-16', 'w-28', 'w-36'];

export function UsersTableSkeleton() {
  return (
    <div role="status" aria-live="polite" aria-busy="true">
      <span className="sr-only">Memuat daftar pengguna...</span>
      <div className="space-y-3 p-4 md:hidden" aria-hidden="true">
        {Array.from({ length: 3 }, (_, rowIndex) => (
          <div key={rowIndex} className="rounded-lg border border-border p-4">
            <div className="flex items-start justify-between gap-3">
              <div className="flex-1 space-y-2">
                <span className="block h-4 w-40 animate-pulse rounded bg-surface-muted" />
                <span className="block h-3 w-32 animate-pulse rounded bg-surface-muted" />
              </div>
              <span className="block h-5 w-16 animate-pulse rounded-full bg-surface-muted" />
            </div>
            <div className="mt-4 flex items-center gap-2">
              <span className="block h-10 flex-1 animate-pulse rounded-lg bg-surface-muted" />
              <span className="block h-8 w-20 animate-pulse rounded-lg bg-surface-muted" />
            </div>
          </div>
        ))}
      </div>
      <div className="hidden overflow-x-auto md:block" aria-hidden="true">
        <table className="w-full min-w-[46rem] border-collapse text-left">
          <caption className="sr-only">Memuat daftar pengguna</caption>
          <UsersTableHead />
          <tbody>
            {Array.from({ length: 4 }, (_, rowIndex) => (
              <tr key={rowIndex} className="border-b border-border/80 last:border-0">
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
