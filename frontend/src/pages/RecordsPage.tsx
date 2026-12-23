import { useEffect, useMemo, useRef, useState } from 'react';
import { RecordsFilterPanel } from '../components/records/RecordsFilterPanel';
import { RecordsPagination } from '../components/records/RecordsPagination';
import { RecordsTable, RecordsTableSkeleton } from '../components/records/RecordsTable';
import { Badge } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import { Card } from '../components/ui/Card';
import { FormAlert } from '../components/ui/FormAlert';
import { PageHeader } from '../components/ui/PageHeader';
import { useRecordsQuery } from '../hooks/useRecords';
import type {
  RecordCategory,
  RecordStatus,
  RecordsOrder,
  RecordsSort,
} from '../types/api';
import { getApiErrorMessage } from '../utils/apiError';
import {
  getAppliedSearchQuery,
  getSearchFeedback,
  RECORDS_PAGE_SIZE,
  SEARCH_DEBOUNCE_MS,
} from '../utils/records';

const DEFAULT_SORT: RecordsSort = 'created_at';
const DEFAULT_ORDER: RecordsOrder = 'desc';

interface PaginationState {
  filterKey: string;
  cursors: Array<string | undefined>;
}

function firstPageCursors(): Array<string | undefined> {
  return [undefined];
}

