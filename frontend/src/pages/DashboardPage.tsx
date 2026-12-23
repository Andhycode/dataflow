import { Link } from 'react-router-dom';
import { CategoryDistributionCard } from '../components/dashboard/CategoryDistributionCard';
import { DashboardSkeleton } from '../components/dashboard/DashboardSkeleton';
import { DashboardSummaryCards } from '../components/dashboard/DashboardSummaryCards';
import { StatusDistributionCard } from '../components/dashboard/StatusDistributionCard';
import { RecordsTable } from '../components/records/RecordsTable';
import { Badge } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import { Card } from '../components/ui/Card';
import { FormAlert } from '../components/ui/FormAlert';
import { PageHeader } from '../components/ui/PageHeader';
import { buttonClassName } from '../components/ui/buttonStyles';
import { useDashboardQuery } from '../hooks/useDashboard';
import { getApiErrorMessage } from '../utils/apiError';

export function DashboardPage() {
  const { data, error, isPending, isError, isFetching, refetch } = useDashboardQuery();

  return (
    <div className="space-y-6 sm:space-y-8">
      <PageHeader
        eyebrow="Overview"
        title="Dashboard"
        description="Ringkasan kondisi dataset dari statistik agregat yang di-cache hingga 5 menit, mulai dari total record dan distribusi status/kategori, serta 5 record terbaru yang selalu dibaca langsung dari database."
        actions={
          <>
            <Badge variant="primary">
              Statistik di-cache 5 menit
            </Badge>
            <Link
              to="/records"
              className={buttonClassName({ variant: 'outline', size: 'sm' })}
            >
              Kelola records
            </Link>
          </>
        }
      />

      {isPending ? (
        <DashboardSkeleton />
      ) : isError ? (
        <Card className="flex flex-col items-center gap-4 px-4 py-12 text-center sm:px-6">
          <div
            aria-hidden="true"
            className="rounded-full border border-danger/25 bg-danger/10 p-3 text-danger"
          >
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.8"
              strokeLinecap="round"
              strokeLinejoin="round"
              className="size-5"
            >
              <path d="M12 9v4m0 4h.01M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0Z" />
            </svg>
          </div>
          <div className="w-full max-w-md">
            <h2 className="text-card-title font-semibold text-foreground">
              Gagal memuat dashboard
            </h2>
            <p className="mt-1 text-label leading-6 text-muted">
              Periksa koneksi atau coba lagi beberapa saat.
            </p>
            <div className="mt-4 text-left">
              <FormAlert tone="danger">{getApiErrorMessage(error)}</FormAlert>
            </div>
          </div>
          <Button variant="outline" onClick={() => void refetch()} disabled={isFetching}>
            {isFetching ? 'Mencoba lagi...' : 'Coba lagi'}
          </Button>
        </Card>
      ) : data ? (
        <>
          <DashboardSummaryCards summary={data.summary} />

          <div className="grid gap-5 lg:grid-cols-[minmax(0,0.9fr)_minmax(0,1.5fr)]">
            <StatusDistributionCard statuses={data.statuses} total={data.summary.total} />
            <CategoryDistributionCard categories={data.categories} total={data.summary.total} />
          </div>

          <Card as="section" aria-labelledby="recent-records-title" className="overflow-hidden">
            <div className="flex flex-col gap-3 border-b border-border px-4 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-5">
              <div className="min-w-0">
                <h2
                  id="recent-records-title"
                  className="text-card-title font-semibold text-foreground"
                >
                  Record terbaru
                </h2>
                <p className="mt-1 text-label text-muted">
                  5 record dengan tanggal dibuat terbaru, selalu dibaca langsung dari database.
                </p>
              </div>
              <Link
                to="/records"
                className={buttonClassName({ variant: 'outline', size: 'sm' })}
              >
                Lihat semua records
              </Link>
            </div>

            {data.recent_records.length === 0 ? (
              <div className="flex flex-col items-center gap-3 px-4 py-12 text-center sm:px-6">
                <div
                  aria-hidden="true"
                  className="rounded-full border border-border bg-surface-muted p-3 text-muted"
                >
                  <svg
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="1.8"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    className="size-5"
                  >
                    <path d="M4 6h16M4 12h16M4 18h10" />
                  </svg>
                </div>
                <h3 className="text-card-title font-semibold text-foreground">
                  Belum ada record
                </h3>
                <p className="max-w-md text-label leading-6 text-muted">
                  Record yang tersimpan di database akan tampil di sini.
                </p>
              </div>
            ) : (
              <RecordsTable records={data.recent_records} />
            )}
          </Card>
        </>
      ) : null}
    </div>
  );
}
