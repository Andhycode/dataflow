import { useId, useState, type FormEvent, type KeyboardEvent } from 'react';
import {
  createInitialPageInputState,
  formatPageNumber,
  getPageInputValue,
  resetPageInputState,
  shouldResetPageInputOnKey,
  submitPageNumberInput,
} from '../../utils/recordsPagination';
import { Button } from '../ui/Button';

export interface RecordsPaginationProps {
  pageNumber: number;
  totalPages: number | null;
  hasPrevious: boolean;
  hasNext: boolean;
  disabled: boolean;
  isLoadingPage: boolean;
  directPageEnabled: boolean;
  pendingPage?: number | null;
  pageError?: string | null;
  onPageErrorDismiss?: () => void;
  onFirst: () => void;
  onPrevious: () => void;
  onNext: () => void;
  onLast: () => void;
  /** Kembalikan pesan error bila halaman tidak dapat dituju, atau null bila valid. */
  onPageSubmit: (page: number) => string | null;
}

function FirstIcon() {
  return (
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
      <path d="m11 17-5-5 5-5M18 17l-5-5 5-5" />
    </svg>
  );
}

function PreviousIcon() {
  return (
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
  );
}

function NextIcon() {
  return (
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
  );
}

function LastIcon() {
  return (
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
      <path d="m13 17 5-5-5-5M6 17l5-5-5-5" />
    </svg>
  );
}

