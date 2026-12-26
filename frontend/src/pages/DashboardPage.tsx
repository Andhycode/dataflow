import { Link } from 'react-router-dom';
import { CategoryDistributionCard } from '../components/dashboard/CategoryDistributionCard';
import { DashboardSkeleton } from '../components/dashboard/DashboardSkeleton';
import { DashboardSummaryCards } from '../components/dashboard/DashboardSummaryCards';
import { StatusDistributionCard } from '../components/dashboard/StatusDistributionCard';
import { RecordsTable } from '../components/records/RecordsTable';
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
        title="Dashboard"
        description="Ringkasan dataset dan 5 record terbaru."
        actions={
          <Link
            to="/records"
            className={buttonClassName({ variant: 'outline', size: 'sm' })}
          >
            Lihat records
          </Link>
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

          <div className="grid min-w-0 gap-5 lg:grid-cols-2 xl:grid-cols-[minmax(0,0.9fr)_minmax(0,1.5fr)]">
            <StatusDistributionCard statuses={data.statuses} total={data.summary.total} />
            <CategoryDistributionCard categories={data.categories} total={data.summary.total} />
          </div>

          <Card
            as="section"
            aria-labelledby="recent-records-title"
            className="min-w-0 overflow-hidden"
          >
            <CardHeader
              className="border-b border-border px-4 py-4 sm:px-5"
              titleId="recent-records-title"
              title="Record terbaru"
              description="5 record dengan tanggal dibuat terbaru."
              actions={
                <Link
                  to="/records"
                  className={buttonClassName({ variant: 'outline', size: 'sm' })}
                >
                  Semua records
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
