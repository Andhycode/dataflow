import type { ReactNode } from 'react';
import { cn } from '../../utils/cn';

export interface CardHeaderProps {
  title: ReactNode;
  titleId?: string;
  description?: ReactNode;
  actions?: ReactNode;
  className?: string;
}

export function CardHeader({
  title,
  titleId,
  description,
  actions,
  className,
}: CardHeaderProps) {
  return (
    <div
      className={cn(
        'flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between',
        className,
      )}
    >
      <div className="min-w-0">
        <h2 id={titleId} className="text-card-title font-semibold text-foreground">
          {title}
        </h2>
        {description ? <p className="mt-1 text-label text-muted">{description}</p> : null}
      </div>
      {actions ? <div className="flex shrink-0 flex-wrap items-center gap-2">{actions}</div> : null}
    </div>
  );
}
