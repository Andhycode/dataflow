import type {
  RecordCategory,
  RecordsOrder,
  RecordsSort,
  RecordStatus,
} from '../../types/api';
import {
  CATEGORY_OPTIONS,
  ORDER_OPTIONS,
  SORT_OPTIONS,
  STATUS_OPTIONS,
} from '../../utils/records';
import { Button } from '../ui/Button';
import { Card } from '../ui/Card';
import { CardHeader } from '../ui/CardHeader';
import { Input } from '../ui/Input';
import { Select } from '../ui/Select';

export interface RecordsFilterPanelProps {
  searchInput: string;
  searchFeedback?: string;
  isSearchPending: boolean;
  category: RecordCategory | '';
  status: RecordStatus | '';
  sort: RecordsSort;
  order: RecordsOrder;
  hasActiveFilters: boolean;
  onSearchChange: (value: string) => void;
  onCategoryChange: (value: RecordCategory | '') => void;
  onStatusChange: (value: RecordStatus | '') => void;
  onSortChange: (value: RecordsSort) => void;
  onOrderChange: (value: RecordsOrder) => void;
  onResetFilters: () => void;
}

export function RecordsFilterPanel({
  searchInput,
  searchFeedback,
  isSearchPending,
  category,
  status,
  sort,
  order,
  hasActiveFilters,
  onSearchChange,
  onCategoryChange,
  onStatusChange,
  onSortChange,
  onOrderChange,
  onResetFilters,
}: RecordsFilterPanelProps) {
  return (
    <Card as="section" aria-labelledby="records-filter-title" className="p-4 sm:p-5">
      <CardHeader
        titleId="records-filter-title"
        title="Pencarian & filter"
        description="Pencarian kode atau nama, filter kategori/status, dan urutan langsung ke API records."
        actions={
          hasActiveFilters ? (
            <Button variant="outline" size="sm" onClick={onResetFilters}>
              Reset filter
            </Button>
          ) : undefined
        }
      />

      <div className="mt-5 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <div className="min-w-0 space-y-1.5 sm:col-span-2 xl:col-span-4">
          <Input
            label="Cari record"
            type="search"
            value={searchInput}
            onChange={(event) => onSearchChange(event.target.value)}
            placeholder="Kode atau nama record"
            hint="Kode dicocokkan persis, nama dicocokkan sebagian. Panjang 3–100 karakter."
            autoComplete="off"
            spellCheck={false}
          />
          {searchFeedback ? (
            <p role="status" aria-live="polite" className="text-meta font-medium text-warning">
              {searchFeedback}
            </p>
          ) : isSearchPending ? (
            <p role="status" aria-live="polite" className="text-meta text-muted">
              Menerapkan pencarian...
            </p>
          ) : null}
        </div>

        <Select
          label="Kategori"
          value={category}
          onChange={(event) => onCategoryChange(event.target.value as RecordCategory | '')}
        >
          <option value="">Semua kategori</option>
          {CATEGORY_OPTIONS.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </Select>

        <Select
          label="Status"
          value={status}
          onChange={(event) => onStatusChange(event.target.value as RecordStatus | '')}
        >
          <option value="">Semua status</option>
          {STATUS_OPTIONS.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </Select>

        <Select
          label="Urutkan berdasarkan"
          value={sort}
          onChange={(event) => onSortChange(event.target.value as RecordsSort)}
        >
          {SORT_OPTIONS.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </Select>

        <Select
          label="Arah urutan"
          value={order}
          onChange={(event) => onOrderChange(event.target.value as RecordsOrder)}
        >
          {ORDER_OPTIONS.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </Select>
      </div>
    </Card>
  );
}
