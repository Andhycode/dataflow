import { Pagination, type PaginationProps } from '../ui/Pagination';

export type RecordsPaginationProps = Omit<PaginationProps, 'ariaLabel' | 'itemLabel'>;

export function RecordsPagination(props: RecordsPaginationProps) {
  return <Pagination {...props} ariaLabel="Navigasi halaman records" itemLabel="records" />;
}
