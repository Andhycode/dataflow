import type { ReactNode } from 'react';
import { cn } from '../../utils/cn';

export interface FormAlertProps {
  children: ReactNode;
  tone?: 'danger' | 'success';
}

export function FormAlert({ children, tone = 'danger' }: FormAlertProps) {
  return (
    <div
      role={tone === 'danger' ? 'alert' : 'status'}
      className={cn(
        'rounded-lg border px-3.5 py-3 text-label leading-5',
        tone === 'danger'
          ? 'border-danger/25 bg-danger/10 text-danger'
          : 'border-success/25 bg-success/10 text-success',
      )}
    >
      {children}
    </div>
  );
}
