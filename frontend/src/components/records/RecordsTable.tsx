import { cn } from '../../utils/cn';
import type { RecordItem } from '../../types/api';
import {
  formatAmount,
  formatDateTime,
  getCategoryLabel,
  getStatusMeta,
} from '../../utils/records';
import { Badge } from '../ui/Badge';

const headerCellClass =
  'whitespace-nowrap border-b border-border px-3 py-3 text-meta font-semibold uppercase tracking-[0.08em] text-muted sm:px-4';

const cellClass = 'px-3 py-3.5 sm:px-4';

const skeletonWidths = ['w-20', 'w-36', 'w-20', 'w-16', 'w-24', 'w-28'];

function RecordsTableHead() {
  return (
    <thead className="bg-surface-muted/60">
      <tr>
        <th scope="col" className={cn(headerCellClass, 'text-left')}>
          Kode
        </th>
        <th scope="col" className={cn(headerCellClass, 'text-left')}>
          Nama
        </th>
        <th scope="col" className={cn(headerCellClass, 'text-left')}>
          Kategori
        </th>
        <th scope="col" className={cn(headerCellClass, 'text-left')}>
          Status
        </th>
        <th scope="col" className={cn(headerCellClass, 'text-right')}>
          Nominal
        </th>
        <th scope="col" className={cn(headerCellClass, 'text-left')}>
          Tanggal dibuat
        </th>
      </tr>
    </thead>
  );
}

function RecordMobileCard({ record }: { record: RecordItem }) {
  const status = getStatusMeta(record.status);
  return (
    <li className="p-4">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <code className="rounded bg-surface-muted px-1.5 py-0.5 text-meta font-medium text-foreground">
            {record.code}
          </code>
          <p className="mt-2 break-words text-body font-medium leading-6 text-foreground">
            {record.name}
          </p>
        </div>
        <Badge variant={status.variant} dot={status.dot} className="shrink-0">
          {status.label}
        </Badge>
      </div>
      <div className="mt-3 flex flex-wrap items-end justify-between gap-3">
        <div className="min-w-0 text-label text-muted">
          <p>{getCategoryLabel(record.category)}</p>
          <time
            dateTime={record.created_at}
            title={record.created_at}
            className="mt-1 block text-meta text-muted"
          >
            {formatDateTime(record.created_at)}
          </time>
        </div>
        <p className="shrink-0 text-body font-semibold tabular-nums text-foreground">
          {formatAmount(record.amount)}
        </p>
      </div>
    </li>
  );
}

export function RecordsTable({ records }: { records: RecordItem[] }) {
  return (
    <>
      <div
        role="region"
        aria-label="Tabel records"
        tabIndex={0}
        className="focus-ring hidden overflow-x-auto md:block"
      >
        <table className="w-full min-w-[46rem] border-collapse text-left">
          <caption className="sr-only">Daftar record DataFlow</caption>
          <RecordsTableHead />
          <tbody>
            {records.map((record) => {
              const status = getStatusMeta(record.status);
              return (
                <tr
                  key={record.id}
                  className="border-b border-border/80 transition-colors last:border-0 hover:bg-surface-muted/35"
                >
                  <td className={cn(cellClass, 'whitespace-nowrap')}>
                    <code className="rounded bg-surface-muted px-1.5 py-0.5 text-meta font-medium text-foreground">
                      {record.code}
                    </code>
                  </td>
                  <td className={cn(cellClass, 'text-label text-foreground')}>{record.name}</td>
                  <td className={cn(cellClass, 'whitespace-nowrap text-label text-muted')}>
                    {getCategoryLabel(record.category)}
                  </td>
                  <td className={cn(cellClass, 'whitespace-nowrap')}>
                    <Badge variant={status.variant} dot={status.dot}>
                      {status.label}
                    </Badge>
                  </td>
                  <td
                    className={cn(
                      cellClass,
                      'whitespace-nowrap text-right text-label font-medium tabular-nums text-foreground',
                    )}
                  >
                    {formatAmount(record.amount)}
                  </td>
                  <td className={cn(cellClass, 'whitespace-nowrap text-label text-muted')}>
                    <time dateTime={record.created_at} title={record.created_at}>
                      {formatDateTime(record.created_at)}
                    </time>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      <ul aria-label="Daftar record" className="divide-y divide-border/80 md:hidden">
        {records.map((record) => (
          <RecordMobileCard key={record.id} record={record} />
        ))}
      </ul>
    </>
  );
}

export function RecordsTableSkeleton() {
  return (
    <div role="status" aria-live="polite" aria-busy="true">
      <span className="sr-only">Memuat data records...</span>
      <div className="space-y-3 p-4 md:hidden" aria-hidden="true">
        {Array.from({ length: 4 }, (_, rowIndex) => (
          <div key={rowIndex} className="rounded-lg border border-border p-4">
            <div className="flex items-start justify-between gap-3">
              <div className="flex-1 space-y-2">
                <span className="block h-4 w-20 animate-pulse rounded bg-surface-muted" />
                <span className="block h-4 w-40 animate-pulse rounded bg-surface-muted" />
              </div>
              <span className="block h-5 w-16 animate-pulse rounded-full bg-surface-muted" />
            </div>
            <div className="mt-4 flex items-end justify-between gap-3">
              <div className="flex-1 space-y-2">
                <span className="block h-3 w-24 animate-pulse rounded bg-surface-muted" />
                <span className="block h-3 w-32 animate-pulse rounded bg-surface-muted" />
              </div>
              <span className="block h-4 w-24 animate-pulse rounded bg-surface-muted" />
            </div>
          </div>
        ))}
      </div>
      <div className="hidden overflow-x-auto md:block" aria-hidden="true">
        <table className="w-full min-w-[46rem] border-collapse text-left">
          <caption className="sr-only">Memuat daftar record</caption>
          <RecordsTableHead />
          <tbody>
            {Array.from({ length: 6 }, (_, rowIndex) => (
              <tr key={rowIndex} className="border-b border-border/80 last:border-0">
                {skeletonWidths.map((width, cellIndex) => (
                  <td key={cellIndex} className={cn(cellClass, 'py-4')}>
                    <span
                      className={cn(
                        'block h-4 animate-pulse rounded bg-surface-muted',
                        width,
                        cellIndex === 4 && 'ml-auto',
                      )}
                    />
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
