import { cn } from '../../utils/cn';
import type { RecordItem } from '../../types/api';
import {
  formatAmount,
  formatDateTime,
  getCategoryLabel,
  getStatusMeta,
} from '../../utils/records';
import { Badge } from '../ui/Badge';

const TABLE_MIN_WIDTH = 'min-w-[52rem]';

const headerCellClass =
  'whitespace-nowrap border-b border-border px-3 py-3 text-meta font-semibold uppercase tracking-[0.08em] text-muted sm:px-4';

const cellClass = 'px-3 py-3.5 sm:px-4';

const skeletonWidths = ['w-20', 'w-36', 'w-20', 'w-16', 'w-24', 'w-28'];

function RecordsTableHead() {
  return (
    <thead className="bg-surface-muted">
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

export function RecordsTable({ records }: { records: RecordItem[] }) {
  return (
    <div
      role="region"
      aria-label="Tabel records"
      tabIndex={0}
      className="focus-ring overflow-x-auto"
    >
      <table className={cn('w-full border-collapse text-left', TABLE_MIN_WIDTH)}>
        <caption className="sr-only">Daftar record DataFlow</caption>
        <RecordsTableHead />
        <tbody>
          {records.map((record) => {
            const status = getStatusMeta(record.status);
            return (
              <tr
                key={record.id}
                className="border-b border-border transition-colors last:border-0 hover:bg-surface-muted/50"
              >
                <td className={cn(cellClass, 'whitespace-nowrap')}>
                  <code className="rounded bg-surface-muted px-1.5 py-0.5 text-meta font-medium text-foreground">
                    {record.code}
                  </code>
                </td>
                <td className={cn(cellClass, 'min-w-[11rem] text-label text-foreground')}>
                  {record.name}
                </td>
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
  );
}

export function RecordsTableSkeleton() {
  return (
    <div role="status" aria-live="polite" aria-busy="true">
      <span className="sr-only">Memuat data records...</span>
      <div className="overflow-x-auto" aria-hidden="true">
        <table className={cn('w-full border-collapse text-left', TABLE_MIN_WIDTH)}>
          <caption className="sr-only">Memuat daftar record</caption>
          <RecordsTableHead />
          <tbody>
            {Array.from({ length: 6 }, (_, rowIndex) => (
              <tr key={rowIndex} className="border-b border-border last:border-0">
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
