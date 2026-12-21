import type { ReactNode } from 'react';
import { HealthStatusCard } from '../components/HealthStatusCard';
import { Badge, type BadgeVariant } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import {
  type ButtonSize,
  type ButtonVariant,
} from '../components/ui/buttonStyles';
import { Card } from '../components/ui/Card';
import { Input } from '../components/ui/Input';
import { PageHeader } from '../components/ui/PageHeader';

const readyStack = [
  'React 19 + TypeScript',
  'Vite + Tailwind CSS v4',
  'React Router',
  'TanStack Query',
  'Axios',
];

const typeScale = [
  {
    label: 'Page title · 30px desktop / 24px mobile',
    sample: 'Judul halaman',
    className:
      'text-page-title font-semibold tracking-tight text-foreground lg:text-page-title-lg',
  },
  {
    label: 'Section title · 24px desktop / 20px mobile',
    sample: 'Judul seksi',
    className:
      'text-section-title font-semibold tracking-tight text-foreground lg:text-section-title-lg',
  },
  {
    label: 'Card title · 17px',
    sample: 'Judul card',
    className: 'text-card-title font-semibold text-foreground',
  },
  {
    label: 'Body · 16px',
    sample: 'Teks isi utama untuk paragraf yang lebih panjang.',
    className: 'text-body-lg text-foreground',
  },
  {
    label: 'Body · 15px',
    sample: 'Teks isi standar untuk konten aplikasi sehari-hari.',
    className: 'text-body text-foreground',
  },
  {
    label: 'Label · 14px',
    sample: 'Label input dan navigasi',
    className: 'text-label font-medium text-foreground',
  },
  {
    label: 'Meta · 12px',
    sample: 'Metadata, teks bantuan, dan status',
    className: 'text-meta text-muted',
  },
];

const colorSwatches = [
  { name: 'Background', token: '--df-background', swatch: 'bg-background' },
  { name: 'Surface', token: '--df-surface', swatch: 'bg-surface' },
  { name: 'Surface muted', token: '--df-surface-muted', swatch: 'bg-surface-muted' },
  { name: 'Border', token: '--df-border', swatch: 'bg-border' },
  { name: 'Control border', token: '--df-control-border', swatch: 'bg-control-border' },
  { name: 'Foreground', token: '--df-foreground', swatch: 'bg-foreground' },
  { name: 'Muted', token: '--df-muted', swatch: 'bg-muted' },
  { name: 'Primary', token: '--df-primary', swatch: 'bg-primary' },
  { name: 'Secondary', token: '--df-secondary', swatch: 'bg-secondary' },
  { name: 'Success', token: '--df-success', swatch: 'bg-success' },
  { name: 'Warning', token: '--df-warning', swatch: 'bg-warning' },
  { name: 'Danger', token: '--df-danger', swatch: 'bg-danger' },
  { name: 'Focus ring', token: '--df-ring', swatch: 'bg-ring' },
];

const buttonVariants: Array<{ variant: ButtonVariant; label: string }> = [
  { variant: 'primary', label: 'Primary' },
  { variant: 'secondary', label: 'Secondary' },
  { variant: 'outline', label: 'Outline' },
  { variant: 'ghost', label: 'Ghost' },
  { variant: 'danger', label: 'Danger' },
];

const buttonSizes: Array<{ size: ButtonSize; label: string }> = [
  { size: 'sm', label: 'Small' },
  { size: 'md', label: 'Medium' },
  { size: 'lg', label: 'Large' },
];

const statusBadges: Array<{ variant: BadgeVariant; label: string }> = [
  { variant: 'success', label: 'Success' },
  { variant: 'warning', label: 'Warning' },
  { variant: 'danger', label: 'Danger' },
  { variant: 'primary', label: 'Primary' },
  { variant: 'neutral', label: 'Neutral' },
];

function Section({
  id,
  title,
  description,
  children,
}: {
  id: string;
  title: string;
  description?: string;
  children: ReactNode;
}) {
  return (
    <section aria-labelledby={id} className="space-y-4">
      <div>
        <h2
          id={id}
          className="text-section-title font-semibold tracking-tight text-foreground lg:text-section-title-lg"
        >
          {title}
        </h2>
        {description ? (
          <p className="mt-1.5 max-w-3xl text-body text-muted">{description}</p>
        ) : null}
      </div>
      {children}
    </section>
  );
}

