import { Link } from 'react-router-dom';
import { Badge } from '../components/ui/Badge';
import { buttonClassName } from '../components/ui/buttonStyles';
import { Card } from '../components/ui/Card';

export function NotFoundPage() {
  return (
    <div className="mx-auto max-w-lg py-10 sm:py-16">
      <Card className="p-6 text-center sm:p-10">
        <Badge variant="primary">404</Badge>
        <h1 className="mt-4 text-page-title font-semibold tracking-tight text-foreground lg:text-page-title-lg">
          Halaman tidak ditemukan
        </h1>
        <p className="mt-3 text-body text-muted">
          Rute yang kamu buka belum tersedia di fondasi frontend ini.
        </p>
        <Link to="/" className={buttonClassName({ className: 'mt-6' })}>
          Kembali ke beranda
        </Link>
      </Card>
    </div>
  );
}
