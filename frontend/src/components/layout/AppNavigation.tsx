import { NavLink } from 'react-router-dom';
import { useAuth } from '../../context/authContext';
import { cn } from '../../utils/cn';

interface AppNavigationProps {
  onNavigate?: () => void;
}

function navigationLinkClassName({ isActive }: { isActive: boolean }) {
  return cn(
    'focus-ring flex items-center rounded-md px-3 py-2 text-label font-medium transition-colors',
    isActive
      ? 'bg-primary/10 text-primary'
      : 'text-muted hover:bg-surface-muted hover:text-foreground',
  );
}

export function AppNavigation({ onNavigate }: AppNavigationProps) {
  const { user } = useAuth();
  const isAdmin = user?.role === 'admin';

  return (
    <nav aria-label="Navigasi utama" className="flex flex-col gap-5">
      <div className="flex flex-col gap-2">
        <p className="px-3 text-meta font-semibold uppercase tracking-[0.14em] text-muted">
          Workspace
        </p>
        <ul className="space-y-1">
          <li>
            <NavLink to="/app" end onClick={onNavigate} className={navigationLinkClassName}>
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
                Manajemen Pengguna
              </NavLink>
            </li>
          </ul>
        </div>
      ) : null}
    </nav>
  );
}
