# DataFlow DESIGN.md

**Design direction:** Quiet Precision
**Konsep:** Modern Hybrid — Developer SaaS × Enterprise Data Platform
**Density:** Balanced
**Tema:** Dark-only

Dokumen ini adalah **single source of truth** untuk redesign UI DataFlow. Implementasi berikutnya harus mengikuti token, prinsip, dan aturan penggunaan di dokumen ini tanpa mengubah API, backend, database, RBAC, atau business logic.

> **Status Phase 2:** token Quiet Precision pada bagian 2.1 dan elevation bagian 5 sudah diterapkan di `frontend/src/styles/index.css` serta `theme-color` di `frontend/index.html`. Application Shell sudah memakai token ini; redesign halaman Dashboard, Records, Users, dan Foundation belum dilakukan.
>
> **Status Phase 3:** komponen UI reusable di `frontend/src/components/ui/` sudah diselaraskan dengan Quiet Precision: `CardHeader`, varian `Badge` semantik termasuk `info`, role badge netral, gaya kontrol bersama untuk `Input`/`Select`, `Pagination` yang lebih jelas, state bersama (`EmptyState`, `ErrorState`, `Skeleton`), dan `TableShell` untuk wrapper tabel. Integrasi state hanya mengganti markup duplikat tanpa mengubah logika atau struktur halaman; redesign halaman Dashboard, Records, Users, dan Foundation tetap belum dilakukan.
>
> **Status Phase 4.1:** redesign visual Dashboard selesai dengan Quiet Precision: PageHeader ringkas tanpa eyebrow/metadata cache, kartu ringkasan dengan angka `tabular-nums`, distribusi status/kategori tanpa gradient atau glow, grid distribusi seimbang, recent records memakai `CardHeader`/`TableShell`, serta state `Skeleton`/`ErrorState`/`EmptyState` bersama. Alur data, API, cache, routing, dan halaman Records/Users/Foundation/Login/Register tidak berubah.
>
> **Status Phase 4.2:** redesign visual Records selesai dengan Quiet Precision: PageHeader ringkas, panel filter yang lebih terstruktur, tabel desktop dengan `TableShell` minimum width lebih ringkas (`40rem`) serta kartu mobile di bawah `md`, dan pagination khusus Records (`Pertama`, `Sebelumnya`, input nomor halaman, `Berikutnya`, `Terakhir`) dengan stack cursor halaman yang pernah dikunjungi. API cursor hanya mendukung maju/mundur; total halaman baru diketahui setelah halaman terakhir tercapai sehingga `Terakhir`, lompatan ke halaman yang belum dikunjungi, dan total awal tidak dipalsukan. Filter, search, sort, query key, cache, routing, RBAC, dan halaman lain tidak berubah.
>
> **Status Phase 4.2.1 (Integrasi Count):** halaman Records memanggil `GET /api/v1/records/count` secara otomatis saat dibuka dan saat filter/search berubah; hasil count menghitung `totalPages` (`/ total`) dan mengaktifkan tombol `Terakhir` begitu total diketahui. Bila count gagal, tampilan tetap aman dengan `/ ?` dan `Terakhir` disabled; cache backend 5 menit per konteks filter dipertahankan. Navigasi keyset cursor tidak diubah.
>
> **Status Phase 4.3:** redesign visual Users Management selesai dengan Quiet Precision: PageHeader ringkas tanpa eyebrow, tabel desktop dengan `TableShell` minimum width `40rem` (turun dari `46rem`), header/kell padding lebih rapat (`px-2 py-2.5` / `xl:px-3.5 xl:py-3`), card mobile di bawah `md` dengan hover state, role badge netral/outline tanpa emerald, serta Card dan PageHeader konsisten dengan Dashboard dan Records. Mekanisme perubahan role, konfirmasi, validasi, loading, error, dan feedback tidak berubah.

---

## 1. Design Philosophy

**Quiet Precision** membuat antarmuka data yang tenang, presisi, dan terasa seperti alat kerja profesional.

Prinsip utama:

