import { Link, Outlet } from 'react-router-dom';

export function RootLayout() {
  return (
    <div className="flex min-h-screen flex-col bg-slate-950 text-slate-100">
      <header className="border-b border-slate-800/80 bg-slate-950/90">
        <div className="mx-auto flex w-full max-w-5xl items-center justify-between gap-4 px-6 py-4">
          <Link to="/" className="group inline-flex items-center gap-3">
            <span className="grid size-9 place-items-center rounded-lg bg-cyan-400 text-sm font-bold text-slate-950 transition group-hover:bg-cyan-300">
              DF
            </span>
            <span>
              <span className="block text-sm font-semibold tracking-wide text-white">
                DataFlow
              </span>
              <span className="block text-xs text-slate-400">Frontend Foundation</span>
            </span>
          </Link>
          <span className="rounded-full border border-slate-700 px-3 py-1 text-xs text-slate-300">
            Stage 6
          </span>
        </div>
      </header>

      <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col px-6 py-10">
        <Outlet />
      </main>

      <footer className="border-t border-slate-800/80 px-6 py-5 text-center text-xs text-slate-500">
        DataFlow — fondasi frontend; halaman login dan records menyusul.
      </footer>
    </div>
  );
}