export function RecordsPagination({
  pageNumber,
  totalPages,
  hasPrevious,
  hasNext,
  disabled,
  isLoadingPage,
  directPageEnabled,
  pendingPage = null,
  pageError,
  onPageErrorDismiss,
  onFirst,
  onPrevious,
  onNext,
  onLast,
  onPageSubmit,
}: RecordsPaginationProps) {
  const inputId = useId();
  const statusId = useId();
  const errorId = useId();
  const directPageHintId = useId();
  const [inputState, setInputState] = useState(createInitialPageInputState);

  const pageValue = getPageInputValue(inputState.draft, pendingPage, pageNumber);
  const displayedError = inputState.error ?? pageError ?? null;
  const inputDisabled = disabled || !directPageEnabled;
  const firstDisabled = disabled || !hasPrevious;
  const previousDisabled = disabled || !hasPrevious;
  const nextDisabled = disabled || !hasNext;
  const lastDisabled =
    disabled || totalPages === null || pageNumber >= totalPages;

  const statusText = isLoadingPage
    ? 'Memuat halaman...'
    : totalPages === null
      ? `Halaman ${formatPageNumber(pageNumber)}. Total halaman belum diketahui.`
      : `Halaman ${formatPageNumber(pageNumber)} dari ${formatPageNumber(totalPages)}.`;

  const describedBy = [
    !directPageEnabled ? directPageHintId : null,
    displayedError ? errorId : null,
    !displayedError && totalPages === null && !isLoadingPage ? statusId : null,
  ]
    .filter(Boolean)
    .join(' ') || undefined;

  function clearInputState() {
    setInputState(resetPageInputState());
  }

  function dismissPageError() {
    if (pageError) {
      onPageErrorDismiss?.();
    }
  }

  function runAction(action: () => void) {
    clearInputState();
    dismissPageError();
    action();
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const result = submitPageNumberInput({
      rawValue: pageValue,
      totalPages,
      disabled,
      directPageEnabled,
      onPageSubmit,
    });
    if (result.status === 'ignored') {
      return;
    }
    if (result.status === 'error') {
      setInputState((previous) => ({ ...previous, error: result.message }));
      return;
    }

    clearInputState();
  }

  function handleInputKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (shouldResetPageInputOnKey(event.key)) {
      event.preventDefault();
      clearInputState();
      dismissPageError();
    }
  }

  return (
    <footer className="border-t border-border px-4 py-4 sm:px-5">
      <div className="flex flex-col gap-3 xl:flex-row xl:items-center xl:justify-between">
        <p
          id={statusId}
          role="status"
          aria-live="polite"
          className="text-meta text-muted"
        >
          {statusText}
        </p>

        <nav
          aria-label="Navigasi halaman records"
          aria-busy={disabled || undefined}
          className="flex flex-wrap items-center gap-1.5 sm:gap-2"
        >
          <Button
            variant="outline"
            size="sm"
            onClick={() => runAction(onFirst)}
            disabled={firstDisabled}
            aria-label="Halaman pertama"
            title="Halaman pertama"
          >
            <FirstIcon />
            <span className="hidden md:inline lg:hidden xl:inline">Pertama</span>
          </Button>

          <Button
            variant="outline"
            size="sm"
            onClick={() => runAction(onPrevious)}
            disabled={previousDisabled}
            aria-label="Halaman sebelumnya"
            title="Halaman sebelumnya"
          >
            <PreviousIcon />
            <span className="hidden sm:inline">Sebelumnya</span>
          </Button>

          <form onSubmit={handleSubmit} noValidate className="flex items-center">
            <div className="flex items-center gap-1 rounded-lg border border-border bg-surface-muted/70 py-1 pl-1.5 pr-2 sm:gap-1.5 sm:pl-2.5">
              <label
                htmlFor={inputId}
                className="sr-only text-meta text-muted sm:not-sr-only"
              >
                Halaman
              </label>
              <input
                id={inputId}
                name="page"
                type="text"
                inputMode="numeric"
                autoComplete="off"
                value={pageValue}
                onChange={(event) => {
                  setInputState({ draft: event.target.value, error: null });
                  dismissPageError();
                }}
                onKeyDown={handleInputKeyDown}
                disabled={inputDisabled}
                title={
                  directPageEnabled
                    ? 'Ketik nomor halaman lalu tekan Enter'
                    : 'Navigasi halaman langsung hanya tersedia untuk urutan tanggal dibuat menurun tanpa filter atau pencarian'
                }
                aria-invalid={displayedError ? true : undefined}
                aria-describedby={describedBy}
                className="focus-ring h-7 w-16 rounded-md border border-control-border bg-background px-1 text-center text-label font-semibold tabular-nums text-foreground transition-colors disabled:cursor-not-allowed disabled:border-border disabled:bg-surface-muted disabled:text-muted disabled:opacity-70"
              />
              <span
                className="whitespace-nowrap text-meta tabular-nums text-muted"
                title={
                  totalPages === null
                    ? 'Total halaman belum diketahui'
                    : `Dari ${formatPageNumber(totalPages)} halaman`
                }
              >
                dari {totalPages === null ? '?' : formatPageNumber(totalPages)}
              </span>
              {!directPageEnabled ? (
                <span id={directPageHintId} className="sr-only">
                  Navigasi halaman langsung hanya tersedia untuk urutan tanggal dibuat
                  menurun tanpa filter atau pencarian.
                </span>
              ) : null}
            </div>
          </form>

          <Button
            variant="outline"
            size="sm"
            onClick={() => runAction(onNext)}
            disabled={nextDisabled}
            aria-label="Halaman berikutnya"
            title="Halaman berikutnya"
          >
            <span className="hidden sm:inline">Berikutnya</span>
            <NextIcon />
          </Button>

          <Button
            variant="outline"
            size="sm"
            onClick={() => runAction(onLast)}
            disabled={lastDisabled}
            aria-label="Halaman terakhir"
            title={
              totalPages === null
                ? 'Halaman terakhir belum diketahui'
                : 'Halaman terakhir'
            }
          >
            <span className="hidden md:inline lg:hidden xl:inline">Terakhir</span>
            <LastIcon />
          </Button>
        </nav>
      </div>

      {displayedError ? (
        <p id={errorId} role="alert" className="mt-2 text-meta font-medium text-danger">
          {displayedError}
        </p>
      ) : null}
    </footer>
  );
}
