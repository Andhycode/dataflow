import type { DashboardCategoryCount } from '../../types/api';
import { formatCount, formatSharePercent, getSharePercent } from '../../utils/dashboard';
import { getCategoryLabel } from '../../utils/records';
import { Card } from '../ui/Card';
import { CardHeader } from '../ui/CardHeader';
import { EmptyState } from '../ui/EmptyState';

export function CategoryDistributionCard({
  categories,
  total,
}: {
  categories: DashboardCategoryCount[];
  total: number;
}) {
  return (
    <Card
      as="section"
      aria-labelledby="category-distribution-title"
      className="min-w-0 p-5 sm:p-6"
    >
      <CardHeader
        titleId="category-distribution-title"
        title="Distribusi kategori"
        description="Sebaran jumlah record pada setiap kategori dataset."
      />

      {total === 0 ? (
        <EmptyState
          title="Belum ada data kategori"
          description="Distribusi kategori akan tampil setelah record tersedia."
          className="px-0 py-10"
        />
      ) : (
        <ul className="mt-5 space-y-3">
          {categories.map((category) => {
            const share = getSharePercent(category.count, total);
            const label = getCategoryLabel(category.category);
            return (
              <li key={category.category} className="min-w-0">
                <div className="flex items-baseline justify-between gap-3 text-label">
                  <span className="min-w-0 truncate font-medium text-foreground">{label}</span>
                  <span className="shrink-0 tabular-nums text-muted">
                    <span className="font-semibold text-foreground">
                      {formatCount(category.count)}
                    </span>
                    <span className="ml-2 text-meta">
                      {formatSharePercent(category.count, total)}
                    </span>
                  </span>
                </div>
                <div
                  className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-surface-muted"
                  aria-hidden="true"
                >
                  <div
                    className="h-full rounded-full bg-primary/75"
                    style={{ width: `${share}%` }}
                  />
                </div>
              </li>
            );
          })}
        </ul>
      )}
    </Card>
  );
}
