import { Outlet } from 'react-router-dom';
import { Brand } from '../components/layout/Brand';
import { ThemeToggle } from '../components/ThemeToggle';

export function AuthLayout() {
  return (
    <div className="flex min-h-screen flex-col bg-background text-foreground">
      <a
        href="#main-content"
        className="skip-link focus-ring rounded-md bg-surface text-label font-medium text-foreground shadow-card"
      >
        Lewati ke konten utama
      </a>

      <header className="border-b border-border bg-surface">
        <div className="mx-auto flex h-16 w-full max-w-6xl items-center justify-between gap-3 px-4 sm:px-6 lg:px-8">
          <Brand />
          <ThemeToggle />
        </div>
      </header>

      <main
        id="main-content"
        tabIndex={-1}
        className="flex flex-1 scroll-mt-20 items-start justify-center px-4 py-10 focus:outline-none sm:items-center sm:px-6 sm:py-14 lg:px-8"
      >
        <div className="w-full max-w-md">
          <Outlet />
        </div>
      </main>

      <footer className="px-4 py-5 text-center text-meta text-muted sm:px-6">
        DataFlow — pengelolaan dataset untuk kebutuhan data berskala besar.
      </footer>
    </div>
  );
}
