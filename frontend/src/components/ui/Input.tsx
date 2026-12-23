import { useId, type InputHTMLAttributes } from 'react';
import { cn } from '../../utils/cn';

export interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label: string;
  hint?: string;
  error?: string;
}

export function Input({ label, hint, error, id, className, ...props }: InputProps) {
  const generatedId = useId();
  const inputId = id ?? generatedId;
  const hintId = hint ? `${inputId}-hint` : undefined;
  const errorId = error ? `${inputId}-error` : undefined;
  const describedBy = [hintId, errorId].filter(Boolean).join(' ') || undefined;

  return (
    <div className="space-y-1.5">
      <label htmlFor={inputId} className="block text-label font-medium text-foreground">
        {label}
      </label>
      <input
        id={inputId}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy}
        className={cn(
          'focus-ring h-10 w-full rounded-lg border border-control-border bg-background/60 px-3 text-body text-foreground transition-colors placeholder:text-muted/80 hover:border-control-border disabled:cursor-not-allowed disabled:bg-surface-muted disabled:opacity-70',
          error && 'border-danger',
          className,
        )}
        {...props}
      />
      {hintId ? (
        <p id={hintId} className="text-meta text-muted">
          {hint}
        </p>
      ) : null}
      {errorId ? (
        <p id={errorId} className="text-meta font-medium text-danger">
          {error}
        </p>
      ) : null}
    </div>
  );
}
