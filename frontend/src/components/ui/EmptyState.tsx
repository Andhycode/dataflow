import type { ReactNode } from 'react';
import { cn } from '../../utils/cn';

export interface EmptyStateProps {
  title: string;
  description?: string;
  icon?: ReactNode;
  action?: ReactNode;
  className?: string;
}

function DefaultEmptyIcon() {
  return (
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
  );
}

export function EmptyState({
  title,
  description,
  icon,
  action,
  className,
}: EmptyStateProps) {
  return (
    <div
      className={cn(
        'flex flex-col items-center gap-3 px-4 py-12 text-center sm:px-6',
        className,
      )}
    >
      <div
        aria-hidden="true"
        className="rounded-full border border-border bg-surface-muted p-3 text-muted"
      >
        {icon ?? <DefaultEmptyIcon />}
      </div>
      <div>
        <h3 className="text-card-title font-semibold text-foreground">{title}</h3>
        {description ? (
          <p className="mx-auto mt-1 max-w-md text-label leading-6 text-muted">{description}</p>
        ) : null}
      </div>
      {action ? <div className="flex flex-wrap items-center justify-center gap-2">{action}</div> : null}
    </div>
  );
}
