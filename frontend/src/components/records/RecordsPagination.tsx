import { Button } from '../ui/Button';

export interface RecordsPaginationProps {
  pageNumber: number;
  hasPrevious: boolean;
  hasNext: boolean;
  disabled: boolean;
  isLoadingPage: boolean;
  onPrevious: () => void;
  onNext: () => void;
}

export function RecordsPagination({
  pageNumber,
  hasPrevious,
  hasNext,
  disabled,
  isLoadingPage,
  onPrevious,
  onNext,
}: RecordsPaginationProps) {
  return (
    <footer className="flex flex-col gap-3 border-t border-border px-4 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-5">
      <div className="flex flex-wrap items-center gap-2 text-label text-muted">
        <span>
          Halaman <span className="font-semibold text-foreground">{pageNumber}</span>
        </span>
        {isLoadingPage ? (
          <span role="status" className="text-meta text-muted">
            Memuat halaman...
          </span>
        ) : null}
      </div>
      <nav aria-label="Navigasi halaman records" className="flex items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          onClick={onPrevious}
          disabled={disabled || !hasPrevious}
        >
          Sebelumnya
        </Button>
        <Button variant="outline" size="sm" onClick={onNext} disabled={disabled || !hasNext}>
          Berikutnya
        </Button>
      </nav>
    </footer>
  );
}
