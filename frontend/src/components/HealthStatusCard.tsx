import { useHealthCheck } from '../hooks/useHealthCheck';
import { ApiClientError } from '../utils/apiError';
import { Badge, type BadgeVariant } from './ui/Badge';
import { Button } from './ui/Button';
import { Card } from './ui/Card';

export function HealthStatusCard() {
  const { data, error, isPending, isFetching, refetch } = useHealthCheck();

  const isHealthy = data?.status === 'ok' && data.checks.database === 'ok';
  const isDegraded = data !== undefined && !isHealthy;
  const errorMessage = error instanceof ApiClientError ? error.message : error?.message;

  let statusLabel = 'Menghubungi backend...';
  let statusVariant: BadgeVariant = 'neutral';

  if (!isPending) {
    if (errorMessage) {
      statusLabel = 'Backend tidak terhubung';
      statusVariant = 'danger';
    } else if (isHealthy) {
      statusLabel = 'Backend dan database terhubung';
      statusVariant = 'success';
    } else if (isDegraded) {
      statusLabel = 'Degraded: backend aktif, database unavailable';
      statusVariant = 'warning';
    } else {
      statusLabel = 'Status backend tidak dikenal';
      statusVariant = 'warning';
    }
  }

  return (
    <Card as="section" aria-labelledby="health-card-title" className="p-5 sm:p-6">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div className="min-w-0">
          <h3 id="health-card-title" className="text-card-title font-semibold text-foreground">
            Koneksi Backend
          </h3>
          <p className="mt-2 text-label leading-6 text-muted">
            Pemeriksaan ringan ke{' '}
            <code className="rounded bg-surface-muted px-1.5 py-0.5 text-meta text-foreground">
              /healthz
            </code>{' '}
            backend DataFlow.
          </p>
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() => void refetch()}
          disabled={isFetching}
          className="self-start"
        >
          {isFetching ? 'Memeriksa...' : 'Periksa ulang'}
        </Button>
      </div>

      <div className="mt-4">
        <Badge variant={statusVariant} dot>
          {statusLabel}
        </Badge>
      </div>

      {errorMessage ? (
        <p className="mt-3 text-label leading-6 text-muted">
          {errorMessage} Pastikan layanan backend dapat dihubungi.
        </p>
      ) : isDegraded ? (
        <p className="mt-3 text-label leading-6 text-muted">
          Backend merespons, tetapi layanan database sedang tidak tersedia (unavailable).
          Periksa layanan PostgreSQL.
        </p>
      ) : null}

      {data && !errorMessage ? (
        <p className="mt-3 text-meta text-muted">
          Status API: {data.status} · Database: {data.checks.database}
        </p>
      ) : null}
    </Card>
  );
}
