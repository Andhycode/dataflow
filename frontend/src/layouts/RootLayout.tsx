import { useEffect, useRef, useState } from 'react';
import { Outlet } from 'react-router-dom';
import { Brand } from '../components/layout/Brand';
import { AppNavigation } from '../components/layout/AppNavigation';
import { ThemeToggle } from '../components/ThemeToggle';
import { Badge } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import { useAuth } from '../context/authContext';
import type { UserRole } from '../types/api';
import { getRoleBadgeVariant, getRoleLabel } from '../utils/roles';

function AccountPanel({
  email,
  role,
  onLogout,
}: {
  email?: string;
  role?: UserRole;
  onLogout: () => void;
}) {
  return (
    <div className="rounded-lg border border-border bg-surface-muted p-3">
      <p className="text-meta font-semibold uppercase tracking-[0.14em] text-muted">Akun</p>
      <p className="mt-1 truncate text-label font-medium text-foreground" title={email}>
        {email ?? '—'}
      </p>
      {role ? (
        <Badge variant={getRoleBadgeVariant(role)} className="mt-2">
          {getRoleLabel(role)}
        </Badge>
      ) : null}
      <Button variant="danger" size="sm" className="mt-3 w-full" onClick={onLogout}>
        Keluar
      </Button>
    </div>
  );
}

export function RootLayout() {
  const { user, logout } = useAuth();
  const [menuOpen, setMenuOpen] = useState(false);
  const menuButtonRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    const desktopQuery = window.matchMedia('(min-width: 1024px)');

    function handleDesktopChange(event: MediaQueryListEvent) {
      if (event.matches) {
        setMenuOpen(false);
      }
    }

    desktopQuery.addEventListener('change', handleDesktopChange);
    return () => desktopQuery.removeEventListener('change', handleDesktopChange);
  }, []);

  useEffect(() => {
    if (!menuOpen) {
      return;
    }

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        setMenuOpen(false);
        menuButtonRef.current?.focus();
      }
    }

    document.addEventListener('keydown', handleKeyDown);
    return () => document.removeEventListener('keydown', handleKeyDown);
  }, [menuOpen]);

  function handleLogout() {
    setMenuOpen(false);
    logout();
  }

  return (
    <div className="min-h-screen bg-background text-foreground">
      <a
        href="#main-content"
        className="skip-link focus-ring rounded-md bg-surface text-label font-medium text-foreground shadow-card"
      >
        Lewati ke konten utama
      </a>

      <div className="lg:grid lg:min-h-screen lg:grid-cols-[16rem_minmax(0,1fr)]">
        <aside className="sticky top-0 hidden h-screen flex-col border-r border-border bg-surface px-4 py-5 lg:flex">
          <Brand subtitle="Workspace" />
          <div className="mt-8 flex-1">
            <AppNavigation />
          </div>
          <AccountPanel email={user?.email} role={user?.role} onLogout={handleLogout} />
        </aside>

        <div className="flex min-h-screen min-w-0 flex-col">
          <header className="sticky top-0 z-30 border-b border-border bg-surface/95 backdrop-blur">
            <div className="flex h-16 items-center justify-between gap-3 px-4 sm:px-6 lg:px-8">
              <div className="min-w-0 lg:hidden">
                <Brand onNavigate={() => setMenuOpen(false)} />
              </div>
              <p className="hidden text-label font-medium text-muted lg:block">Workspace</p>

              <div className="flex shrink-0 items-center gap-2">
                <ThemeToggle />
                <button
                  ref={menuButtonRef}
                  type="button"
                  onClick={() => setMenuOpen((open) => !open)}
                  aria-expanded={menuOpen}
                  aria-controls="mobile-navigation"
                  aria-label={menuOpen ? 'Tutup menu navigasi' : 'Buka menu navigasi'}
                  className="focus-ring inline-flex size-10 items-center justify-center rounded-md border border-control-border bg-surface text-foreground transition-colors hover:bg-surface-muted lg:hidden"
                >
                  {menuOpen ? (
                    <svg
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="1.8"
                      strokeLinecap="round"
                      className="size-5"
                      aria-hidden="true"
                    >
                      <path d="M6 6l12 12M18 6L6 18" />
                    </svg>
                  ) : (
                    <svg
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="1.8"
                      strokeLinecap="round"
                      className="size-5"
                      aria-hidden="true"
                    >
                      <path d="M4 7h16M4 12h16M4 17h16" />
                    </svg>
                  )}
                </button>
              </div>
            </div>

            <div
              id="mobile-navigation"
              hidden={!menuOpen}
              className="border-t border-border bg-surface px-4 py-4 sm:px-6 lg:hidden"
            >
              <div className="flex flex-col gap-6">
                <AppNavigation onNavigate={() => setMenuOpen(false)} />
                <AccountPanel email={user?.email} role={user?.role} onLogout={handleLogout} />
              </div>
            </div>
          </header>

          <main
            id="main-content"
            tabIndex={-1}
            className="flex-1 scroll-mt-20 px-4 py-6 focus:outline-none sm:px-6 sm:py-8 lg:px-8 lg:py-10"
          >
            <div className="mx-auto w-full max-w-content">
              <Outlet />
            </div>
          </main>

          <footer className="border-t border-border px-4 py-4 sm:px-6 lg:px-8">
            <div className="mx-auto flex w-full max-w-content flex-col gap-1 text-meta text-muted sm:flex-row sm:items-center sm:justify-between">
              <span>DataFlow — workspace data.</span>
              <span>Area terproteksi.</span>
            </div>
          </footer>
        </div>
      </div>
    </div>
  );
}
