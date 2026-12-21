import { HealthStatusCard } from '../components/HealthStatusCard';

const readyStack = [
  'React 19 + TypeScript',
  'Vite + Tailwind CSS',
  'React Router',
  'TanStack Query',
  'Axios',
];

export function FoundationPage() {
  return (
    <div className="space-y-8">
      <section className="rounded-3xl border border-cyan-400/20 bg-slate-900 p-8">
        <p className="text-xs font-semibold uppercase tracking-[0.2em] text-cyan-300">
          DataFlow Frontend
        </p>
        <h1 className="mt-3 max-w-2xl text-3xl font-bold tracking-tight text-white sm:text-4xl">
          Fondasi frontend siap digunakan.
        </h1>
        <p className="mt-4 max-w-2xl text-sm leading-6 text-slate-300 sm:text-base">
          Scaffold React, TypeScript, Vite, Tailwind CSS, routing, API client, dan state
          management sudah terpasang. Halaman sementara ini hanya memastikan aplikasi berjalan;
          autentikasi dan tabel records dibangun pada tahap berikutnya.
        </p>
      </section>

      <div className="grid gap-6 lg:grid-cols-[1.15fr_0.85fr]">
        <section className="rounded-2xl border border-slate-800 bg-slate-900/60 p-6">
          <h2 className="text-base font-semibold text-white">Stack Fondasi</h2>
          <ul className="mt-4 grid gap-2 sm:grid-cols-2">
            {readyStack.map((item) => (
              <li
                key={item}
                className="flex items-center gap-2 rounded-lg border border-slate-800/80 bg-slate-950/40 px-3 py-2 text-sm text-slate-300"
              >
                <span className="size-1.5 rounded-full bg-cyan-400" aria-hidden="true" />
                {item}
              </li>
            ))}
          </ul>
        </section>

        <HealthStatusCard />
      </div>

      <section className="rounded-2xl border border-dashed border-slate-800 px-6 py-5 text-sm text-slate-400">
        <strong className="font-medium text-slate-200">Belum termasuk Stage 6:</strong> halaman
        register/login, penyimpanan token, proteksi route, dan dashboard tabel records.
      </section>
    </div>
  );
}