1. **Data lebih penting daripada dekorasi.** Hierarki dibangun lewat tipografi, spacing, border, dan permukaan — bukan glow atau gradient.
2. **Near-black netral, bukan berwarna.** Latar tidak boleh terasa navy atau hijau. Warna hanya hadir sebagai sinyal aksen dan status.
3. **Emerald bermakna.** `#34D399` dipakai untuk aksi utama, fokus, dan status sukses/aktif; bukan untuk dekorasi luas.
4. **Presisi lewat detail kecil.** Border 1px, radius konsisten, angka `tabular-nums`, dan state interaksi yang jelas.
5. **Kepadatan seimbang.** Cukup rapat untuk aplikasi data, tetapi tetap lapang dan mudah dipindai.
6. **Tenang dalam gerak.** Transisi singkat dan fungsional; hormati `prefers-reduced-motion`.
7. **Jelas untuk semua.** Kontras WCAG AA, fokus keyboard terlihat, label/error terhubung, dan status tidak hanya disampaikan lewat warna.

---

## 2. Color Palette dan Semantic Colors

### 2.1 Token warna target

| CSS variable | Nilai target | Tailwind token | Peran |
|---|---|---|---|
| `--df-background` | `#09090B` | `--color-background` | Latar halaman/kanvas utama, near-black netral |
| `--df-surface` | `#111113` | `--color-surface` | Card, sidebar, header |
| `--df-surface-muted` | `#18181B` | `--color-surface-muted` | Latar sekunder, hover, track, input |
| `--df-surface-raised` | `#222226` | `--color-surface-raised` | Popover, dialog, elemen mengambang — **token baru** |
| `--df-border` | `#27272A` | `--color-border` | Border dekoratif, pemisah, card |
| `--df-border-strong` | `#3F3F46` | `--color-border-strong` | Border hover/aktif, pembatas yang perlu emphasis — **token baru** |
| `--df-control-border` | `#71717A` | `--color-control-border` | Border input, select, button outline, menu |
| `--df-foreground` | `#FAFAFA` | `--color-foreground` | Teks utama |
| `--df-muted` | `#A1A1AA` | `--color-muted` | Teks sekunder, metadata, placeholder |
| `--df-primary` | `#34D399` | `--color-primary` | Aksen utama, aksi utama, fokus |
| `--df-primary-hover` | `#6EE7B7` | `--color-primary-hover` | Hover aksi utama |
| `--df-primary-foreground` | `#041F17` | `--color-primary-foreground` | Teks/ikon di atas primary |
| `--df-secondary` | `#27272A` | `--color-secondary` | Aksi sekunder netral |
| `--df-secondary-hover` | `#3F3F46` | `--color-secondary-hover` | Hover aksi sekunder |
| `--df-secondary-foreground` | `#FAFAFA` | `--color-secondary-foreground` | Teks di atas secondary |
| `--df-success` | `#34D399` | `--color-success` | Status sukses/aktif |
| `--df-success-foreground` | `#041F17` | `--color-success-foreground` | Teks di atas success |
| `--df-warning` | `#FBBF24` | `--color-warning` | Peringatan/menunggu |
| `--df-warning-foreground` | `#451A03` | `--color-warning-foreground` | Teks di atas warning |
| `--df-danger` | `#FB7185` | `--color-danger` | Error, aksi destruktif |
| `--df-danger-foreground` | `#4C0519` | `--color-danger-foreground` | Teks di atas danger |
| `--df-info` | `#60A5FA` | `--color-info` | Informasi netral — **token baru** |
| `--df-info-foreground` | `#0B1B33` | `--color-info-foreground` | Teks di atas info — **token baru** |
| `--df-ring` | `#34D399` | `--color-ring` | Warna focus ring |

### 2.2 Kontras acuan

Dihitung dari nilai target:

| Pasangan | Kontras | Status |
|---|---:|---|
| `foreground` / `background` | 19.06:1 | AAA |
| `muted` / `background` | 7.76:1 | AAA |
| `muted` / `surface` | 7.36:1 | AAA |
| `primary` / `background` | 10.35:1 | AAA |
| `primary-foreground` / `primary` | 9.00:1 | AAA |
| `control-border` / `surface` | 3.90:1 | Memenuhi batas kontrol non-teks |
| `control-border` / `background` | 4.12:1 | Memenuhi batas kontrol non-teks |

`border` (`#27272A`) sengaja halus untuk pemisah visual dan bukan satu-satunya pembeda kontrol interaktif. Kontrol yang dapat dioperasikan wajib memakai `control-border`.

### 2.3 Aturan semantik

