import type { DashboardStatusCount, RecordStatus } from '../../types/api';
import { formatCount, formatSharePercent, getSharePercent } from '../../utils/dashboard';
import { getStatusMeta } from '../../utils/records';
import { Card } from '../ui/Card';
import { CardHeader } from '../ui/CardHeader';
import { EmptyState } from '../ui/EmptyState';

const statusDotClassName: Record<RecordStatus, string> = {
  active: 'bg-success',
  inactive: 'bg-muted',
  pending: 'bg-warning',
};

const statusStrokeClassName: Record<RecordStatus, string> = {
  active: 'stroke-success',
  inactive: 'stroke-muted',
  pending: 'stroke-warning',
};

export function StatusDistributionCard({
  statuses,
  total,
}: {
  statuses: DashboardStatusCount[];
  total: number;
}) {
  const segments = statuses.map((status, index) => {
    const percent = getSharePercent(status.count, total);
    const offset = statuses
      .slice(0, index)
      .reduce((sum, previous) => sum + getSharePercent(previous.count, total), 0);
    return { ...status, percent, offset };
  });

  const ariaLabel = statuses
    .map((status) => `${getStatusMeta(status.status).label}: ${formatCount(status.count)}`)
    .join(', ');

  return (
    <Card
      as="section"
      aria-labelledby="status-distribution-title"
      className="min-w-0 p-5 sm:p-6"
    >
      <CardHeader
        titleId="status-distribution-title"
        title="Distribusi status"
        description="Komposisi record berdasarkan status saat ini."
      />

      {total === 0 ? (
        <EmptyState
          title="Belum ada data status"
          description="Distribusi status akan tampil setelah record tersedia."
          className="px-0 py-10"
        />
      ) : (
        <>
          <div className="mt-6 flex justify-center">
            <div className="relative size-36 shrink-0 sm:size-40">
              <svg
                viewBox="0 0 42 42"
                className="size-full -rotate-90"
                role="img"
                aria-label={`Distribusi status record. ${ariaLabel}`}
              >
                <circle
                  cx="21"
                  cy="21"
                  r="15.9155"
                  fill="none"
                  strokeWidth="4.5"
                  className="stroke-surface-muted"
                />
                {segments.map((status) => (
                  <circle
                    key={status.status}
                    cx="21"
                    cy="21"
                    r="15.9155"
                    fill="none"
                    strokeWidth="4.5"
                    pathLength={100}
                    strokeDasharray={`${status.percent} ${100 - status.percent}`}
                    strokeDashoffset={-status.offset}
                    className={statusStrokeClassName[status.status]}
                  />
                ))}
              </svg>
              <div className="absolute inset-0 grid place-items-center text-center">
                <div className="max-w-[5rem]">
                  <p className="text-section-title font-semibold tabular-nums tracking-tight text-foreground">
                    {formatCount(total)}
                  </p>
                  <p className="mt-0.5 text-meta text-muted">Total record</p>
                </div>
              </div>
            </div>
          </div>

          <ul className="mt-5 divide-y divide-border border-t border-border">
            {statuses.map((status) => (
              <li key={status.status} className="flex items-center gap-3 py-3">
                <span
                  className={`size-2 shrink-0 rounded-full ${statusDotClassName[status.status]}`}
                  aria-hidden="true"
                />
                <span className="min-w-0 flex-1 break-words text-label font-medium text-foreground">
                  {getStatusMeta(status.status).label}
                </span>
                <span className="shrink-0 text-right text-label font-semibold tabular-nums text-foreground">
                  {formatCount(status.count)}
                </span>
                <span className="w-14 shrink-0 text-right text-meta tabular-nums text-muted">
                  {formatSharePercent(status.count, total)}
                </span>
              </li>
            ))}
          </ul>
        </>
      )}
    </Card>
  );
}
