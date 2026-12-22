import type { ReactNode } from 'react';
import { Navigate, Outlet } from 'react-router-dom';
import { useAuth } from '../../context/authContext';
import type { UserRole } from '../../types/api';

function SessionLoading() {
  return (
    <div
      className="grid min-h-screen place-items-center bg-background px-4 text-foreground"
      role="status"
      aria-live="polite"
    >
      <div className="flex items-center gap-3 rounded-full border border-border bg-surface px-4 py-2.5 text-label text-muted shadow-card">
        <span
          className="size-4 animate-spin rounded-full border-2 border-border border-t-primary"
          aria-hidden="true"
        />
        Memeriksa sesi...
      </div>
    </div>
  );
}

export function HomeRedirect() {
  const { status } = useAuth();
  if (status === 'checking') {
    return <SessionLoading />;
  }
  return <Navigate to={status === 'authenticated' ? '/app' : '/login'} replace />;
}

export function PublicOnlyRoute() {
  const { status } = useAuth();
  if (status === 'checking') {
    return <SessionLoading />;
  }
  if (status === 'authenticated') {
    return <Navigate to="/app" replace />;
  }
  return <Outlet />;
}

export function ProtectedRoute() {
  const { status } = useAuth();
  if (status === 'checking') {
    return <SessionLoading />;
  }
  if (status === 'unauthenticated') {
    return <Navigate to="/login" replace />;
  }
  return <Outlet />;
}

export function RoleRoute({
  allowedRoles,
  children,
}: {
  allowedRoles: readonly UserRole[];
  children: ReactNode;
}) {
  const { status, user } = useAuth();
  if (status === 'checking') {
    return <SessionLoading />;
  }
  if (status === 'unauthenticated' || !user) {
    return <Navigate to="/login" replace />;
  }
  if (!allowedRoles.includes(user.role)) {
    return <Navigate to="/app" replace />;
  }
  return <>{children}</>;
}
