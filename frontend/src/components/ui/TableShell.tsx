import type { ComponentPropsWithoutRef, ReactNode } from 'react';
import { cn } from '../../utils/cn';

export interface TableShellProps extends ComponentPropsWithoutRef<'div'> {
  label: string;
  tableClassName?: string;
  children: ReactNode;
}

export function TableShell({
  label,
  tableClassName,
  className,
  children,
  ...props
}: TableShellProps) {
  return (
    <div
      role="region"
      aria-label={label}
      tabIndex={0}
      className={cn('focus-ring overflow-x-auto', className)}
      {...props}
    >
      <table
        className={cn('w-full min-w-[46rem] border-collapse text-left', tableClassName)}
      >
        {children}
      </table>
    </div>
  );
}
