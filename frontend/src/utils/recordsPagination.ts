import type {
  RecordCategory,
  RecordsDirection,
  RecordsOrder,
  RecordsSort,
  RecordStatus,
} from '../types/api';
import type { RecordsQueryParams } from '../services/records';
import { getLastPageSize, RECORDS_PAGE_SIZE } from './records';

export interface RecordsPageRequest {
  direction: RecordsDirection;
  cursor?: string;
  page?: number;
  limit: number;
}

export interface PaginationState {
  filterKey: string;
  /** pages[pageNumber] menyimpan parameter query untuk halaman tersebut. */
  pages: Record<number, RecordsPageRequest>;
  /** Halaman aktif berbasis 1. */
  pageNumber: number;
  /** Total halaman dari endpoint count (fallback ke halaman terakhir tercapai). */
  totalPages: number | null;
}

export interface DirectPageContext {
  limit?: number;
  sort: RecordsSort;
  order: RecordsOrder;
  category: RecordCategory | '';
  status: RecordStatus | '';
  query: string;
}

export interface RecordsQueryContext {
  sort: RecordsSort;
  order: RecordsOrder;
  category: RecordCategory | '';
  status: RecordStatus | '';
  query: string;
}

export type PageNumberInputResult =
  | { ok: true; page: number }
  | { ok: false; message: string };

export interface PageInputState {
  draft: string | null;
  error: string | null;
}

export type PageNumberSubmitResult =
  | { status: 'ignored' }
  | { status: 'error'; message: string }
  | { status: 'submitted'; page: number };

export type PageNavigationDecision =
  | { type: 'noop' }
  | { type: 'first' }
  | { type: 'direct'; page: number };

export type DirectPageLoadResult =
  | { status: 'success' }
  | { status: 'failure'; error: unknown }
  | { status: 'superseded' };

export interface DirectPageLoader {
  load: (page: number) => Promise<DirectPageLoadResult>;
  cancel: () => void;
  dispose: () => void;
  isPending: () => boolean;
}

export const FIRST_PAGE_REQUEST: RecordsPageRequest = {
  direction: 'forward',
  limit: RECORDS_PAGE_SIZE,
};

export function createInitialPagination(): PaginationState {
  return {
    filterKey: '',
    pages: { 1: FIRST_PAGE_REQUEST },
    pageNumber: 1,
    totalPages: null,
  };
}

function normalizeForContext(
  pagination: PaginationState,
  filterKey: string,
): PaginationState {
  return pagination.filterKey === filterKey
    ? pagination
    : createInitialPagination();
}

export function resolveActivePagination(
  pagination: PaginationState,
  filterKey: string,
): PaginationState {
  if (pagination.filterKey === filterKey) {
    return pagination;
  }
  return { ...createInitialPagination(), filterKey };
}

export function isDirectPageContextSupported(context: DirectPageContext): boolean {
  const limit = context.limit ?? RECORDS_PAGE_SIZE;
  return (
    limit === RECORDS_PAGE_SIZE &&
    context.sort === 'created_at' &&
    context.order === 'desc' &&
    context.category === '' &&
    context.status === '' &&
    context.query === ''
  );
}

export function parsePageNumberInput(
  rawValue: string,
  totalPages: number | null,
): PageNumberInputResult {
  const trimmed = rawValue.trim();
  if (!/^\d+$/.test(trimmed)) {
    return {
      ok: false,
      message: 'Masukkan nomor halaman berupa angka bulat minimal 1.',
    };
  }

  const page = Number(trimmed);
  if (!Number.isSafeInteger(page) || page < 1) {
    return {
      ok: false,
      message: 'Masukkan nomor halaman berupa angka bulat minimal 1.',
    };
  }
  if (totalPages === null) {
    return {
      ok: false,
      message: 'Total halaman belum tersedia. Coba lagi setelah data dimuat.',
    };
  }
  if (page > totalPages) {
    return {
      ok: false,
      message: `Nomor halaman harus antara 1 dan ${formatPageNumber(totalPages)}.`,
    };
  }
  return { ok: true, page };
}

export function formatPageNumber(value: number): string {
  return new Intl.NumberFormat('id-ID').format(value);
}

export function resolvePageNavigation(
  currentPage: number,
  targetPage: number,
): PageNavigationDecision {
  if (targetPage === currentPage) {
    return { type: 'noop' };
  }
  if (targetPage === 1) {
    return { type: 'first' };
  }
  return { type: 'direct', page: targetPage };
}

export function createInitialPageInputState(): PageInputState {
  return { draft: null, error: null };
}

export function getPageInputValue(
  draft: string | null,
  pendingPage: number | null,
  pageNumber: number,
): string {
  return draft ?? String(pendingPage ?? pageNumber);
}

export function shouldResetPageInputOnKey(key: string): boolean {
  return key === 'Escape';
}

export function resetPageInputState(): PageInputState {
  return createInitialPageInputState();
}

export function submitPageNumberInput(options: {
  rawValue: string;
  totalPages: number | null;
  disabled: boolean;
  directPageEnabled: boolean;
  onPageSubmit: (page: number) => string | null;
}): PageNumberSubmitResult {
  if (options.disabled || !options.directPageEnabled) {
    return { status: 'ignored' };
  }

  const validation = parsePageNumberInput(options.rawValue, options.totalPages);
  if (!validation.ok) {
    return { status: 'error', message: validation.message };
  }

  const submissionError = options.onPageSubmit(validation.page);
  if (submissionError) {
    return { status: 'error', message: submissionError };
  }

  return { status: 'submitted', page: validation.page };
}

