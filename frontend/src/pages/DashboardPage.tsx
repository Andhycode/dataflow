import { Link } from 'react-router-dom';
import { CategoryDistributionCard } from '../components/dashboard/CategoryDistributionCard';
import { DashboardSkeleton } from '../components/dashboard/DashboardSkeleton';
import { DashboardSummaryCards } from '../components/dashboard/DashboardSummaryCards';
import { StatusDistributionCard } from '../components/dashboard/StatusDistributionCard';
import { RecordsTable } from '../components/records/RecordsTable';
import { Badge } from '../components/ui/Badge';
import { Card } from '../components/ui/Card';
import { CardHeader } from '../components/ui/CardHeader';
import { EmptyState } from '../components/ui/EmptyState';
import { ErrorState } from '../components/ui/ErrorState';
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
        <Card>
          <ErrorState
            headingLevel={2}
            title="Gagal memuat dashboard"
            description="Periksa koneksi atau coba lagi beberapa saat."
            errorMessage={getApiErrorMessage(error)}
            retryLabel="Coba lagi"
            isRetrying={isFetching}
            onRetry={() => void refetch()}
          />
        </Card>
      ) : data ? (
        <>
          <DashboardSummaryCards summary={data.summary} />

          <div className="grid gap-5 lg:grid-cols-[minmax(0,0.9fr)_minmax(0,1.5fr)]">
            <StatusDistributionCard statuses={data.statuses} total={data.summary.total} />
            <CategoryDistributionCard categories={data.categories} total={data.summary.total} />
          </div>

          <Card as="section" aria-labelledby="recent-records-title" className="overflow-hidden">
            <CardHeader
              className="border-b border-border px-4 py-4 sm:px-5"
              titleId="recent-records-title"
              title="Record terbaru"
              description="5 record dengan tanggal dibuat terbaru, selalu dibaca langsung dari database."
              actions={
                <Link
                  to="/records"
                  className={buttonClassName({ variant: 'outline', size: 'sm' })}
                >
                  Lihat semua records
                </Link>
              }
            />

            {data.recent_records.length === 0 ? (
              <EmptyState
                title="Belum ada record"
                description="Record yang tersimpan di database akan tampil di sini."
              />
            ) : (
              <RecordsTable records={data.recent_records} />
            )}
          </Card>
        </>
      ) : null}
    </div>
  );
}
