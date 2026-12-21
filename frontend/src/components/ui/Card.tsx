import type { ComponentPropsWithoutRef } from 'react';
import { cn } from '../../utils/cn';

export interface CardProps extends ComponentPropsWithoutRef<'div'> {
  as?: 'div' | 'section';
}

export function Card({ as: Component = 'div', className, ...props }: CardProps) {
  return (
    <Component
      className={cn('rounded-lg border border-border bg-surface shadow-card', className)}
      {...props}
    />
  );
}