export function buildDirectPageRequest(page: number): RecordsPageRequest {
  return {
    direction: 'forward',
    limit: RECORDS_PAGE_SIZE,
    page,
  };
}

export function buildDirectPageQueryParams(page: number): RecordsQueryParams {
  return {
    limit: RECORDS_PAGE_SIZE,
    page,
    direction: 'forward',
    sort: 'created_at',
    order: 'desc',
  };
}

export function buildRecordsQueryParams(
  pageRequest: RecordsPageRequest,
  context: RecordsQueryContext,
): RecordsQueryParams {
  const params: RecordsQueryParams = {
    limit: pageRequest.limit,
    direction: pageRequest.direction,
    sort: context.sort,
    order: context.order,
  };

  if (pageRequest.page !== undefined) {
    params.page = pageRequest.page;
  } else if (pageRequest.cursor) {
    params.cursor = pageRequest.cursor;
  }
  if (context.category !== '') {
    params.category = context.category;
  }
  if (context.status !== '') {
    params.status = context.status;
  }
  if (context.query !== '') {
    params.q = context.query;
  }
  return params;
}

export function firstPage(
  pagination: PaginationState,
  filterKey: string,
  totalPages: number | null,
): PaginationState {
  const current = normalizeForContext(pagination, filterKey);
  if (current.pageNumber <= 1) {
    return current;
  }
  const pages = current.pages[1]
    ? current.pages
    : { ...current.pages, 1: FIRST_PAGE_REQUEST };
  return {
    ...current,
    filterKey,
    pages,
    pageNumber: 1,
    totalPages: current.totalPages ?? totalPages,
  };
}

export function nextPage(
  pagination: PaginationState,
  filterKey: string,
  nextCursor: string,
  totalPages: number | null,
): PaginationState {
  if (!nextCursor) {
    return normalizeForContext(pagination, filterKey);
  }
  const current = normalizeForContext(pagination, filterKey);
  const targetPage = current.pageNumber + 1;
  const pages = { ...current.pages };
  if (!pages[targetPage]) {
    pages[targetPage] = {
      direction: 'forward',
      cursor: nextCursor,
      limit: RECORDS_PAGE_SIZE,
    };
  }
  return {
    ...current,
    filterKey,
    pages,
    pageNumber: targetPage,
    totalPages: current.totalPages ?? totalPages,
  };
}

export function previousPage(
  pagination: PaginationState,
  filterKey: string,
  prevCursor: string | undefined,
  totalPages: number | null,
): PaginationState {
  const current = normalizeForContext(pagination, filterKey);
  if (current.pageNumber <= 1) {
    return current;
  }
  const targetPage = current.pageNumber - 1;
  const pages = { ...current.pages };
  if (!pages[targetPage]) {
    if (targetPage === 1) {
      pages[1] = FIRST_PAGE_REQUEST;
    } else {
      if (!prevCursor) {
        return current;
      }
      pages[targetPage] = {
        direction: 'reverse',
        cursor: prevCursor,
        limit: RECORDS_PAGE_SIZE,
      };
    }
  }
  return {
    ...current,
    filterKey,
    pages,
    pageNumber: targetPage,
    totalPages: current.totalPages ?? totalPages,
  };
}

export function lastPage(
  pagination: PaginationState,
  filterKey: string,
  totalPages: number,
  totalCount: number,
): PaginationState {
  const current = normalizeForContext(pagination, filterKey);
  const lastPageRequest: RecordsPageRequest = {
    direction: 'reverse',
    limit: getLastPageSize(totalCount, RECORDS_PAGE_SIZE),
  };
  return {
    ...current,
    filterKey,
    pages: {
      ...current.pages,
      [totalPages]: lastPageRequest,
    },
    pageNumber: totalPages,
    totalPages,
  };
}

export function directPage(
  pagination: PaginationState,
  filterKey: string,
  targetPage: number,
  totalPages: number | null,
): PaginationState {
  const current = normalizeForContext(pagination, filterKey);
  const pages: Record<number, RecordsPageRequest> = {
    ...current.pages,
    [targetPage]: buildDirectPageRequest(targetPage),
  };
  // Paksa navigasi tetangga setelah lompatan langsung memakai cursor dari
  // respons halaman aktif, bukan descriptor lama yang mungkin tersimpan.
  if (targetPage - 1 > 1) {
    delete pages[targetPage - 1];
  }
  if (targetPage + 1 > 1) {
    delete pages[targetPage + 1];
  }
  return {
    ...current,
    filterKey,
    pages,
    pageNumber: targetPage,
    totalPages: current.totalPages ?? totalPages,
  };
}

export function createDirectPageLoader(
  fetchPage: (page: number, signal: AbortSignal) => Promise<unknown>,
): DirectPageLoader {
  let requestId = 0;
  let activeController: AbortController | null = null;

  function cancel() {
    requestId += 1;
    activeController?.abort();
    activeController = null;
  }

  function load(page: number): Promise<DirectPageLoadResult> {
    cancel();
    const currentId = requestId;
    const controller = new AbortController();
    activeController = controller;

    let request: Promise<unknown>;
    try {
      request = Promise.resolve(fetchPage(page, controller.signal));
    } catch (error) {
      request = Promise.reject(error);
    }

    return request.then(
      () => {
        if (requestId !== currentId) {
          return { status: 'superseded' } as const;
        }
        activeController = null;
        return { status: 'success' } as const;
      },
      (error: unknown) => {
        if (requestId !== currentId) {
          return { status: 'superseded' } as const;
        }
        activeController = null;
        return { status: 'failure', error } as const;
      },
    );
  }

  return {
    load,
    cancel,
    dispose: cancel,
    isPending: () => activeController !== null,
  };
}