export function FoundationPage() {
  return (
    <div className="space-y-10 sm:space-y-12">
      <PageHeader
        eyebrow="Design System · Referensi"
        title="Fondasi UI/UX DataFlow"
        description="Token desain, komponen dasar, dan layout responsif untuk aplikasi pengelolaan data berskala besar. Halaman ini adalah referensi pengujian komponen dan tidak ditautkan dari navigasi utama aplikasi."
        actions={
          <>
            <Badge variant="primary" dot>
              Design System
            </Badge>
            <Badge variant="neutral">Responsif</Badge>
          </>
        }
      />

      <Section
        id="typography"
        title="Skala Tipografi"
        description="Hierarki teks dibatasi pada beberapa ukuran semantik agar halaman konsisten dan mudah dipindai."
      >
        <Card className="divide-y divide-border">
          {typeScale.map((row) => (
            <div
              key={row.label}
              className="grid gap-2 p-4 sm:grid-cols-[15rem_minmax(0,1fr)] sm:items-baseline sm:gap-4 sm:p-5"
            >
              <p className="text-meta text-muted">{row.label}</p>
              <p className={`min-w-0 break-words ${row.className}`}>{row.sample}</p>
            </div>
          ))}
        </Card>
      </Section>

      <Section
        id="colors"
        title="Warna & Status"
        description="Token warna semantik berubah otomatis antara mode terang dan gelap; kontras teks dan latar dijaga untuk keterbacaan."
      >
        <Card className="space-y-6 p-5 sm:p-6">
          <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
            {colorSwatches.map((color) => (
              <li key={color.token} className="min-w-0 rounded-lg border border-border p-3">
                <span
                  className={`block h-12 rounded-md border border-border ${color.swatch}`}
                  aria-hidden="true"
                />
                <p className="mt-2 text-label font-medium text-foreground">{color.name}</p>
                <code className="block truncate text-meta text-muted">{color.token}</code>
              </li>
            ))}
          </ul>

          <div>
            <p className="text-meta font-semibold uppercase tracking-[0.14em] text-muted">
              Badge status
            </p>
            <div className="mt-3 flex flex-wrap items-center gap-2">
              {statusBadges.map((badge) => (
                <Badge key={badge.variant} variant={badge.variant} dot>
                  {badge.label}
                </Badge>
              ))}
            </div>
          </div>
        </Card>
      </Section>

      <Section
        id="buttons-controls"
        title="Button & Form Controls"
        description="Kontrol interaktif memakai elemen HTML semantik, state focus yang jelas, dan ukuran yang nyaman di layar sentuh."
      >
        <div className="grid gap-6 lg:grid-cols-2">
          <Card className="space-y-5 p-5 sm:p-6">
            <div>
              <h3 className="text-card-title font-semibold text-foreground">Button</h3>
              <p className="mt-1 text-label text-muted">
                Lima varian warna dan tiga ukuran dengan state disabled.
              </p>
            </div>

            <div>
              <p className="text-meta font-semibold uppercase tracking-[0.14em] text-muted">
                Varian
              </p>
              <div className="mt-2 flex flex-wrap gap-2">
                {buttonVariants.map((item) => (
                  <Button key={item.variant} variant={item.variant}>
                    {item.label}
                  </Button>
                ))}
              </div>
            </div>

            <div>
              <p className="text-meta font-semibold uppercase tracking-[0.14em] text-muted">
                Ukuran
              </p>
              <div className="mt-2 flex flex-wrap items-center gap-2">
                {buttonSizes.map((item) => (
                  <Button key={item.size} size={item.size} variant="outline">
                    {item.label}
                  </Button>
                ))}
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-2 border-t border-border pt-4">
              <Button disabled>Nonaktif</Button>
              <Button variant="outline" disabled>
                Nonaktif outline
              </Button>
              <Button variant="ghost" disabled>
                Nonaktif ghost
              </Button>
            </div>
          </Card>

          <Card className="space-y-5 p-5 sm:p-6">
            <div>
              <h3 className="text-card-title font-semibold text-foreground">Input</h3>
              <p className="mt-1 text-label text-muted">
                Label, hint, pesan error, dan state disabled yang terhubung secara aksesibel.
              </p>
            </div>

            <div className="grid gap-5 sm:grid-cols-2">
              <Input
                label="Nama dataset"
                placeholder="Contoh: Penjualan 2026"
                hint="Gunakan nama yang mudah dikenali."
              />
              <Input label="Email" type="email" placeholder="nama@contoh.id" />
              <Input
                label="Kode record"
                defaultValue="DF-0001"
                hint="Gunakan kode unik."
                error="Kode sudah digunakan."
              />
              <Input
                label="Input nonaktif"
                defaultValue="Tidak dapat diubah"
                disabled
                hint="Dinonaktifkan saat mode baca."
              />
            </div>
          </Card>
        </div>
      </Section>

      <Section
        id="cards-badges"
        title="Card & Badge"
        description="Card membungkus konten terkait dengan border dan shadow ringan; badge menandai status atau kategori."
      >
        <div className="grid gap-4 sm:grid-cols-2">
          <Card className="p-5 sm:p-6">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="primary" dot>
                Dataset
              </Badge>
              <Badge variant="neutral">Read-only</Badge>
            </div>
            <h3 className="mt-4 text-card-title font-semibold text-foreground">
              Card dasar
            </h3>
            <p className="mt-2 text-body text-muted">
              Card memakai surface, border, radius, dan shadow yang konsisten di kedua tema.
            </p>
            <p className="mt-4 text-meta text-muted">Diperbarui 21 Desember 2026</p>
          </Card>

          <Card className="p-5 sm:p-6">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="success" dot>
                Terhubung
              </Badge>
              <Badge variant="warning" dot>
                Degraded
              </Badge>
              <Badge variant="danger" dot>
                Gagal
              </Badge>
            </div>
            <h3 className="mt-4 text-card-title font-semibold text-foreground">
              Card dengan aksi
            </h3>
            <p className="mt-2 text-body text-muted">
              Status sistem dan aksi utama dapat ditampilkan bersama tanpa dekorasi berlebih.
            </p>
            <div className="mt-4 flex flex-wrap gap-2">
              <Button size="sm">Aksi utama</Button>
              <Button size="sm" variant="outline">
                Aksi sekunder
              </Button>
            </div>
          </Card>
        </div>
      </Section>

      <Section
        id="responsive"
        title="Layout Responsif"
        description="Mobile di bawah 640px, tablet 640–1023px, dan desktop 1024px ke atas. Navigasi berubah menjadi sidebar pada desktop."
      >
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {[
            {
              title: 'Mobile',
              range: '< 640px',
              description:
                'Header dengan tombol menu, konten satu kolom, dan padding 16px.',
            },
            {
              title: 'Tablet',
              range: '640–1023px',
              description:
                'Menu tetap dapat diakses dari header, grid konten menjadi dua kolom, padding 24px.',
            },
            {
              title: 'Desktop',
              range: '≥ 1024px',
              description:
                'Sidebar 16rem tampil permanen, konten dibatasi lebar 80rem, padding 32px.',
            },
          ].map((item) => (
            <Card key={item.title} className="p-5">
              <div className="flex items-center justify-between gap-2">
                <h3 className="text-card-title font-semibold text-foreground">
                  {item.title}
                </h3>
                <Badge variant="neutral">{item.range}</Badge>
              </div>
              <p className="mt-2 text-label leading-6 text-muted">{item.description}</p>
            </Card>
          ))}
        </div>
      </Section>

      <Section
        id="system-status"
        title="Status & Stack Fondasi"
        description="Health check backend tetap tersedia dan memakai komponen yang sama dengan halaman lain."
      >
        <div className="grid gap-6 lg:grid-cols-2">
          <HealthStatusCard />

          <Card as="section" aria-labelledby="stack-card-title" className="p-5 sm:p-6">
            <h3 id="stack-card-title" className="text-card-title font-semibold text-foreground">
              Stack Fondasi
            </h3>
            <p className="mt-2 text-label leading-6 text-muted">
              Dependency aktif tanpa library UI tambahan.
            </p>
            <ul className="mt-4 grid gap-2">
              {readyStack.map((item) => (
                <li
                  key={item}
                  className="flex items-center gap-2 rounded-md border border-border bg-surface-muted px-3 py-2 text-label text-foreground"
                >
                  <span
                    className="size-1.5 shrink-0 rounded-full bg-primary"
                    aria-hidden="true"
                  />
                  {item}
                </li>
              ))}
            </ul>
          </Card>
        </div>
      </Section>

      <Card className="border-dashed p-5 text-label leading-6 text-muted">
        <strong className="font-semibold text-foreground">Halaman referensi:</strong> galeri
        komponen ini hanya untuk pengujian internal dan tidak ditampilkan di navigasi utama.
        Alur aplikasi utama berada di halaman Ringkasan setelah login.
      </Card>
    </div>
  );
}
