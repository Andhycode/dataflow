import { Button } from './Button';

export interface PaginationProps {
  pageNumber: number;
  hasPrevious: boolean;
  hasNext: boolean;
  disabled: boolean;
  isLoadingPage: boolean;
  onPrevious: () => void;
  onNext: () => void;
  ariaLabel: string;
  itemLabel?: string;
}

export function Pagination({
  pageNumber,
  hasPrevious,
  hasNext,
  disabled,
  isLoadingPage,
  onPrevious,
  onNext,
  ariaLabel,
  itemLabel = 'data',
}: PaginationProps) {
  return (
    <footer className="flex flex-col gap-3 border-t border-border px-4 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-5">
      <div className="flex flex-wrap items-center gap-2 text-label text-muted">
        <span className="inline-flex items-center gap-1.5">
          Halaman
          <span
            aria-current="page"
            className="inline-flex h-6 min-w-6 items-center justify-center rounded-md border border-border bg-surface-muted px-1.5 text-meta font-semibold tabular-nums text-foreground"
          >
            {pageNumber}
          </span>
        </span>
        <span className="text-meta">· {itemLabel}</span>
        {isLoadingPage ? (
          <span role="status" className="text-meta text-muted">
            Memuat halaman...
          </span>
        ) : null}
      </div>
      <nav aria-label={ariaLabel} className="flex items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          onClick={onPrevious}
          disabled={disabled || !hasPrevious}
          aria-label="Halaman sebelumnya"
        >
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.8"
            strokeLinecap="round"
            strokeLinejoin="round"
            className="size-4"
            aria-hidden="true"
          >
            <path d="m15 18-6-6 6-6" />
          </svg>
          Sebelumnya
        </Button>
        <Button
          variant="outline"
          size="sm"
          onClick={onNext}
          disabled={disabled || !hasNext}
          aria-label="Halaman berikutnya"
        >
          Berikutnya
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.8"
            strokeLinecap="round"
            strokeLinejoin="round"
            className="size-4"
            aria-hidden="true"
          >
            <path d="m9 18 6-6-6-6" />
          </svg>
        </Button>
      </nav>
    </footer>
  );
}
