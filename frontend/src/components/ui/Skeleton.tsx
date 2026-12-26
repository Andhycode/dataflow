import type { ComponentPropsWithoutRef } from 'react';
import { cn } from '../../utils/cn';

export interface SkeletonProps extends ComponentPropsWithoutRef<'span'> {
  shape?: 'md' | 'lg' | 'full';
}

const shapeClasses: Record<NonNullable<SkeletonProps['shape']>, string> = {
  md: 'rounded-md',
  lg: 'rounded-lg',
  full: 'rounded-full',
};

export function Skeleton({ shape = 'md', className, ...props }: SkeletonProps) {
  return (
    <span
      aria-hidden="true"
      className={cn('block animate-pulse bg-surface-muted', shapeClasses[shape], className)}
      {...props}
    />
  );
}