- **Primary/emerald:** aksi utama, tautan/aktif navigasi, focus ring, elemen data utama.
- **Success/emerald:** status record aktif/sukses. Boleh berbagi keluarga warna dengan primary, tetapi tidak untuk badge role.
- **Warning:** status menunggu/degraded.
- **Danger:** error dan aksi destruktif; tidak untuk dekorasi.
- **Info:** pesan informasional atau bantuan kontekstual.
- **Role pengguna:** gunakan gaya netral/outline atau badge netral, bukan `success`/`danger`, agar role tidak terbaca sebagai status kesehatan.
- **Larangan:** jangan memakai warna mentah di komponen; selalu pakai token semantik.

---

## 3. Typography Scale

Font keluarga mempertahankan stack system yang sudah ada demi performa dan tanpa dependency:

- Sans: `ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif`
- Mono: `ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace`

Skala target mempertahankan struktur Tailwind v4 yang ada:

| Utilitas | Ukuran / line-height | Penggunaan |
|---|---|---|
| `text-meta` | 12px / 16px | Metadata, badge, bantuan, table heading |
| `text-label` | 14px / 20px | Label, navigasi, tombol, tabel body |
| `text-body` | 15px / 24px | Teks isi standar |
| `text-body-lg` | 16px / 26px | Paragraf utama/deskripsi |
| `text-card-title` | 17px / 24px | Judul card |
| `text-section-title` | 20px / 28px (`lg`: 24px / 32px) | Judul seksi |
| `text-page-title` | 24px / 32px (`lg`: 30px / 36px) | Judul halaman |

Aturan:

- Heading memakai `font-semibold` dan `tracking-tight`.
- Eyebrow/section label memakai `text-meta`, uppercase, `font-semibold`, dan satu pola tracking yang konsisten (`tracking-[0.14em]` atau token tracking bila ditambahkan).
- Table header memakai `text-meta`, uppercase, `tracking-[0.08em]`, `text-muted`.
- Kode record memakai font mono; nominal, persentase, dan angka memakai `tabular-nums`.
- Jangan menambah ukuran font baru di luar skala ini tanpa memperbarui `DESIGN.md`.

---

## 4. Spacing dan Radius

### Spacing

- Skala dasar tetap `--spacing: 0.25rem` (4px).
- Container konten tetap `--container-content: 80rem`.
- Ritme yang dianjurkan:
  - Stack halaman: `24px` mobile, `32px` tablet/desktop.
  - Padding card: `20px` mobile, `24px` desktop.
  - Gap form: `16–20px`.
  - Gap inline/tombol: `8–12px`.
  - Gap grid data: `16px`.
- Gunakan `min-w-0` pada elemen flex/grid yang memuat teks panjang agar tidak overflow.

### Radius

| Token | Nilai | Penggunaan |
|---|---|---|
| `rounded-md` (`--radius-md`) | 8px | Kontrol kecil, chip, elemen dalam tabel |
| `rounded-lg` (`--radius-lg`) | 12px | Tombol, input, select, item daftar, navigasi |
| `rounded-xl` (`--radius-xl`) | 16px | Card dan panel |
| `rounded-full` | pill | Badge, avatar, progress track |

---

## 5. Border dan Elevation

### Border

- Gunakan border `1px` sebagai pembentuk struktur utama.
- `border-border` untuk pemisah/card yang tenang.
- `border-border-strong` untuk hover/aktif atau panel yang perlu emphasis.
- `border-control-border` untuk input, select, button outline, dan kontrol menu.
- Hindari border tebal atau bayangan berwarna sebagai pengganti hierarki.

### Elevation

Target shadow minimal:

| Token | Nilai target | Penggunaan |
|---|---|---|
| `--df-shadow-card` / `shadow-card` | `0 1px 2px rgb(0 0 0 / 0.35)` | Card, panel dasar |
| `--df-shadow-raised` / `shadow-raised` | `0 12px 32px rgb(0 0 0 / 0.45)` | Dialog, popover, dropdown — **token baru** |

Aturan:

- Jangan memakai glow, blur dekoratif, atau shadow berwarna emerald.
- Card mengandalkan surface + border 1px; shadow hanya memperkuat pemisahan halus.
- Elevation perlu dibatasi pada skala di atas.

---

## 6. Motion dan Focus States

### Motion

