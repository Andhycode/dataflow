import { cn } from '../../utils/cn';
import type { RecordItem } from '../../types/api';
import {
  formatAmount,
  formatDateTime,
  getCategoryLabel,
  getStatusMeta,
} from '../../utils/records';
import { Badge } from '../ui/Badge';
import { Skeleton } from '../ui/Skeleton';
import { TableShell } from '../ui/TableShell';

const headerCellClass =
  'whitespace-nowrap border-b border-border px-2 py-2.5 text-meta font-semibold uppercase tracking-[0.08em] text-muted xl:px-3.5 xl:py-3';

const cellClass = 'px-2 py-3 align-middle xl:px-3.5';

const skeletonWidths = ['w-20', 'w-32', 'w-20', 'w-16', 'w-24', 'w-28'];

function RecordsTableHead() {
  return (
    <thead className="bg-surface-muted/50">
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
    <li className="p-4 transition-colors hover:bg-surface-muted/20">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <code className="inline-block rounded-md border border-border/80 bg-surface-muted px-1.5 py-0.5 text-meta font-medium text-foreground">
            {record.code}
          </code>
          <p className="mt-2 break-words text-label font-medium leading-5 text-foreground">
            {record.name}
          </p>
        </div>
        <Badge variant={status.variant} dot={status.dot} className="shrink-0">
          {status.label}
        </Badge>
      </div>
      <div className="mt-3 flex items-end justify-between gap-3">
        <div className="min-w-0 text-meta text-muted">
          <p className="break-words">{getCategoryLabel(record.category)}</p>
          <time
            dateTime={record.created_at}
            title={record.created_at}
            className="mt-1 block"
          >
            {formatDateTime(record.created_at)}
          </time>
        </div>
        <p className="shrink-0 text-label font-semibold tabular-nums text-foreground">
          {formatAmount(record.amount)}
        </p>
      </div>
    </li>
  );
}

export function RecordsTable({ records }: { records: RecordItem[] }) {
  return (
    <>
      <TableShell
        label="Tabel records"
        minWidthClassName="min-w-[40rem]"
        className="hidden md:block"
      >
        <caption className="sr-only">Daftar record DataFlow</caption>
        <RecordsTableHead />
        <tbody>
          {records.map((record) => {
            const status = getStatusMeta(record.status);
            return (
              <tr
                key={record.id}
                className="border-b border-border/70 transition-colors last:border-0 hover:bg-surface-muted/40"
              >
                <td className={cn(cellClass, 'whitespace-nowrap')}>
                  <code className="rounded-md border border-border/80 bg-surface-muted px-1.5 py-0.5 text-meta font-medium text-foreground">
                    {record.code}
                  </code>
                </td>
                <td className={cn(cellClass, 'break-words text-label text-foreground')}>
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
      </TableShell>

      <ul aria-label="Daftar record" className="divide-y divide-border/70 md:hidden">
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
                <Skeleton className="h-4 w-20" />
                <Skeleton className="h-4 w-40" />
              </div>
              <Skeleton shape="full" className="h-5 w-16" />
            </div>
            <div className="mt-4 flex items-end justify-between gap-3">
              <div className="flex-1 space-y-2">
                <Skeleton className="h-3 w-24" />
                <Skeleton className="h-3 w-32" />
              </div>
              <Skeleton className="h-4 w-24" />
            </div>
          </div>
        ))}
      </div>
      <div className="hidden overflow-x-auto md:block" aria-hidden="true">
        <table className="w-full min-w-[40rem] border-collapse text-left">
          <caption className="sr-only">Memuat daftar record</caption>
          <RecordsTableHead />
          <tbody>
            {Array.from({ length: 6 }, (_, rowIndex) => (
              <tr key={rowIndex} className="border-b border-border/70 last:border-0">
                {skeletonWidths.map((width, cellIndex) => (
                  <td key={cellIndex} className={cellClass}>
                    <Skeleton
                      className={cn('h-4', width, cellIndex === 4 && 'ml-auto')}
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
