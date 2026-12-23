import type { DashboardStatusCount, RecordStatus } from '../../types/api';
import { formatCount, formatSharePercent, getSharePercent } from '../../utils/dashboard';
import { getStatusMeta } from '../../utils/records';
import { Card } from '../ui/Card';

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
  let offset = 0;
  const segments = statuses.map((status) => {
    const percent = getSharePercent(status.count, total);
    const segment = { ...status, percent, offset };
    offset += percent;
    return segment;
  });

  const ariaLabel = statuses
    .map((status) => `${getStatusMeta(status.status).label}: ${formatCount(status.count)}`)
    .join(', ');

  return (
    <Card as="section" aria-labelledby="status-distribution-title" className="p-5 sm:p-6">
      <div>
        <h2
          id="status-distribution-title"
          className="text-card-title font-semibold text-foreground"
        >
          Distribusi status
        </h2>
        <p className="mt-1 text-label text-muted">Komposisi record berdasarkan status saat ini.</p>
      </div>

      <div className="mt-6 flex flex-col items-center gap-6">
        <div className="relative size-40 shrink-0 sm:size-44">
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
            {total > 0
              ? segments.map((status) => (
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
                ))
              : null}
          </svg>
          <div className="absolute inset-0 grid place-items-center text-center">
            <div className="max-w-[5.5rem]">
              <p className="text-section-title font-semibold tabular-nums tracking-tight text-foreground">
                {formatCount(total)}
              </p>
              <p className="mt-0.5 text-meta text-muted">Total record</p>
            </div>
          </div>
        </div>

        <ul className="w-full space-y-2">
          {statuses.map((status) => (
            <li
              key={status.status}
              className="flex items-center gap-3 rounded-lg border border-border/70 bg-surface-muted/40 px-3 py-2.5"
            >
              <span
                className={`size-2 shrink-0 rounded-full ${statusDotClassName[status.status]}`}
                aria-hidden="true"
              />
              <span className="min-w-0 flex-1 truncate text-label font-medium text-foreground">
                {getStatusMeta(status.status).label}
              </span>
              <span className="shrink-0 text-right">
                <span className="block text-label font-semibold tabular-nums text-foreground">
                  {formatCount(status.count)}
                </span>
                <span className="block text-meta text-muted">
                  {formatSharePercent(status.count, total)}
                </span>
              </span>
            </li>
          ))}
        </ul>
      </div>
    </Card>
  );
}
