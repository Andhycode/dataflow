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
      className="focus-ring inline-flex min-w-0 items-center gap-3 rounded-lg"
      aria-label="DataFlow — ke beranda"
    >
      <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-primary text-meta font-bold tracking-tight text-primary-foreground">
        DF
      </span>
      <span className="min-w-0">
        <span className="block truncate text-body font-semibold tracking-tight text-foreground">
          DataFlow
        </span>
        {subtitle ? <span className="block truncate text-meta text-muted">{subtitle}</span> : null}
      </span>
    </Link>
  );
}
