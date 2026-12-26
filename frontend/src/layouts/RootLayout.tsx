import { useEffect, useRef, useState } from "react";
import { Outlet, useLocation } from "react-router-dom";
import { Brand } from "../components/layout/Brand";
import { AppNavigation } from "../components/layout/AppNavigation";
import { Badge } from "../components/ui/Badge";
import { Button } from "../components/ui/Button";
import { useAuth } from "../context/authContext";
import type { UserRole } from "../types/api";
import { getRoleLabel } from "../utils/roles";

const PAGE_TITLES: Record<string, string> = {
  "/app": "Dashboard",
  "/records": "Records",
  "/users": "Manajemen Pengguna",
  "/foundation": "Fondasi UI/UX",
};

function getInitials(email?: string): string {
  if (!email) {
    return "DF";
  }
  return email.slice(0, 2).toUpperCase();
}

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
    <div className="rounded-xl border border-border bg-surface-muted p-3">
      <div className="flex min-w-0 items-center gap-3">
        <span
          className="grid size-9 shrink-0 place-items-center rounded-lg border border-border-strong bg-surface-raised text-meta font-semibold text-foreground"
          aria-hidden="true"
        >
          {getInitials(email)}
        </span>
        <div className="min-w-0 flex-1">
          <p
            className="truncate text-label font-medium text-foreground"
            title={email}
          >
            {email ?? "—"}
          </p>
          {role ? (
            <Badge variant="neutral" className="mt-1.5">
              {getRoleLabel(role)}
            </Badge>
          ) : null}
        </div>
      </div>
      <Button
        variant="danger"
        size="sm"
        className="mt-3 w-full justify-start"
        onClick={onLogout}
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.8"
          strokeLinecap="round"
          strokeLinejoin="round"
          className="size-4"
          aria-hidden="true"
        >
          <path d="M10 17l5-5-5-5M15 12H3M15 3h4a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-4" />
        </svg>
        Keluar
      </Button>
    </div>
  );
}

export function RootLayout() {
  const { user, logout } = useAuth();
  const location = useLocation();
  const [menuOpen, setMenuOpen] = useState(false);
  const menuButtonRef = useRef<HTMLButtonElement>(null);
  const menuPanelRef = useRef<HTMLDivElement>(null);
  const pageTitle = PAGE_TITLES[location.pathname] ?? "Workspace";

  useEffect(() => {
    const desktopQuery = window.matchMedia("(min-width: 1024px)");

    function handleDesktopChange(event: MediaQueryListEvent) {
      if (event.matches) {
        setMenuOpen(false);
      }
    }

    desktopQuery.addEventListener("change", handleDesktopChange);
    return () =>
      desktopQuery.removeEventListener("change", handleDesktopChange);
  }, []);

  useEffect(() => {
    if (!menuOpen) {
      return;
    }

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        setMenuOpen(false);
        menuButtonRef.current?.focus();
      }
    }

    function handlePointerDown(event: PointerEvent) {
      const target = event.target;
      if (!(target instanceof Node)) {
        return;
      }
      if (
        menuPanelRef.current?.contains(target) ||
        menuButtonRef.current?.contains(target)
      ) {
        return;
      }
      setMenuOpen(false);
    }

    document.addEventListener("keydown", handleKeyDown);
    document.addEventListener("pointerdown", handlePointerDown);
    return () => {
      document.removeEventListener("keydown", handleKeyDown);
      document.removeEventListener("pointerdown", handlePointerDown);
    };
  }, [menuOpen]);

  function handleLogout() {
    setMenuOpen(false);
    logout();
  }

  return (
    <div className="min-h-screen bg-background text-foreground">
      <a
        href="#main-content"
        className="skip-link focus-ring rounded-lg bg-surface text-label font-medium text-foreground shadow-card"
      >
        Lewati ke konten utama
      </a>

      <div className="lg:grid lg:min-h-screen lg:grid-cols-[17rem_minmax(0,1fr)]">
        <aside className="sticky top-0 hidden h-screen flex-col border-r border-border bg-surface px-4 py-5 lg:flex">
          <Brand subtitle="Workspace" />
          <div className="mt-8 flex-1 overflow-y-auto">
            <AppNavigation />
          </div>
          <AccountPanel
            email={user?.email}
            role={user?.role}
            onLogout={handleLogout}
          />
        </aside>

        <div className="flex min-h-screen min-w-0 flex-col">
          <header className="sticky top-0 z-30 border-b border-border bg-background">
            <div className="flex h-16 items-center justify-between gap-3 px-4 sm:px-6 lg:px-8">
              <div className="min-w-0 lg:hidden">
                <Brand onNavigate={() => setMenuOpen(false)} />
              </div>
              <div className="hidden min-w-0 lg:block">
                <p className="text-meta font-semibold uppercase tracking-[0.14em] text-muted">
                  Workspace
                </p>
                <p className="truncate text-label font-semibold text-foreground">
                  {pageTitle}
                </p>
              </div>

              <div className="flex shrink-0 items-center gap-2">
                <Badge variant="success" dot className="hidden sm:inline-flex">
                  Sesi aktif
                </Badge>
                <button
                  ref={menuButtonRef}
                  type="button"
                  onClick={() => setMenuOpen((open) => !open)}
                  aria-expanded={menuOpen}
                  aria-controls="mobile-navigation"
                  aria-label={
                    menuOpen ? "Tutup menu navigasi" : "Buka menu navigasi"
                  }
                  className="focus-ring inline-flex size-10 items-center justify-center rounded-lg border border-control-border bg-surface text-foreground transition-colors hover:bg-surface-muted lg:hidden"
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
              ref={menuPanelRef}
              id="mobile-navigation"
              hidden={!menuOpen}
              className="max-h-[calc(100vh-4rem)] overflow-y-auto border-t border-border bg-surface px-4 py-4 sm:px-6 lg:hidden"
            >
              <div className="flex flex-col gap-5">
                <AppNavigation onNavigate={() => setMenuOpen(false)} />
                <AccountPanel
                  email={user?.email}
                  role={user?.role}
                  onLogout={handleLogout}
                />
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
              <span>DataFlow — pengelolaan dataset skala besar.</span>
              <span>Area terproteksi · Hak akses berbasis peran.</span>
            </div>
          </footer>
        </div>
      </div>
    </div>
  );
}
