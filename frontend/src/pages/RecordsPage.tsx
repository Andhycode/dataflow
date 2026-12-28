import { useEffect, useMemo, useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { RecordsFilterPanel } from '../components/records/RecordsFilterPanel';
import { RecordsPagination } from '../components/records/RecordsPagination';
import { RecordsTable, RecordsTableSkeleton } from '../components/records/RecordsTable';
import { Button } from '../components/ui/Button';
import { Card } from '../components/ui/Card';
import { CardHeader } from '../components/ui/CardHeader';
import { EmptyState } from '../components/ui/EmptyState';
import { ErrorState } from '../components/ui/ErrorState';
import { PageHeader } from '../components/ui/PageHeader';
import {
  recordsQueryKey,
  useRecordsCountQuery,
  useRecordsQuery,
} from '../hooks/useRecords';
import { fetchRecords, type RecordsQueryParams } from '../services/records';
import type {
  RecordCategory,
  RecordStatus,
  RecordsOrder,
  RecordsSort,
} from '../types/api';
import { getApiErrorMessage } from '../utils/apiError';
import {
  getAppliedSearchQuery,
  getRecordsTotalPages,
  getSearchFeedback,
  RECORDS_PAGE_SIZE,
  SEARCH_DEBOUNCE_MS,
} from '../utils/records';
import {
  buildDirectPageQueryParams,
  buildRecordsQueryParams,
  createDirectPageLoader,
  createInitialPagination,
  directPage,
  firstPage,
  formatPageNumber,
  isDirectPageContextSupported,
  lastPage,
  nextPage,
  previousPage,
  resolveActivePagination,
  resolvePageNavigation,
} from '../utils/recordsPagination';

const DEFAULT_SORT: RecordsSort = 'created_at';
const DEFAULT_ORDER: RecordsOrder = 'desc';

export function RecordsPage() {
  const queryClient = useQueryClient();
  const [searchInput, setSearchInput] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');
  const [category, setCategory] = useState<RecordCategory | ''>('');
  const [status, setStatus] = useState<RecordStatus | ''>('');
  const [sort, setSort] = useState<RecordsSort>(DEFAULT_SORT);
  const [order, setOrder] = useState<RecordsOrder>(DEFAULT_ORDER);
  const [pagination, setPagination] = useState(createInitialPagination);
  const [directPagePending, setDirectPagePending] = useState(false);
  const [directPageTarget, setDirectPageTarget] = useState<number | null>(null);
  const [directPageError, setDirectPageError] = useState<string | null>(null);
  const [directLoader] = useState(() =>
    createDirectPageLoader((page, signal) => {
      const directParams = buildDirectPageQueryParams(page);
      return queryClient.fetchQuery({
        queryKey: recordsQueryKey(directParams),
        queryFn: () => fetchRecords(directParams, signal),
        retry: false,
        staleTime: 0,
      });
    }),
  );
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
        directLoader.cancel();
        setDirectPagePending(false);
        setDirectPageTarget(null);
        setDirectPageError(null);
        setPagination(createInitialPagination());
      }
    }, SEARCH_DEBOUNCE_MS);
    return () => window.clearTimeout(timeoutId);
  }, [searchInput, directLoader]);

  useEffect(() => {
    return () => {
      directLoader.dispose();
    };
  }, [directLoader]);

  const appliedQuery = getAppliedSearchQuery(debouncedSearch);
  const searchFeedback = getSearchFeedback(searchInput);
  const isSearchPending = searchInput.trim() !== debouncedSearch;

  const filterKey = useMemo(
    () => JSON.stringify([appliedQuery, category, status, sort, order]),
    [appliedQuery, category, status, sort, order],
  );

  // Nilai turunan memakai halaman pertama bila konteks filter berubah, sehingga
  // request tidak pernah memakai cursor dari konteks filter sebelumnya.
  const activePagination = resolveActivePagination(pagination, filterKey);
  const pageNumber = activePagination.pageNumber;
  const activePageRequest = activePagination.pages[pageNumber] ?? {
    direction: 'forward' as const,
    limit: RECORDS_PAGE_SIZE,
  };
  const activePageLimit = activePageRequest.limit;
  const activePageDirection = activePageRequest.direction;
  const activePageCursor = activePageRequest.cursor;
  const activePage = activePageRequest.page;
  const isDirectPageSupported =
    searchInput.trim() === '' &&
    isDirectPageContextSupported({
      limit: RECORDS_PAGE_SIZE,
      sort,
      order,
      category,
      status,
      query: appliedQuery,
    });

  const queryParams = useMemo<RecordsQueryParams>(
    () =>
      buildRecordsQueryParams(
        {
          direction: activePageDirection,
          cursor: activePageCursor,
          page: activePage,
          limit: activePageLimit,
        },
        { sort, order, category, status, query: appliedQuery },
      ),
    [
      activePageLimit,
      activePageDirection,
      activePageCursor,
      activePage,
      sort,
      order,
      category,
      status,
      appliedQuery,
    ],
  );

  const countParams = useMemo(
    () => ({
      category: category === '' ? undefined : category,
      status: status === '' ? undefined : status,
      q: appliedQuery === '' ? undefined : appliedQuery,
    }),
    [category, status, appliedQuery],
  );

  const { data, error, isPending, isError, isFetching, refetch } = useRecordsQuery(queryParams);
  const { data: countData } = useRecordsCountQuery(countParams);

  const hasActiveFilters =
    searchInput.trim() !== '' || category !== '' || status !== '';
  const hasAppliedFilters = appliedQuery !== '' || category !== '' || status !== '';

  // Total halaman dihitung dari count endpoint yang sudah di-cache backend;
  // fallback ke halaman terakhir hanya bila count belum/tidak tersedia.
  const countTotalPages = countData ? getRecordsTotalPages(countData.count) : null;
  const responseTotalPages = data && !data.page.has_more_forward ? pageNumber : null;
  const totalPages = countTotalPages ?? activePagination.totalPages ?? responseTotalPages;

  const canGoNext = Boolean(
    data?.page.has_more_forward &&
      data.page.next_cursor &&
      (totalPages === null || pageNumber < totalPages),
  );
  const canGoPrevious = pageNumber > 1;
  const isPaginationBusy = isFetching || directPagePending;
  const isLoadingPage = (isFetching && !isPending) || directPagePending;

  function cancelDirectPageRequest() {
    directLoader.cancel();
    setDirectPagePending(false);
    setDirectPageTarget(null);
    setDirectPageError(null);
  }

  function resetPaginationForContextChange() {
    cancelDirectPageRequest();
    setPagination(createInitialPagination());
  }

  function handleResetFilters() {
    debouncedSearchRef.current = '';
    setSearchInput('');
    setDebouncedSearch('');
    setCategory('');
    setStatus('');
    resetPaginationForContextChange();
  }

  function handleCategoryChange(value: RecordCategory | '') {
    setCategory(value);
    resetPaginationForContextChange();
  }

  function handleStatusChange(value: RecordStatus | '') {
    setStatus(value);
    resetPaginationForContextChange();
  }

  function handleSortChange(value: RecordsSort) {
    setSort(value);
    resetPaginationForContextChange();
  }

  function handleOrderChange(value: RecordsOrder) {
    setOrder(value);
    resetPaginationForContextChange();
  }

  function handleNextPage() {
    const nextCursor = data?.page.next_cursor;
    if (
      isPaginationBusy ||
      directLoader.isPending() ||
      !data?.page.has_more_forward ||
      !nextCursor ||
      (totalPages !== null && pageNumber >= totalPages)
    ) {
      return;
    }
    setDirectPageError(null);
    setPagination((previous) => nextPage(previous, filterKey, nextCursor, totalPages));
  }

  function handlePreviousPage() {
    if (isPaginationBusy || directLoader.isPending() || pageNumber <= 1) {
      return;
    }
    setDirectPageError(null);
    const prevCursor = data?.page.prev_cursor;
    setPagination((previous) =>
      previousPage(previous, filterKey, prevCursor, totalPages),
    );
  }

  function handleFirstPage() {
    if (isPaginationBusy || directLoader.isPending() || pageNumber <= 1) {
      return;
    }
    setDirectPageError(null);
    setPagination((previous) => firstPage(previous, filterKey, totalPages));
  }

  function handleLastPage() {
    if (
      isPaginationBusy ||
      directLoader.isPending() ||
      totalPages === null ||
      pageNumber >= totalPages ||
      !countData
    ) {
      return;
    }
    setDirectPageError(null);
    setPagination((previous) =>
      lastPage(previous, filterKey, totalPages, countData.count),
    );
  }

  function startDirectPageNavigation(targetPage: number) {
    setDirectPageTarget(targetPage);
    setDirectPagePending(true);
    setDirectPageError(null);

    void directLoader.load(targetPage).then((result) => {
      if (result.status === 'superseded') {
        return;
      }
      setDirectPagePending(false);
      setDirectPageTarget(null);
      if (result.status === 'failure') {
        setDirectPageError(getApiErrorMessage(result.error));
        return;
      }
      setPagination((previous) =>
        directPage(previous, filterKey, targetPage, totalPages),
      );
    });
  }

  function handlePageSubmit(target: number): string | null {
    if (!isDirectPageSupported) {
      return 'Navigasi halaman langsung hanya tersedia untuk urutan tanggal dibuat menurun tanpa filter atau pencarian.';
    }
    if (isPaginationBusy || directLoader.isPending()) {
      return 'Halaman sedang dimuat. Coba lagi setelah selesai.';
    }
    if (!Number.isSafeInteger(target) || target < 1) {
      return 'Masukkan nomor halaman berupa angka bulat minimal 1.';
    }
    if (totalPages === null) {
      return 'Total halaman belum tersedia. Coba lagi setelah data dimuat.';
    }
    if (target > totalPages) {
      return `Nomor halaman harus antara 1 dan ${formatPageNumber(totalPages)}.`;
    }

    const decision = resolvePageNavigation(pageNumber, target);
    if (decision.type === 'noop') {
      setDirectPageError(null);
      return null;
    }
    if (decision.type === 'first') {
      setDirectPageError(null);
      setPagination((previous) => firstPage(previous, filterKey, totalPages));
      return null;
    }

    startDirectPageNavigation(decision.page);
    return null;
  }

  const recordCount = data?.data.length ?? 0;
  let summaryText = 'Memuat data records...';
  if (isError) {
    summaryText = 'Data records gagal dimuat.';
  } else if (data) {
    summaryText = `Menampilkan ${recordCount} record di halaman ${pageNumber} · ${
      data.page.has_more_forward ? 'masih ada data berikutnya' : 'halaman terakhir'
    }${isLoadingPage ? ' · memperbarui...' : ''}`;
  }

  return (
    <div className="space-y-6 sm:space-y-8">
      <PageHeader
        title="Records"
        description="Telusuri record berdasarkan kode atau nama, saring kategori dan status, lalu urutkan hasilnya."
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
        aria-busy={(isFetching && !isPending) || directPagePending}
        className="min-w-0 overflow-hidden"
      >
        <CardHeader
          className="border-b border-border px-4 py-4 sm:px-5"
          titleId="records-list-title"
          title="Daftar record"
          description={<span role="status" aria-live="polite">{summaryText}</span>}
        />

        {isPending ? (
          <RecordsTableSkeleton />
        ) : isError ? (
          <ErrorState
            title="Gagal memuat records"
            description="Periksa koneksi atau coba lagi beberapa saat."
            errorMessage={getApiErrorMessage(error)}
            retryLabel="Coba lagi"
            isRetrying={isFetching}
            onRetry={() => void refetch()}
          />
        ) : data && data.data.length === 0 ? (
          <EmptyState
            icon={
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
            }
            title={
              hasAppliedFilters ? 'Tidak ada record yang cocok' : 'Belum ada data records'
            }
            description={
              hasAppliedFilters
                ? 'Coba ubah kata kunci, kategori, atau status filter.'
                : 'Server belum mengembalikan data untuk halaman ini.'
            }
            action={
              hasAppliedFilters ? (
                <Button variant="outline" size="sm" onClick={handleResetFilters}>
                  Reset filter
                </Button>
              ) : undefined
            }
          />
        ) : data ? (
          <RecordsTable records={data.data} />
        ) : null}

        <RecordsPagination
          key={filterKey}
          pageNumber={pageNumber}
          totalPages={totalPages}
          hasPrevious={canGoPrevious}
          hasNext={canGoNext}
          disabled={isPaginationBusy}
          isLoadingPage={isLoadingPage}
          directPageEnabled={isDirectPageSupported}
          pendingPage={directPageTarget}
          pageError={directPageError}
          onPageErrorDismiss={() => setDirectPageError(null)}
          onFirst={handleFirstPage}
          onPrevious={handlePreviousPage}
          onNext={handleNextPage}
          onLast={handleLastPage}
          onPageSubmit={handlePageSubmit}
        />
      </Card>
    </div>
  );
}
