import { NavLink } from 'react-router-dom';
import { cn } from '../../utils/cn';

interface AppNavigationProps {
  onNavigate?: () => void;
}

export function AppNavigation({ onNavigate }: AppNavigationProps) {
  return (
    <nav aria-label="Navigasi utama" className="flex flex-col gap-2">
      <p className="px-3 text-meta font-semibold uppercase tracking-[0.14em] text-muted">
        Workspace
      </p>
      <ul className="space-y-1">
        <li>
          <NavLink
            to="/app"
            end
            onClick={onNavigate}
            className={({ isActive }) =>
              cn(
                'focus-ring flex items-center rounded-md px-3 py-2 text-label font-medium transition-colors',
                isActive
                  ? 'bg-primary/10 text-primary'
                  : 'text-muted hover:bg-surface-muted hover:text-foreground',
              )
            }
          >
            Ringkasan
          </NavLink>
        </li>
      </ul>
    </nav>
  );
}
