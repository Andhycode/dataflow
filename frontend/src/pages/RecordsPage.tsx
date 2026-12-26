import { useEffect, useMemo, useRef, useState } from 'react';
import { RecordsFilterPanel } from '../components/records/RecordsFilterPanel';
import { RecordsPagination } from '../components/records/RecordsPagination';
import { RecordsTable, RecordsTableSkeleton } from '../components/records/RecordsTable';
import { Button } from '../components/ui/Button';
import { Card } from '../components/ui/Card';
import { CardHeader } from '../components/ui/CardHeader';
import { EmptyState } from '../components/ui/EmptyState';
import { ErrorState } from '../components/ui/ErrorState';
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
  /** cursors[index] adalah cursor untuk halaman index + 1. */
  cursors: Array<string | undefined>;
  /** Halaman aktif berbasis 1. */
  pageNumber: number;
  /** Total halaman hanya diketahui bila halaman terakhir sudah tercapai. */
  totalPages: number | null;
}

function createInitialPagination(): PaginationState {
  return {
    filterKey: '',
    cursors: [undefined],
    pageNumber: 1,
    totalPages: null,
  };
}

export function RecordsPage() {
  const [searchInput, setSearchInput] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');
  const [category, setCategory] = useState<RecordCategory | ''>('');
  const [status, setStatus] = useState<RecordStatus | ''>('');
  const [sort, setSort] = useState<RecordsSort>(DEFAULT_SORT);
  const [order, setOrder] = useState<RecordsOrder>(DEFAULT_ORDER);
  const [pagination, setPagination] = useState<PaginationState>(createInitialPagination);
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
        setPagination(createInitialPagination());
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
  const activePagination =
    pagination.filterKey === filterKey ? pagination : createInitialPagination();
  const pageNumber = activePagination.pageNumber;
  const activeCursors = activePagination.cursors;
  const cursor = activeCursors[pageNumber - 1];
  const maxVisitedPage = activeCursors.length;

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

  // Total hanya dapat dipastikan setelah respons terakhir (has_more=false)
  // tercapai. Tanpa dukungan count di backend, halaman sebelumnya tidak boleh
  // menebak total.
  const responseTotalPages = data && !data.page.has_more ? pageNumber : null;
  const totalPages = activePagination.totalPages ?? responseTotalPages;

  function resetCursorHistory() {
    setPagination(createInitialPagination());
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
      const current =
        previous.filterKey === filterKey ? previous : createInitialPagination();
      const currentPage = current.pageNumber;
      const cursors = [...current.cursors];
      cursors[currentPage] = nextCursor;
      return {
        ...current,
        filterKey,
        cursors,
        pageNumber: currentPage + 1,
      };
    });
  }

  function handlePreviousPage() {
    if (isFetching || pageNumber <= 1) {
      return;
    }
    setPagination((previous) => {
      const current =
        previous.filterKey === filterKey ? previous : createInitialPagination();
      return {
        ...current,
        filterKey,
        pageNumber: Math.max(1, current.pageNumber - 1),
        totalPages: current.totalPages ?? totalPages,
      };
    });
  }

  function handleFirstPage() {
    if (isFetching || pageNumber <= 1) {
      return;
    }
    setPagination((previous) => {
      const current =
        previous.filterKey === filterKey ? previous : createInitialPagination();
      return {
        ...current,
        filterKey,
        pageNumber: 1,
        totalPages: current.totalPages ?? totalPages,
      };
    });
  }

  function handleLastPage() {
    if (isFetching || totalPages === null || pageNumber >= totalPages) {
      return;
    }
    if (activeCursors.length < totalPages) {
      return;
    }
    setPagination((previous) => {
      const current =
        previous.filterKey === filterKey ? previous : createInitialPagination();
      return {
        ...current,
        filterKey,
        pageNumber: totalPages,
        totalPages,
      };
    });
  }

  function handlePageSubmit(target: number): string | null {
    if (!Number.isInteger(target) || target < 1) {
      return 'Masukkan nomor halaman berupa angka bulat minimal 1.';
    }
    if (isFetching) {
      return 'Halaman sedang dimuat. Coba lagi setelah selesai.';
    }
    if (totalPages !== null && target > totalPages) {
      return `Nomor halaman harus antara 1 dan ${totalPages}.`;
    }
    if (target === pageNumber) {
      return null;
    }
    if (target <= maxVisitedPage) {
      setPagination((previous) => {
        const current =
          previous.filterKey === filterKey ? previous : createInitialPagination();
        return {
          ...current,
          filterKey,
          pageNumber: target,
          totalPages: current.totalPages ?? totalPages,
        };
      });
      return null;
    }
    if (
      target === maxVisitedPage + 1 &&
      pageNumber === maxVisitedPage &&
      canGoNext
    ) {
      handleNextPage();
      return null;
    }
    if (totalPages === null) {
      return `Halaman ${target} belum dapat diakses langsung. Gunakan tombol Berikutnya untuk maju.`;
    }
    return `Nomor halaman harus antara 1 dan ${totalPages}.`;
  }

  const recordCount = data?.data.length ?? 0;
  let summaryText = 'Memuat data records...';
  if (isError) {
    summaryText = 'Data records gagal dimuat.';
  } else if (data) {
    summaryText = `Menampilkan ${recordCount} record di halaman ${pageNumber} · ${
      data.page.has_more ? 'masih ada data berikutnya' : 'halaman terakhir'
    }${isFetching && !isPending ? ' · memperbarui...' : ''}`;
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
        aria-busy={isFetching && !isPending}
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
          disabled={isFetching}
          isLoadingPage={isFetching && !isPending}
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