- Transisi standar: warna, background, border, opacity, dan shadow selama `120–180ms`.
- Tidak ada animasi dekoratif, bounce, parallax, atau glow pulse.
- State loading memakai skeleton halus dan spinner sederhana.
- Semua animasi dan transition wajib dinonaktifkan/dipersingkat oleh `prefers-reduced-motion: reduce` (sudah didukung global di `index.css`).
- `scroll-behavior: smooth` dinonaktifkan pada reduced motion.

### Focus

- Focus visible memakai `outline: 2px solid var(--df-ring)` dengan `outline-offset: 2px` melalui utilitas `focus-ring`.
- Focus ring tidak boleh dihapus tanpa pengganti yang sama jelas.
- Semua elemen interaktif — link, button, input, select, summary, tabel scrollable — wajib memiliki focus state.
- Skip link wajib mempertahankan gaya fokus yang jelas saat muncul.

---

## 7. Component Design Principles

### Button

- Varian: `primary`, `secondary`, `outline`, `ghost`, `danger`.
- Primary memakai emerald; jangan lebih dari satu aksi primary dominan dalam satu area.
- Ukuran `sm` 32px, `md` 40px, `lg` 44px.
- Gunakan `buttonClassName` untuk tautan bergaya tombol.
- Hover mengubah warna/background; focus memakai `focus-ring`; disabled memakai opacity dan cursor not-allowed.

### Input dan Select

- Selalu punya label eksplisit; `hideLabel` hanya untuk konteks yang labelnya tetap tersedia bagi screen reader.
- Hint dan error dihubungkan lewat `aria-describedby`; error memakai `aria-invalid`.
- Border kontrol memakai `control-border`, background input `background`/`surface-muted`, radius `lg`.
- Validasi form harus memindahkan fokus ke field invalid pertama atau error summary.

### Card

- Menggunakan `bg-surface`, `border-border`, `rounded-xl`, dan `shadow-card`.
- Header card memisahkan judul, deskripsi, dan aksi secara konsisten.
- Card tidak boleh bersaing dengan data utama melalui dekorasi berlebih.

### Badge

- Badge status memakai varian semantik yang sesuai (`success`, `warning`, `danger`, `primary`, `neutral`).
- Dot hanya untuk penegas status; teks tetap menjadi pembawa makna utama.
- Role pengguna memakai gaya netral/outline.

### Data Tables

- Gunakan tabel semantik pada layar yang cukup lebar dan kartu pada layar sempit.
- `caption`/label aksesibel, `scope="col"`, dan wrapper scroll yang focusable wajib dipertahankan.
- Nominal rata kanan dan `tabular-nums`.
- Header tabel memakai surface muted dan border bawah.
- Hindari horizontal scroll pada lebar tablet/laptop kecil; gunakan breakpoint/container query yang berbasis ruang konten.

### Feedback dan State

- Setiap halaman data memiliki state: loading skeleton, error dengan retry, empty state, dan no-results dengan reset filter.
- Error memakai `FormAlert`/`role="alert"`; status sukses memakai `role="status"`.
- Aksi destruktif atau self-demotion wajib memakai dialog konfirmasi yang dapat diakses, bukan `window.confirm`.
- Feedback aksi harus tampil dekat aksi terkait atau di region `aria-live` yang terlihat.

### Navigation

- Sidebar/header memakai surface solid, border 1px, tanpa blur dekoratif berat.
- Navigasi aktif memakai aksen emerald yang terukur, bukan glow.
- Menu mobile mempertahankan `aria-expanded`, `aria-controls`, Escape, dan pengembalian fokus.

### Visual Effects

- Hilangkan radial gradient background, glow, blob blur, dan gradient dekoratif.
- Gradient hanya boleh dipakai untuk data visualization bila benar-benar membantu; utamakan warna solid/opacity.

---

## 8. Responsive Principles

Breakpoint mengikuti Tailwind yang ada:

| Rentang | Perilaku |
|---|---|
| `< 640px` (mobile) | Satu kolom; navigasi via panel disclosure; tabel menjadi kartu; padding horizontal 16px; target sentuh nyaman |
| `640–1023px` (tablet) | Grid dapat dua kolom; header/panel menu tetap; padding 24px |
| `≥ 1024px` (desktop) | Sidebar `17rem` tampil; konten maksimal `80rem`; padding 32px |

Aturan:

