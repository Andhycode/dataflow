import { Pagination, type PaginationProps } from '../ui/Pagination';

export type UsersPaginationProps = Omit<PaginationProps, 'ariaLabel' | 'itemLabel'>;

export function UsersPagination(props: UsersPaginationProps) {
  return <Pagination {...props} ariaLabel="Navigasi halaman pengguna" itemLabel="pengguna" />;
}
