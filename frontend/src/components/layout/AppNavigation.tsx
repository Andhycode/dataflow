import { NavLink } from 'react-router-dom';
import { useAuth } from '../../context/authContext';
import { cn } from '../../utils/cn';

interface AppNavigationProps {
  onNavigate?: () => void;
}

function navigationLinkClassName({ isActive }: { isActive: boolean }) {
  return cn(
    'focus-ring group relative flex items-center gap-3 rounded-lg px-3 py-2.5 text-label font-medium transition-colors',
    isActive
      ? "bg-surface-muted text-primary before:absolute before:left-0 before:top-1/2 before:h-5 before:w-0.5 before:-translate-y-1/2 before:rounded-full before:bg-primary before:content-['']"
      : 'text-muted hover:bg-surface-muted hover:text-foreground',
  );
}

function DashboardIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      className="size-4 shrink-0"
      aria-hidden="true"
    >
      <rect x="3" y="3" width="7" height="9" rx="1.5" />
      <rect x="14" y="3" width="7" height="5" rx="1.5" />
      <rect x="14" y="12" width="7" height="9" rx="1.5" />
      <rect x="3" y="16" width="7" height="5" rx="1.5" />
    </svg>
  );
}

function RecordsIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      className="size-4 shrink-0"
      aria-hidden="true"
    >
      <path d="M4 6h16M4 12h16M4 18h16" />
      <path d="M4 6v0M4 12v0M4 18v0" />
    </svg>
  );
}

function UsersIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      className="size-4 shrink-0"
      aria-hidden="true"
    >
      <circle cx="9" cy="8" r="3.5" />
      <path d="M2.5 20a6.5 6.5 0 0 1 13 0" />
      <path d="M16 5.2a3.5 3.5 0 0 1 0 5.6M18 20a6.5 6.5 0 0 0-2.2-4.9" />
    </svg>
  );
}

export function AppNavigation({ onNavigate }: AppNavigationProps) {
  const { user } = useAuth();
  const isAdmin = user?.role === 'admin';

  return (
    <nav aria-label="Navigasi utama" className="flex flex-col gap-5">
      <div className="flex flex-col gap-2">
        <p className="px-3 text-meta font-semibold uppercase tracking-[0.14em] text-muted">
          Overview
        </p>
        <ul className="space-y-1">
          <li>
            <NavLink to="/app" end onClick={onNavigate} className={navigationLinkClassName}>
              <DashboardIcon />
              Dashboard
            </NavLink>
          </li>
          <li>
            <NavLink to="/records" end onClick={onNavigate} className={navigationLinkClassName}>
              <RecordsIcon />
              Records
            </NavLink>
          </li>
        </ul>
      </div>

      {isAdmin ? (
        <div className="flex flex-col gap-2">
          <p className="px-3 text-meta font-semibold uppercase tracking-[0.14em] text-muted">
            Administrasi
          </p>
          <ul className="space-y-1">
            <li>
              <NavLink to="/users" end onClick={onNavigate} className={navigationLinkClassName}>
                <UsersIcon />
                Manajemen Pengguna
              </NavLink>
            </li>
          </ul>
        </div>
      ) : null}
    </nav>
  );
}
