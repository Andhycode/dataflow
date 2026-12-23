const countFormatter = new Intl.NumberFormat('id-ID');

export function formatCount(value: number): string {
  return countFormatter.format(Number.isFinite(value) ? value : 0);
}

export function getSharePercent(count: number, total: number): number {
  if (!Number.isFinite(count) || !Number.isFinite(total) || total <= 0) {
    return 0;
  }
  return Math.min(100, Math.max(0, (count / total) * 100));
}

export function formatSharePercent(count: number, total: number): string {
  const percent = getSharePercent(count, total);
  return `${percent.toLocaleString('id-ID', { maximumFractionDigits: 1 })}%`;
}
