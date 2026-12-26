import type { ReactNode } from 'react';
import { cn } from '../../utils/cn';
import { Button } from './Button';
import { FormAlert } from './FormAlert';

export interface ErrorStateProps {
  title: string;
  description?: string;
  errorMessage: ReactNode;
  retryLabel: string;
  retryingLabel?: string;
  isRetrying?: boolean;
  onRetry: () => void;
  headingLevel?: 2 | 3;
  className?: string;
}

function WarningIcon() {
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
      <path d="M12 9v4m0 4h.01M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0Z" />
    </svg>
  );
}

export function ErrorState({
  title,
  description,
  errorMessage,
  retryLabel,
  retryingLabel = 'Mencoba lagi...',
  isRetrying = false,
  onRetry,
  headingLevel = 3,
  className,
}: ErrorStateProps) {
  const Heading = headingLevel === 2 ? 'h2' : 'h3';

  return (
    <div
      className={cn(
        'flex flex-col items-center gap-4 px-4 py-10 text-center sm:px-6',
        className,
      )}
    >
      <div
        aria-hidden="true"
        className="rounded-full border border-danger/25 bg-danger/10 p-3 text-danger"
      >
        <WarningIcon />
      </div>
      <div className="w-full max-w-md">
        <Heading className="text-card-title font-semibold text-foreground">{title}</Heading>
        {description ? (
          <p className="mt-1 text-label leading-6 text-muted">{description}</p>
        ) : null}
        <div className="mt-4 text-left">
          <FormAlert tone="danger">{errorMessage}</FormAlert>
        </div>
      </div>
      <Button variant="outline" onClick={onRetry} disabled={isRetrying}>
        {isRetrying ? retryingLabel : retryLabel}
      </Button>
    </div>
  );
}
