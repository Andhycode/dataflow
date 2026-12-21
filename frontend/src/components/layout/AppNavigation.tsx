import { NavLink } from 'react-router-dom';
import { cn } from '../../utils/cn';
import { Badge } from '../ui/Badge';

interface AppNavigationProps {
  onNavigate?: () => void;
}

const upcomingItems = ['Login & Register', 'Tabel Records'];

export function AppNavigation({ onNavigate }: AppNavigationProps) {
  return (
    <nav aria-label="Navigasi utama" className="flex flex-col gap-6">
      <div>
        <p className="px-3 text-meta font-semibold uppercase tracking-[0.14em] text-muted">
          Workspace
        </p>
        <ul className="mt-2 space-y-1">
          <li>
            <NavLink
              to="/"
              end
              onClick={onNavigate}
              className={({ isActive }) =>
                cn(
                  'focus-ring flex items-center justify-between gap-2 rounded-md px-3 py-2 text-label font-medium transition-colors',
                  isActive
                    ? 'bg-primary/10 text-primary'
                    : 'text-muted hover:bg-surface-muted hover:text-foreground',
                )
              }
            >
              Design System
            </NavLink>
          </li>
        </ul>
      </div>

      <div>
        <p className="px-3 text-meta font-semibold uppercase tracking-[0.14em] text-muted">
          Akan datang
        </p>
        <ul className="mt-2 space-y-1">
          {upcomingItems.map((item) => (
            <li
              key={item}
              className="flex items-center justify-between gap-2 rounded-md px-3 py-2 text-label text-muted"
              title="Belum tersedia pada Stage 7"
            >
              <span>{item}</span>
              <Badge variant="neutral">Segera</Badge>
            </li>
          ))}
        </ul>
      </div>
    </nav>
  );
}
