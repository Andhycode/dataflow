import { Badge } from '../components/ui/Badge';
import { Card } from '../components/ui/Card';
import { PageHeader } from '../components/ui/PageHeader';
import { useAuth } from '../context/authContext';

export function AppHomePage() {
  const { user } = useAuth();

  return (
    <div className="space-y-6 sm:space-y-8">
      <PageHeader
        eyebrow="Workspace"
        title="Ringkasan"
        description="Area terproteksi DataFlow. Dashboard dan tabel records akan dikembangkan pada tahap berikutnya."
        actions={
          <Badge variant="success" dot>
            Sesi aktif
          </Badge>
        }
      />

      <Card as="section" aria-labelledby="account-summary-title" className="p-5 sm:p-6">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
          <div className="min-w-0">
            <h2 id="account-summary-title" className="text-card-title font-semibold text-foreground">
              Akun aktif
            </h2>
            <p className="mt-1 text-label leading-6 text-muted">
              Anda sudah masuk ke area kerja dengan sesi yang tersimpan untuk tab ini.
            </p>
          </div>
          <Badge variant="primary">Terautentikasi</Badge>
        </div>

        <dl className="mt-5 grid gap-4 border-t border-border pt-5 sm:grid-cols-[10rem_minmax(0,1fr)]">
          <dt className="text-meta font-semibold uppercase tracking-[0.14em] text-muted">Email</dt>
          <dd className="min-w-0 break-all text-body font-medium text-foreground">
            {user?.email ?? '-'}
          </dd>
        </dl>

        <p className="mt-5 rounded-md border border-border bg-surface-muted px-4 py-3 text-label leading-6 text-muted">
          Fitur pengelolaan record akan hadir pada tahap berikutnya.
        </p>
      </Card>
    </div>
  );
}
