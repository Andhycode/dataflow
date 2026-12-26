import type { ReactNode } from 'react';
import type { DashboardSummary } from '../../types/api';
import { cn } from '../../utils/cn';
import { formatCount, formatSharePercent } from '../../utils/dashboard';
import { Card } from '../ui/Card';

interface SummaryCardProps {
  label: string;
  value: number;
  description: string;
  icon: ReactNode;
  iconClassName: string;
}

function SummaryCard({ label, value, description, icon, iconClassName }: SummaryCardProps) {
  return (
    <Card className="min-w-0 p-4 sm:p-5">
      <div className="flex items-start justify-between gap-3">
        <p className="text-meta font-medium uppercase tracking-[0.12em] text-muted">{label}</p>
        <span
          className={cn(
            'grid size-8 shrink-0 place-items-center rounded-md border',
            iconClassName,
          )}
          aria-hidden="true"
        >
          {icon}
        </span>
      </div>
      <p className="mt-3 text-page-title font-semibold tabular-nums tracking-tight text-foreground lg:text-page-title-lg">
        {formatCount(value)}
      </p>
      <p className="mt-1 text-meta leading-5 text-muted">{description}</p>
    </Card>
  );
}

function TotalIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      className="size-4"
    >
      <path d="M4 7c0-1.7 3.6-3 8-3s8 1.3 8 3-3.6 3-8 3-8-1.3-8-3Z" />
      <path d="M4 7v5c0 1.7 3.6 3 8 3s8-1.3 8-3V7M4 12v5c0 1.7 3.6 3 8 3s8-1.3 8-3v-5" />
    </svg>
  );
}

function ActiveIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      className="size-4"
    >
      <path d="M22 12h-4l-3 7-4-14-3 7H2" />
    </svg>
  );
}

function InactiveIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      className="size-4"
    >
      <circle cx="12" cy="12" r="9" />
      <path d="M8 12h8" />
    </svg>
  );
}

function PendingIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      className="size-4"
    >
      <circle cx="12" cy="12" r="9" />
      <path d="M12 7v5l3 2" />
    </svg>
  );
}

export function DashboardSummaryCards({ summary }: { summary: DashboardSummary }) {
  return (
    <div className="grid min-w-0 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <SummaryCard
        label="Total record"
        value={summary.total}
        description="Seluruh record pada dataset."
        icon={<TotalIcon />}
        iconClassName="border-border bg-surface-muted text-muted"
      />
      <SummaryCard
        label="Aktif"
        value={summary.active}
        description={`${formatSharePercent(summary.active, summary.total)} dari total record.`}
        icon={<ActiveIcon />}
        iconClassName="border-success/20 bg-success/10 text-success"
      />
      <SummaryCard
        label="Nonaktif"
        value={summary.inactive}
        description={`${formatSharePercent(summary.inactive, summary.total)} dari total record.`}
        icon={<InactiveIcon />}
        iconClassName="border-border bg-surface-muted text-muted"
      />
      <SummaryCard
        label="Menunggu"
        value={summary.pending}
        description={`${formatSharePercent(summary.pending, summary.total)} dari total record.`}
        icon={<PendingIcon />}
        iconClassName="border-warning/20 bg-warning/10 text-warning"
      />
    </div>
  );
}
