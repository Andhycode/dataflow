import { useHealthCheck } from '../hooks/useHealthCheck';
import { ApiClientError } from '../utils/apiError';

export function HealthStatusCard() {
  const { data, error, isPending, isFetching, refetch } = useHealthCheck();

  const isHealthy = data?.status === 'ok' && data.checks.database === 'ok';
  const isDegraded = data !== undefined && !isHealthy;
  const errorMessage = error instanceof ApiClientError ? error.message : error?.message;

  let statusLabel = 'Menghubungi backend...';
  let statusDotClass = 'bg-slate-500';

  if (!isPending) {
    if (errorMessage) {
      statusLabel = 'Backend tidak terhubung';
      statusDotClass = 'bg-rose-400';
    } else if (isHealthy) {
      statusLabel = 'Backend dan database terhubung';
      statusDotClass = 'bg-emerald-400';
    } else if (isDegraded) {
      statusLabel = 'Degraded: backend aktif, database unavailable';
      statusDotClass = 'bg-amber-400';
    } else {
      statusLabel = 'Status backend tidak dikenal';
      statusDotClass = 'bg-amber-400';
    }
  }

  return (
    <section className="rounded-2xl border border-slate-800 bg-slate-900/60 p-6">
      <div className="flex items-start justify-between gap-4">
        <div>
          <h2 className="text-base font-semibold text-white">Koneksi Backend</h2>
          <p className="mt-1 text-sm text-slate-400">
            Pemeriksaan ringan ke{' '}
            <code className="rounded bg-slate-800 px-1.5 py-0.5 text-xs text-cyan-300">
              /healthz
            </code>{' '}
            melalui proxy Vite.
          </p>
        </div>
        <button
          type="button"
          onClick={() => void refetch()}
          disabled={isFetching}
          className="shrink-0 rounded-lg border border-slate-700 px-3 py-1.5 text-xs font-medium text-slate-200 transition hover:border-slate-500 hover:text-white disabled:cursor-not-allowed disabled:opacity-60"
        >
          {isFetching ? 'Memeriksa...' : 'Periksa ulang'}
        </button>
      </div>

      <div className="mt-4 flex items-center gap-2 text-sm">
        <span className={`size-2 rounded-full ${statusDotClass}`} aria-hidden="true" />
        <span className="font-medium text-slate-200">{statusLabel}</span>
      </div>

      {errorMessage ? (
        <p className="mt-2 text-sm leading-6 text-slate-400">
          {errorMessage} Pastikan backend Go berjalan di{' '}
          <code className="rounded bg-slate-800 px-1.5 py-0.5 text-xs text-slate-300">
            127.0.0.1:8080
          </code>
          .
        </p>
      ) : isDegraded ? (
        <p className="mt-2 text-sm leading-6 text-slate-400">
          Backend merespons, tetapi layanan database sedang tidak tersedia (unavailable).
          Periksa layanan PostgreSQL.
        </p>
      ) : null}

      {data && !errorMessage ? (
        <p className="mt-2 text-xs text-slate-500">
          Status API: {data.status} · Database: {data.checks.database}
        </p>
      ) : null}
    </section>
  );
}
