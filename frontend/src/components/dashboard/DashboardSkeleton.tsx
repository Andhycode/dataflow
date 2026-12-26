import { Card } from '../ui/Card';
import { Skeleton } from '../ui/Skeleton';

export function DashboardSkeleton() {
  return (
    <div role="status" aria-live="polite" aria-busy="true" className="space-y-6 sm:space-y-8">
      <span className="sr-only">Memuat ringkasan dashboard...</span>

      <div className="grid min-w-0 gap-4 sm:grid-cols-2 xl:grid-cols-4" aria-hidden="true">
        {Array.from({ length: 4 }, (_, index) => (
          <Card key={index} className="min-w-0 p-4 sm:p-5">
            <div className="flex items-start justify-between gap-3">
              <Skeleton className="h-3 w-24" />
              <Skeleton className="size-8" />
            </div>
            <Skeleton className="mt-3 h-8 w-28" />
            <Skeleton className="mt-2 h-3 w-36" />
          </Card>
        ))}
      </div>

      <div
        className="grid min-w-0 gap-5 lg:grid-cols-2 xl:grid-cols-[minmax(0,0.9fr)_minmax(0,1.5fr)]"
        aria-hidden="true"
      >
        <Card className="min-w-0 p-5 sm:p-6">
          <Skeleton className="h-5 w-36" />
          <Skeleton className="mt-2 h-3 w-48" />
          <div className="mt-6 flex justify-center">
            <Skeleton shape="full" className="size-36 sm:size-40" />
          </div>
          <div className="mt-5 space-y-3 border-t border-border pt-3">
            {Array.from({ length: 3 }, (_, index) => (
              <div key={index} className="flex items-center gap-3">
                <Skeleton shape="full" className="size-2" />
                <Skeleton className="h-3.5 w-20" />
                <Skeleton className="ml-auto h-3.5 w-16" />
              </div>
            ))}
          </div>
        </Card>
        <Card className="min-w-0 p-5 sm:p-6">
          <Skeleton className="h-5 w-40" />
          <Skeleton className="mt-2 h-3 w-56" />
          <div className="mt-5 space-y-3">
            {Array.from({ length: 6 }, (_, index) => (
              <div key={index}>
                <div className="flex items-center justify-between gap-4">
                  <Skeleton className="h-3.5 w-28" />
                  <Skeleton className="h-3.5 w-20" />
                </div>
                <Skeleton className="mt-1.5 h-1.5 w-full" />
              </div>
            ))}
          </div>
        </Card>
      </div>

      <Card className="min-w-0 overflow-hidden" aria-hidden="true">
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
