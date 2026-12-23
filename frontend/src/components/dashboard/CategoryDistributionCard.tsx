import type { DashboardCategoryCount } from '../../types/api';
import { formatCount, formatSharePercent, getSharePercent } from '../../utils/dashboard';
import { getCategoryLabel } from '../../utils/records';
import { Card } from '../ui/Card';

export function CategoryDistributionCard({
  categories,
  total,
}: {
  categories: DashboardCategoryCount[];
  total: number;
}) {
  return (
    <Card as="section" aria-labelledby="category-distribution-title" className="p-5 sm:p-6">
      <div>
        <h2
          id="category-distribution-title"
          className="text-card-title font-semibold text-foreground"
        >
          Distribusi kategori
        </h2>
        <p className="mt-1 text-label text-muted">
          Sebaran jumlah record pada setiap kategori dataset.
        </p>
      </div>

      {total === 0 ? (
        <p className="mt-6 rounded-lg border border-dashed border-border px-4 py-8 text-center text-label text-muted">
          Belum ada data kategori untuk ditampilkan.
        </p>
      ) : (
        <ul className="mt-6 space-y-4">
          {categories.map((category) => {
            const share = getSharePercent(category.count, total);
            const label = getCategoryLabel(category.category);
            return (
              <li key={category.category}>
                <div className="flex items-center justify-between gap-3 text-label">
                  <span className="min-w-0 truncate font-medium text-foreground">{label}</span>
                  <span className="shrink-0 tabular-nums text-muted">
                    <span className="font-semibold text-foreground">
                      {formatCount(category.count)}
                    </span>{' '}
                    · {formatSharePercent(category.count, total)}
                  </span>
                </div>
                <div
                  className="mt-2 h-2 overflow-hidden rounded-full bg-surface-muted"
                  aria-hidden="true"
                >
                  <div
                    className="h-full rounded-full bg-gradient-to-r from-primary/65 to-primary"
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
