import { Link } from 'react-router-dom';

interface BrandProps {
  onNavigate?: () => void;
  subtitle?: string;
}

export function Brand({ onNavigate, subtitle }: BrandProps) {
  return (
    <Link
      to="/"
      onClick={onNavigate}
      className="focus-ring inline-flex min-w-0 items-center gap-3 rounded-md"
      aria-label="DataFlow — ke beranda"
    >
      <span className="grid size-9 shrink-0 place-items-center rounded-md bg-primary text-label font-bold text-primary-foreground">
        DF
      </span>
      <span className="min-w-0">
        <span className="block truncate text-label font-semibold tracking-wide text-foreground">
          DataFlow
        </span>
        {subtitle ? (
          <span className="block truncate text-meta text-muted">{subtitle}</span>
        ) : null}
      </span>
    </Link>
  );
}
