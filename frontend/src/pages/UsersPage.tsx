import { useState } from 'react';
import { UsersPagination } from '../components/users/UsersPagination';
import { UsersTable, UsersTableSkeleton } from '../components/users/UsersTable';
import { Badge } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import { Card } from '../components/ui/Card';
import { FormAlert } from '../components/ui/FormAlert';
import { PageHeader } from '../components/ui/PageHeader';
import { useAuth } from '../context/authContext';
import { useUpdateUserRoleMutation, useUsersQuery } from '../hooks/useUsers';
import type { AuthUser, UserRole } from '../types/api';
import { getApiErrorMessage } from '../utils/apiError';
import { getRoleLabel } from '../utils/roles';

const USERS_PAGE_SIZE = 20;

interface FeedbackState {
  tone: 'success' | 'danger';
  message: string;
}

export function UsersPage() {
  const { user: currentUser } = useAuth();
  const [cursors, setCursors] = useState<Array<string | undefined>>([undefined]);
  const [selectedRoles, setSelectedRoles] = useState<Record<number, UserRole>>({});
  const [feedback, setFeedback] = useState<FeedbackState | null>(null);

  const cursor = cursors[cursors.length - 1];
  const pageNumber = cursors.length;
  const { data, error, isPending, isError, isFetching, refetch } = useUsersQuery({
    limit: USERS_PAGE_SIZE,
    cursor,
  });
  const updateRole = useUpdateUserRoleMutation();

  function handleRoleChange(userId: number, role: UserRole) {
    setSelectedRoles((previous) => ({ ...previous, [userId]: role }));
    setFeedback(null);
  }

  async function handleSaveRole(target: AuthUser) {
    if (updateRole.isPending) {
      return;
    }
    const role = selectedRoles[target.id] ?? target.role;
    if (role === target.role) {
      return;
    }

    if (
      currentUser &&
      currentUser.id === target.id &&
      currentUser.role === 'admin' &&
      role !== 'admin'
    ) {
      const confirmed = window.confirm(
        `Anda akan mengubah peran akun Anda sendiri menjadi ${getRoleLabel(role)}. ` +
          'Akses Admin, termasuk halaman Manajemen Pengguna, akan dicabut segera setelah perubahan disimpan. ' +
          'Lanjutkan?',
      );
      if (!confirmed) {
        return;
      }
    }

    setFeedback(null);
    try {
      await updateRole.mutateAsync({ userId: target.id, role });
      setSelectedRoles((previous) => {
        const next = { ...previous };
        delete next[target.id];
        return next;
      });
      setFeedback({
        tone: 'success',
        message: `Peran ${target.email} diperbarui menjadi ${getRoleLabel(role)}.`,
      });
    } catch (saveError) {
      setFeedback({ tone: 'danger', message: getApiErrorMessage(saveError) });
    }
  }

  function handleNextPage() {
    const nextCursor = data?.page.next_cursor;
    if (isFetching || !data?.page.has_more || !nextCursor) {
      return;
    }
    setFeedback(null);
    setSelectedRoles({});
    setCursors((previous) => [...previous, nextCursor]);
  }

  function handlePreviousPage() {
    if (isFetching) {
      return;
    }
    setFeedback(null);
    setSelectedRoles({});
    setCursors((previous) => (previous.length > 1 ? previous.slice(0, -1) : previous));
  }

  const canGoNext = Boolean(data?.page.has_more && data.page.next_cursor);
  const canGoPrevious = pageNumber > 1;
  const pending = updateRole.isPending;
  const pendingUserId = pending ? updateRole.variables?.userId : undefined;

  let summaryText = 'Memuat daftar pengguna...';
  if (isError) {
    summaryText = 'Daftar pengguna gagal dimuat.';
  } else if (data) {
    summaryText = `Menampilkan ${data.data.length} pengguna di halaman ${pageNumber} (batas ${data.page.limit}/halaman) · ${
      data.page.has_more ? 'masih ada pengguna berikutnya' : 'akhir daftar'
    }${isFetching ? ' · memperbarui...' : ''}`;
  }

  return (
    <div className="space-y-6 sm:space-y-8">
      <PageHeader
        eyebrow="Administrasi"
        title="Manajemen Pengguna"
        description="Kelola peran akun antara Admin, Operator, dan Viewer. Perubahan peran berlaku langsung pada request berikutnya."
        actions={<Badge variant="primary">Khusus admin</Badge>}
      />

      <div className="flex items-start gap-3 rounded-xl border border-primary/20 bg-primary/5 p-4 sm:p-5">
        <span
          className="mt-0.5 grid size-8 shrink-0 place-items-center rounded-lg border border-primary/20 bg-primary/10 text-primary"
          aria-hidden="true"
        >
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.8"
            strokeLinecap="round"
            strokeLinejoin="round"
            className="size-4"
          >
            <path d="M12 3 5 6v6c0 4.2 2.9 7.5 7 9 4.1-1.5 7-4.8 7-9V6l-7-3Z" />
            <path d="m9 12 2 2 4-4" />
          </svg>
        </span>
        <div className="min-w-0">
          <p className="text-label font-semibold text-foreground">Batasan akses Admin</p>
          <p className="mt-1 text-label leading-6 text-muted">
            Hanya Admin yang dapat melihat daftar akun dan mengubah peran. Admin terakhir tidak
            dapat diturunkan, dan menurunkan peran akun sendiri memerlukan konfirmasi sebelum
            akses Admin dicabut.
          </p>
        </div>
      </div>

      <Card as="section" aria-labelledby="users-list-title" className="overflow-hidden">
        <div className="flex flex-col gap-3 border-b border-border px-4 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-5">
          <div className="min-w-0">
            <h2 id="users-list-title" className="text-card-title font-semibold text-foreground">
              Daftar pengguna
            </h2>
            <p className="mt-1 text-label text-muted" role="status" aria-live="polite">
              {summaryText}
            </p>
          </div>
          {data ? (
            <div className="flex shrink-0 flex-wrap items-center gap-2">
              <Badge variant="primary">Halaman {pageNumber}</Badge>
              <Badge variant="neutral">{data.data.length} pengguna</Badge>
            </div>
          ) : null}
        </div>

        {feedback ? (
          <div className="border-b border-border px-4 py-3 sm:px-5">
            <FormAlert tone={feedback.tone}>{feedback.message}</FormAlert>
          </div>
        ) : null}

        {isPending ? (
          <UsersTableSkeleton />
        ) : isError ? (
          <div className="flex flex-col items-center gap-4 px-4 py-10 text-center sm:px-6">
            <div
              aria-hidden="true"
              className="rounded-full border border-danger/25 bg-danger/10 p-3 text-danger"
            >
              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
                className="size-5"
              >
                <path d="M12 9v4m0 4h.01M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0Z" />
              </svg>
            </div>
            <div className="w-full max-w-md">
              <h3 className="text-card-title font-semibold text-foreground">
                Gagal memuat pengguna
              </h3>
              <p className="mt-1 text-label leading-6 text-muted">
                Periksa koneksi atau coba lagi beberapa saat.
              </p>
              <div className="mt-4 text-left">
                <FormAlert tone="danger">{getApiErrorMessage(error)}</FormAlert>
              </div>
            </div>
            <Button variant="outline" onClick={() => void refetch()} disabled={isFetching}>
              {isFetching ? 'Mencoba lagi...' : 'Coba lagi'}
            </Button>
          </div>
        ) : data && data.data.length === 0 ? (
          <div className="flex flex-col items-center gap-3 px-4 py-12 text-center sm:px-6">
            <div
              aria-hidden="true"
              className="rounded-full border border-border bg-surface-muted p-3 text-muted"
            >
              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
                className="size-5"
              >
                <circle cx="9" cy="8" r="3.5" />
                <path d="M2.5 20a6.5 6.5 0 0 1 13 0M16 5.2a3.5 3.5 0 0 1 0 5.6" />
              </svg>
            </div>
            <h3 className="text-card-title font-semibold text-foreground">
              Belum ada pengguna
            </h3>
            <p className="max-w-md text-label leading-6 text-muted">
              Akun yang terdaftar akan muncul di halaman ini.
            </p>
          </div>
        ) : data ? (
          <UsersTable
            users={data.data}
            currentUserId={currentUser?.id}
            selectedRoles={selectedRoles}
            pending={pending}
            pendingUserId={pendingUserId}
            onRoleChange={handleRoleChange}
            onSaveRole={(user) => void handleSaveRole(user)}
          />
        ) : null}

        <UsersPagination
          pageNumber={pageNumber}
          hasPrevious={canGoPrevious}
          hasNext={canGoNext}
          disabled={isFetching || pending}
          isLoadingPage={isFetching && !isPending}
          onPrevious={handlePreviousPage}
          onNext={handleNextPage}
        />
      </Card>
    </div>
  );
}
