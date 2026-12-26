import { Card } from '../ui/Card';
import { Skeleton } from '../ui/Skeleton';

export function DashboardSkeleton() {
  return (
    <div role="status" aria-live="polite" aria-busy="true" className="space-y-6 sm:space-y-8">
      <span className="sr-only">Memuat ringkasan dashboard...</span>

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4" aria-hidden="true">
        {Array.from({ length: 4 }, (_, index) => (
          <Card key={index} className="p-5">
            <Skeleton className="h-3 w-24" />
            <Skeleton className="mt-4 h-8 w-28" />
            <Skeleton className="mt-4 h-3 w-36" />
          </Card>
        ))}
      </div>

      <div className="grid gap-5 lg:grid-cols-[minmax(0,0.9fr)_minmax(0,1.5fr)]" aria-hidden="true">
        <Card className="p-5 sm:p-6">
          <Skeleton className="h-5 w-36" />
          <Skeleton className="mt-2 h-3 w-48" />
          <div className="mt-6 flex flex-col items-center gap-6">
            <div className="size-40 animate-pulse rounded-full border-[18px] border-surface-muted sm:size-44" />
            <div className="w-full space-y-2">
              <Skeleton className="h-11 w-full" />
              <Skeleton className="h-11 w-full" />
              <Skeleton className="h-11 w-full" />
            </div>
          </div>
        </Card>
        <Card className="p-5 sm:p-6">
          <Skeleton className="h-5 w-40" />
          <Skeleton className="mt-2 h-3 w-56" />
          <div className="mt-6 space-y-5">
            {Array.from({ length: 5 }, (_, index) => (
              <div key={index}>
                <div className="flex items-center justify-between gap-4">
                  <Skeleton className="h-3.5 w-28" />
                  <Skeleton className="h-3.5 w-20" />
                </div>
                <Skeleton className="mt-2 h-2 w-full" />
              </div>
            ))}
          </div>
        </Card>
      </div>

      <Card className="overflow-hidden" aria-hidden="true">
        <div className="border-b border-border px-4 py-4 sm:px-5">
          <Skeleton className="h-5 w-36" />
          <Skeleton className="mt-2 h-3 w-64" />
        </div>
        <div className="space-y-3 p-4 sm:p-5">
          {Array.from({ length: 4 }, (_, index) => (
            <Skeleton key={index} className="h-10 w-full" />
          ))}
        </div>
      </Card>
    </div>
  );
}