- Tidak boleh ada horizontal overflow halaman.
- Tabel dapat memiliki scroll internal hanya bila benar-benar diperlukan, dengan wrapper focusable; hindari scroll tabel pada lebar umum tablet/laptop.
- Gunakan `min-w-0`, `flex-wrap`, dan `truncate`/`break-words` secara tepat.
- Label dan tombol harus tetap terbaca saat zoom.

---

## 9. Do's and Don'ts

### Do's

- Gunakan token semantik (`bg-surface`, `text-muted`, `border-border`, dst.).
- Jaga latar netral near-black dan aksen emerald yang terbatas.
- Gunakan border 1px dan tipografi untuk hierarki.
- Pertahankan fokus keyboard, skip link, label, dan ARIA yang sudah ada.
- Gunakan `tabular-nums` untuk data angka.
- Uji ulang kontras, keyboard, dan responsiveness setelah perubahan.
- Perbarui `DESIGN.md` bila menambah/mengubah token.

### Don'ts

- Jangan memakai background navy/hijau atau gradient radial emerald.
- Jangan memakai glow, blur kaca dekoratif, atau shadow berwarna.
- Jangan memakai warna mentah di komponen.
- Jangan memakai emerald untuk role badge atau dekorasi luas.
- Jangan menghapus fitur, state, atau perilaku aksesibilitas yang sudah ada.
- Jangan menambah library UI/ikon/chart atau dependency baru.
- Jangan mengubah API, backend, database, RBAC, atau business logic.
- Jangan mengklaim token sudah diterapkan sebelum `index.css` benar-benar diperbarui dan diverifikasi.

---

## 10. Status Implementasi Token

Token Quiet Precision sudah aktif di `frontend/src/styles/index.css` pada Phase 2:

1. Token baru `--df-surface-raised`, `--df-border-strong`, `--df-info`, `--df-info-foreground`, dan `--df-shadow-raised` tersedia di `:root`.
2. Nilai token warna di `:root` sudah memakai palet Quiet Precision bagian 2.1.
3. Token dipetakan di `@theme inline`: `--color-surface-raised`, `--color-border-strong`, `--color-info`, `--color-info-foreground`, dan `--shadow-raised`.
4. `--df-shadow-card` dan `--df-shadow-raised` mengikuti bagian 5.
5. Radial gradient background dihapus; body memakai background solid `--df-background`.
6. `theme-color` di `frontend/index.html` sudah `#09090b`.
7. `docs/architecture.md` sudah disinkronkan untuk palet dan token.
8. `FoundationPage` belum diaudit ulang pada Phase 2; halaman tersebut tetap memakai token global, sedangkan redesign halaman dilakukan pada phase berikutnya.

Phase 3 menambahkan komponen bersama `CardHeader`, `EmptyState`, `ErrorState`, `Skeleton`, dan `TableShell` di `frontend/src/components/ui/`, serta `fieldStyles.ts` untuk kelas dasar `Input`/`Select`. `Badge` memiliki varian `info`, role pengguna selalu memakai badge netral, `Pagination` memakai penanda halaman aktif yang eksplisit, dan halaman data memakai komponen state bersama tanpa perubahan API, routing, RBAC, atau business logic.

Phase 4.1 menerapkan Quiet Precision pada Dashboard: PageHeader ringkas, kartu ringkasan dengan ikon tenang dan angka `tabular-nums`, distribusi status/kategori tanpa gradient/glow, grid distribusi dua kolom seimbang sejak `lg` (rasio 0.9/1.5 pada `xl`), recent records dengan `CardHeader`/`TableShell`, serta state bersama `Skeleton`/`ErrorState`/`EmptyState`. Tidak ada perubahan API, cache, data fetching, routing, RBAC, atau halaman lain.

Phase 4.2 menerapkan Quiet Precision pada Records: PageHeader ringkas, panel filter dengan hierarki input yang jelas, tabel desktop dengan header lebih rapat dan `TableShell` yang dapat memakai minimum width lebih kecil (`40rem` untuk Records), kartu mobile di bawah `md`, serta `RecordsPagination` khusus Records. Pagination mempertahankan seluruh halaman yang pernah dikunjungi dalam sesi (stack cursor) sehingga `Pertama`, `Sebelumnya`, `Berikutnya`, input nomor halaman, dan `Terakhir` hanya aktif sesuai data yang benar-benar tersedia; total halaman ditampilkan `?` sampai halaman terakhir diketahui. Tidak ada `OFFSET`, nomor halaman palsu, atau perubahan API/backend.