export function RecordsPage() {
  const [searchInput, setSearchInput] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');
  const [category, setCategory] = useState<RecordCategory | ''>('');
  const [status, setStatus] = useState<RecordStatus | ''>('');
  const [sort, setSort] = useState<RecordsSort>(DEFAULT_SORT);
  const [order, setOrder] = useState<RecordsOrder>(DEFAULT_ORDER);
  const [pagination, setPagination] = useState<PaginationState>(() => ({
    filterKey: '',
    cursors: firstPageCursors(),
  }));
  const debouncedSearchRef = useRef('');

  useEffect(() => {
    const timeoutId = window.setTimeout(() => {
      const nextSearch = searchInput.trim();
      const previousSearch = debouncedSearchRef.current;
      if (nextSearch === previousSearch) {
        return;
      }

      debouncedSearchRef.current = nextSearch;
      setDebouncedSearch(nextSearch);

      if (
        getAppliedSearchQuery(previousSearch) !== getAppliedSearchQuery(nextSearch)
      ) {
        setPagination({ filterKey: '', cursors: firstPageCursors() });
      }
    }, SEARCH_DEBOUNCE_MS);
    return () => window.clearTimeout(timeoutId);
  }, [searchInput]);

  const appliedQuery = getAppliedSearchQuery(debouncedSearch);
  const searchFeedback = getSearchFeedback(searchInput);
  const isSearchPending = searchInput.trim() !== debouncedSearch;

  const filterKey = useMemo(
    () => JSON.stringify([appliedQuery, category, status, sort, order]),
    [appliedQuery, category, status, sort, order],
  );

  // Nilai turunan memakai halaman pertama bila konteks filter berubah, sehingga
  // request tidak pernah memakai cursor dari konteks filter sebelumnya.
  const activeCursors =
    pagination.filterKey === filterKey ? pagination.cursors : firstPageCursors();
  const cursor = activeCursors[activeCursors.length - 1];
  const pageNumber = activeCursors.length;

  const queryParams = useMemo(
    () => ({
      limit: RECORDS_PAGE_SIZE,
      cursor,
      category: category === '' ? undefined : category,
      status: status === '' ? undefined : status,
      q: appliedQuery === '' ? undefined : appliedQuery,
      sort,
      order,
    }),
    [cursor, category, status, appliedQuery, sort, order],
  );

  const { data, error, isPending, isError, isFetching, refetch } = useRecordsQuery(queryParams);

  const hasActiveFilters =
    searchInput.trim() !== '' || category !== '' || status !== '';
  const hasAppliedFilters = appliedQuery !== '' || category !== '' || status !== '';

  const canGoNext = Boolean(data?.page.has_more && data.page.next_cursor);
  const canGoPrevious = pageNumber > 1;

  function resetCursorHistory() {
    setPagination({ filterKey: '', cursors: firstPageCursors() });
  }

  function handleResetFilters() {
    debouncedSearchRef.current = '';
    setSearchInput('');
    setDebouncedSearch('');
    setCategory('');
    setStatus('');
    resetCursorHistory();
  }

  function handleCategoryChange(value: RecordCategory | '') {
    setCategory(value);
    resetCursorHistory();
  }

  function handleStatusChange(value: RecordStatus | '') {
    setStatus(value);
    resetCursorHistory();
  }

  function handleSortChange(value: RecordsSort) {
    setSort(value);
    resetCursorHistory();
  }

  function handleOrderChange(value: RecordsOrder) {
    setOrder(value);
    resetCursorHistory();
  }

  function handleNextPage() {
    const nextCursor = data?.page.next_cursor;
    if (isFetching || !data?.page.has_more || !nextCursor) {
      return;
    }
    setPagination((previous) => {
      const previousCursors =
        previous.filterKey === filterKey ? previous.cursors : firstPageCursors();
      return { filterKey, cursors: [...previousCursors, nextCursor] };
    });
  }

  function handlePreviousPage() {
    if (isFetching) {
      return;
    }
    setPagination((previous) => {
      const previousCursors =
        previous.filterKey === filterKey ? previous.cursors : firstPageCursors();
      if (previousCursors.length <= 1) {
        return previous;
      }
      return { filterKey, cursors: previousCursors.slice(0, -1) };
    });
  }

  const recordCount = data?.data.length ?? 0;
  let summaryText = 'Memuat data records...';
  if (isError) {
    summaryText = 'Data records gagal dimuat.';
  } else if (data) {
    summaryText = `Menampilkan ${recordCount} data di halaman ${pageNumber} (batas ${data.page.limit}/halaman) · ${
      data.page.has_more ? 'masih ada data berikutnya' : 'akhir daftar'
    }${isFetching ? ' · memperbarui...' : ''}`;
  }

  return (
    <div className="space-y-6 sm:space-y-8">
      <PageHeader
        eyebrow="Data"
        title="Records"
        description="Telusuri record dari server dengan pencarian kode atau nama, filter kategori dan status, serta pengurutan tanggal dibuat atau nominal. Data dimuat per halaman menggunakan cursor."
        actions={<Badge variant="neutral">Hanya baca</Badge>}
      />

      <RecordsFilterPanel
        searchInput={searchInput}
        searchFeedback={searchFeedback}
        isSearchPending={isSearchPending}
        category={category}
        status={status}
        sort={sort}
        order={order}
        hasActiveFilters={hasActiveFilters}
        onSearchChange={setSearchInput}
        onCategoryChange={handleCategoryChange}
        onStatusChange={handleStatusChange}
        onSortChange={handleSortChange}
        onOrderChange={handleOrderChange}
        onResetFilters={handleResetFilters}
      />

      <Card
        as="section"
        aria-labelledby="records-list-title"
        aria-busy={isFetching && !isPending}
        className="overflow-hidden"
      >
        <div className="flex flex-col gap-3 border-b border-border px-4 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-5">
          <div className="min-w-0">
            <h2 id="records-list-title" className="text-card-title font-semibold text-foreground">
              Daftar record
            </h2>
            <p className="mt-1 text-label text-muted" role="status" aria-live="polite">
              {summaryText}
            </p>
          </div>
          {data ? (
            <div className="flex shrink-0 flex-wrap items-center gap-2">
              <Badge variant="primary">Halaman {pageNumber}</Badge>
              <Badge variant="neutral">{recordCount} data</Badge>
            </div>
          ) : null}
        </div>

        {isPending ? (
          <RecordsTableSkeleton />
        ) : isError ? (
          <div className="flex flex-col items-center gap-4 px-4 py-10 text-center sm:px-6">
            <div
              aria-hidden="true"
              className="rounded-full border border-danger/25 bg-danger/10 p-3 text-danger"
            >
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
            </div>
            <div className="w-full max-w-md">
              <h3 className="text-card-title font-semibold text-foreground">
                Gagal memuat records
              </h3>
              <p className="mt-1 text-label leading-6 text-muted">
                Periksa koneksi atau coba lagi beberapa saat.
              </p>
              <div className="mt-4 text-left">
                <FormAlert tone="danger">{getApiErrorMessage(error)}</FormAlert>
              </div>
            </div>
            <Button variant="outline" onClick={() => void refetch()} disabled={isFetching}>
              {isFetching ? 'Mencoba lagi...' : 'Coba lagi'}
            </Button>
          </div>
        ) : data && data.data.length === 0 ? (
          <div className="flex flex-col items-center gap-4 px-4 py-12 text-center sm:px-6">
            <div
              aria-hidden="true"
              className="rounded-full border border-border bg-surface-muted p-3 text-muted"
            >
              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
                className="size-5"
              >
                <circle cx="11" cy="11" r="7" />
                <path d="m20 20-3.5-3.5" />
              </svg>
            </div>
            <div>
              <h3 className="text-card-title font-semibold text-foreground">
                {hasAppliedFilters ? 'Tidak ada record yang cocok' : 'Belum ada data records'}
              </h3>
              <p className="mx-auto mt-1 max-w-md text-label leading-6 text-muted">
                {hasAppliedFilters
                  ? 'Coba ubah kata kunci, kategori, atau status filter.'
                  : 'Server belum mengembalikan data untuk halaman ini.'}
              </p>
            </div>
            {hasAppliedFilters ? (
              <Button variant="outline" size="sm" onClick={handleResetFilters}>
                Reset filter
              </Button>
            ) : null}
          </div>
        ) : data ? (
          <RecordsTable records={data.data} />
        ) : null}

        <RecordsPagination
          pageNumber={pageNumber}
          hasPrevious={canGoPrevious}
          hasNext={canGoNext}
          disabled={isFetching}
          isLoadingPage={isFetching && !isPending}
          onPrevious={handlePreviousPage}
          onNext={handleNextPage}
        />
      </Card>
    </div>
  );
}
