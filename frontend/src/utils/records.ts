import type {
  RecordCategory,
  RecordStatus,
  RecordsOrder,
  RecordsSort,
} from '../types/api';

export const RECORDS_PAGE_SIZE = 20;
export const SEARCH_DEBOUNCE_MS = 350;
export const MIN_SEARCH_LENGTH = 3;
export const MAX_SEARCH_LENGTH = 100;

export interface SelectOption<T extends string> {
  value: T;
  label: string;
}

export const CATEGORY_OPTIONS: ReadonlyArray<SelectOption<RecordCategory>> = [
  { value: 'electronics', label: 'Elektronik' },
  { value: 'fashion', label: 'Fashion' },
  { value: 'home', label: 'Rumah Tangga' },
  { value: 'books', label: 'Buku' },
  { value: 'sports', label: 'Olahraga' },
  { value: 'toys', label: 'Mainan' },
  { value: 'food', label: 'Makanan' },
  { value: 'health', label: 'Kesehatan' },
];

export interface StatusDisplayMeta {
  label: string;
  variant: 'neutral' | 'success' | 'warning';
  dot: boolean;
}

export const STATUS_META: Record<RecordStatus, StatusDisplayMeta> = {
  active: { label: 'Aktif', variant: 'success', dot: true },
  inactive: { label: 'Nonaktif', variant: 'neutral', dot: false },
  pending: { label: 'Menunggu', variant: 'warning', dot: true },
};

export const STATUS_OPTIONS: ReadonlyArray<SelectOption<RecordStatus>> = [
  { value: 'active', label: STATUS_META.active.label },
  { value: 'inactive', label: STATUS_META.inactive.label },
  { value: 'pending', label: STATUS_META.pending.label },
];

export const SORT_OPTIONS: ReadonlyArray<SelectOption<RecordsSort>> = [
  { value: 'created_at', label: 'Tanggal dibuat' },
  { value: 'amount', label: 'Nominal' },
];

export const ORDER_OPTIONS: ReadonlyArray<SelectOption<RecordsOrder>> = [
  { value: 'desc', label: 'Menurun' },
  { value: 'asc', label: 'Menaik' },
];

export function getCategoryLabel(category: string): string {
  return CATEGORY_OPTIONS.find((option) => option.value === category)?.label ?? category;
}

export function getStatusMeta(status: string): StatusDisplayMeta {
  return STATUS_META[status as RecordStatus] ?? { label: status, variant: 'neutral', dot: false };
}

export function formatAmount(value: string): string {
  const match = /^([+-]?)(\d+)(?:\.(\d+))?$/.exec(value.trim());
  if (!match) {
    return value;
  }

  const [, sign, whole, fraction = ''] = match;
  const grouped = whole.replace(/\B(?=(\d{3})+(?!\d))/g, '.');
  const decimals = fraction.padEnd(2, '0').slice(0, 2);
  return `${sign === '-' ? '-Rp' : 'Rp'} ${grouped},${decimals}`;
}

const dateTimeFormatter = new Intl.DateTimeFormat('id-ID', {
  day: '2-digit',
  month: 'short',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
});

export function formatDateTime(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return value;
  }
  return dateTimeFormatter.format(date);
}

function countCharacters(value: string): number {
  return Array.from(value).length;
}

export function getRecordsTotalPages(
  count: number,
  pageSize: number = RECORDS_PAGE_SIZE,
): number | null {
  if (!Number.isFinite(count) || count < 0 || !Number.isFinite(pageSize) || pageSize <= 0) {
    return null;
  }
  return Math.max(1, Math.ceil(count / pageSize));
}

export function getLastPageSize(
  totalCount: number,
  pageSize: number = RECORDS_PAGE_SIZE,
): number {
  if (
    !Number.isFinite(totalCount) ||
    totalCount < 0 ||
    !Number.isFinite(pageSize) ||
    pageSize <= 0
  ) {
    return pageSize;
  }
  const remainder = totalCount % pageSize;
  return remainder === 0 ? pageSize : remainder;
}

export function getAppliedSearchQuery(value: string): string {
  const trimmed = value.trim();
  const length = countCharacters(trimmed);
  return length >= MIN_SEARCH_LENGTH && length <= MAX_SEARCH_LENGTH ? trimmed : '';
}

export function getSearchFeedback(value: string): string | undefined {
  const trimmed = value.trim();
  const length = countCharacters(trimmed);
  if (length === 0) {
    return undefined;
  }
  if (length < MIN_SEARCH_LENGTH) {
    return `Pencarian minimal ${MIN_SEARCH_LENGTH} karakter; kata kunci belum diterapkan.`;
  }
  if (length > MAX_SEARCH_LENGTH) {
    return `Pencarian maksimal ${MAX_SEARCH_LENGTH} karakter; kata kunci belum diterapkan.`;
  }
  return undefined;
}
