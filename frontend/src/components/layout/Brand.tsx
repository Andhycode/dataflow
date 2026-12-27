import { Link } from "react-router-dom";
import dataflowIcon from "../../assets/dataflow-icon.png";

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
      <img
        src={dataflowIcon}
        alt="DataFlow"
        className="size-9 shrink-0 rounded-lg"
      />
      <span className="min-w-0">
        <span className="block truncate text-body font-semibold tracking-tight text-foreground">
          DataFlow
        </span>
        {subtitle ? (
          <span className="block truncate text-meta text-muted">
            {subtitle}
          </span>
        ) : null}
      </span>
    </Link>
  );
}
