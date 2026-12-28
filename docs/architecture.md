# Arsitektur DataFlow

Status: **backend Stage 1–5, frontend Stage 6–9, pengerasan Stage 11–13,
RBAC Stage 14, redesign dark-only dan dashboard Stage 15–15.1, serta backend
Direct Page Navigation Tahap 1–3 (dense page anchors + `GET
/api/v1/records?page=N` dan input direct page di frontend Records) sudah
diimplementasikan**. Deployment produksi native
(systemd/manual) masih tersisa. Detail keputusan MVP, skema database, indeks,
endpoint, dan RBAC ada di `docs/mvp-design.md`; detail anchor ada di
`docs/page-anchors.md`.

## 1. Tujuan dan Batasan

### Tujuan
- Mengelola dataset hingga **1,5 juta record**.
- Response API maksimal **3 detik** (target awal p95 < 3 detik di mesin lokal)
  untuk endpoint list utama pada dataset penuh.
- Sederhana, mudah dijalankan, dan cukup untuk persiapan tes PKL.

### Batasan Environment
- Linux Mint 22.3, AMD A4-9125 2 core, RAM ±3,2 GiB.
- Semua komponen berjalan **native tanpa Docker**.
- PostgreSQL 16 sudah terpasang dan berjalan sebagai service systemd.
- `k6` perlu dipasang terpisah sebelum tahap performance test.

### Non-Goals (untuk versi awal)
- Microservices, message queue, Redis, Elasticsearch.
- Realtime collaboration.
- Multi-tenant kompleks.
- Deployment cloud/Kubernetes.

## 2. Arsitektur High-Level

```text
+---------------------+        HTTP/JSON        +----------------------+
|  React + TS + Vite  |  ------------------->   |   Go + Gin API       |
|  (browser, SPA)     |  <-------------------   |   (single binary)    |
+---------------------+                         +----------+-----------+
                                                           |
                                                    pgxpool (pgx)
                                                           |
                                                +----------v-----------+
                                                |   PostgreSQL 16      |
                                                |   (127.0.0.1:5432)   |
                                                +----------------------+
```

- **Frontend** hanya berbicara dengan API lewat HTTP/JSON.
- **Backend** menangani auth, validasi, query, dan akses database.
- **PostgreSQL** menyimpan `users` dan `records` (tanpa tabel `datasets` di
  MVP).
- Produksi: build frontend menjadi file statis `dist/` dan **disajikan
  langsung oleh backend Go** (same-origin, satu proses native, tanpa CORS).
  Saat development, Vite dev server mem-proxy `/api` dan `/healthz` ke backend
  Go.

## 3. Komponen

### Frontend (React + TypeScript + Vite + Tailwind CSS)
- Fondasi Stage 6 sudah tersedia di `frontend/`: scaffold React + TS + Vite +
  Tailwind CSS, routing dasar React Router, layout, halaman foundation dan
  404, API client Axios, serta TanStack Query untuk health check `/healthz`.
- Stage 7 menambahkan design system dan layout responsif tanpa dependency
  baru (lihat bagian Design System di bawah).
- Stage 8 menambahkan autentikasi frontend: halaman `/login` dan `/register`,
  protected route `/app`, manajemen sesi terpusat, logout, dan penanganan 401
  (lihat bagian Autentikasi Frontend).
- Stage 9 mengganti halaman `/app` menjadi halaman **Records** yang
  terintegrasi `GET /api/v1/records` lewat `apiClient` dan TanStack Query
  (lihat bagian Records UI & Integrasi Data). Sejak Stage 15, Records berada di
  `/records` dan `/app` menjadi **Dashboard**.
- Stage 14 menambahkan RBAC: role pengguna (`admin`, `operator`, `viewer`),
  navigasi/route role-aware, badge role di panel akun, dan halaman
  **Manajemen Pengguna** `/users` khusus admin (lihat bagian RBAC & Manajemen
  Pengguna).
- Stage 15 menjadikan UI **dark-only** (toggle tema dan skrip pre-paint
  dihapus), menambahkan overview **Dashboard** di `/app` berbasis
  `GET /api/v1/dashboard` dengan chart SVG/CSS tanpa library chart, serta
  memoles Records/Users dengan kartu mobile (`<768px`) dan tabel desktop
  (`≥768px`) (lihat bagian Stage 15). Stage 15.1 menambahkan timeout client
  dashboard 25 detik, single-flight cache yang menghormati cancellation,
  normalisasi slice, dan perbaikan kontras/test. Redesign **Quiet Precision**
  Phase 2 menerapkan token netral near-black dan application shell solid-border
  tanpa blur/glow dekoratif (lihat `DESIGN.md`).
- Development: Vite mem-proxy `/api` dan `/healthz` ke backend Go. Target
  proxy diatur lewat `DEV_PROXY_TARGET` (default `http://127.0.0.1:8080`).
- `VITE_API_BASE_URL` opsional berisi **origin** backend (skema + host + port,
  bukan path `/api/v1`); nilai kosong berarti same-origin.
- Tabel `records` memakai pencarian kode/nama, filter kategori/status, sorting
  `created_at`/`amount` (`asc`/`desc`), dan pagination keyset server-side
  (`Pertama`, `Sebelumnya`, input nomor halaman, `Berikutnya`, `Terakhir`)
  tanpa `OFFSET`. Total halaman dihitung dari `GET /api/v1/records/count`
  (cache in-memory 5 menit per konteks filter); `Terakhir` langsung membuka
  halaman terakhir memakai reverse keyset tanpa cursor dengan
  `limit = count % limit` (atau `limit` bila habis dibagi), lalu
  `Sebelumnya` memakai `prev_cursor` mode reverse. Virtualisasi baris ditunda
  sampai DOM terbukti berat. Backend sudah mendukung direct page
  `GET /api/v1/records?page=N` (Tahap 2), tetapi frontend Tahap 2 belum
  mengubah navigasi halaman dan tetap memakai alur cursor/reverse di atas.
- Token JWT disimpan di `sessionStorage` key `dataflow-auth-token`. Password
  dan secret tidak disimpan di storage frontend. Risiko XSS dicatat; jangan
  merender HTML dari input pengguna.

#### Design System & Fondasi Responsif (Stage 7)

Sumber utama token: `frontend/src/styles/index.css` (Tailwind CSS v4
`@theme` + CSS variables `--df-*`). Sejak Stage 15 frontend **dark-only**:
`:root` menetapkan `color-scheme: dark` dan satu palet gelap; tidak ada class
`.dark`, custom variant `dark:`, toggle tema, atau preferensi tema di storage.
Komponen memakai token semantik, bukan palet mentah.

**Token warna semantik (dark-only)**

| Token | Nilai | Peran |
|-------|-------|-------|
| `background` | `#09090b` | Latar halaman near-black netral |
| `surface` | `#111113` | Card, sidebar, header |
| `surface-muted` | `#18181b` | Latar sekunder, hover, item nonaktif |
| `surface-raised` | `#222226` | Popover, dialog, elemen mengambang |
| `border` | `#27272a` | Garis pemisah, border card/badge dekoratif |
| `border-strong` | `#3f3f46` | Hover/aktif, pembatas yang perlu emphasis |
| `control-border` | `#71717a` | Border input, button outline, tombol menu (kontras ≥3:1) |
| `foreground` | `#fafafa` | Teks utama |
| `muted` | `#a1a1aa` | Teks sekunder/metadata, placeholder |
| `primary` | `#34d399` | Aksi utama, tautan aktif |
| `secondary` | `#27272a` | Aksi sekunder netral |
| `success` | `#34d399` | Status sehat/berhasil |
| `warning` | `#fbbf24` | Status degraded/peringatan |
| `danger` | `#fb7185` | Error, aksi destruktif |
| `info` | `#60a5fa` | Informasi netral |
| `ring` | `#34d399` | Focus ring |

Token turunan: `primary-hover`, `primary-foreground`, `secondary-hover`,
`secondary-foreground`, `info-foreground`, dan pasangan `*-foreground` untuk
success/warning/danger. Kontras pasangan teks/latar dijaga untuk keterbacaan
pada palet gelap: `foreground`/`muted`/`primary`/`warning`/`danger` terhadap
`surface` berada di atas WCAG AA (4.5:1), `control-border` terhadap `surface`
≥3:1, dan `primary-foreground` terhadap `primary` 9:1. `body` memakai latar
near-black solid `#09090b` tanpa gradien; `::selection` memakai aksen primary
transparan. Elevasi memakai `shadow-card` (`0 1px 2px rgb(0 0 0 / 0.35)`) dan
`shadow-raised` (`0 12px 32px rgb(0 0 0 / 0.45)`), tanpa glow atau shadow
berwarna.

**Tipografi dan spacing**

| Utilitas | Ukuran / line-height | Penggunaan |
|-----------|----------------------|------------|
| `text-meta` | 12px / 16px | Metadata, bantuan, badge |
| `text-label` | 14px / 20px | Label, navigasi, tombol |
| `text-body` | 15px / 24px | Teks isi standar |
| `text-body-lg` | 16px / 26px | Paragraf utama |
| `text-card-title` | 17px / 24px | Judul card |
| `text-section-title` | 20px / 28px (24px / 32px di `lg`) | Judul seksi |
| `text-page-title` | 24px / 32px (30px / 36px di `lg`) | Judul halaman |

Font sans memakai system UI stack (`--font-sans`), kode memakai monospace
system (`--font-mono`). Spacing memakai skala dasar 4px; lebar konten maksimal
`max-w-content` = 80rem. Radius yang dipakai: `md` 8px, `lg` 12px (tombol,
input, navigasi, item daftar), dan `xl` 16px (card/panel). Shadow semantik
`shadow-card` dan `shadow-raised`.
Focus memakai utilitas `focus-ring` (`:focus-visible`, outline 2px solid warna
`ring`, offset 2px). Skip link memakai utilitas `skip-link` yang mempertahankan
padding saat fokus. Animasi dan smooth scroll dinonaktifkan saat
`prefers-reduced-motion: reduce`.

**Breakpoint dan layout**

| Rentang | Layout |
|---------|--------|
| Mobile `<640px` | Header dengan brand, badge sesi, dan tombol menu; panel navigasi disclosure di bawah header; konten 1 kolom, padding 16px; judul halaman 24px |
| Tablet `640–1023px` | Header dan panel menu yang sama; grid konten dapat 2 kolom; padding 24px; judul halaman 24px |
| Desktop `≥1024px` (`lg`) | Sidebar sticky 17rem tampil permanen, tombol menu disembunyikan; konten maksimal 80rem, padding 32px; judul halaman 30px dan section title 24px |

Shell layout ada di `frontend/src/layouts/RootLayout.tsx`, berisi skip link
ke `#main-content` (dengan `scroll-mt-20` agar target tidak tertutup header
sticky), sidebar desktop, header sticky, panel menu mobile/tablet, area
konten, dan footer. `AppNavigation` dipakai bersama oleh sidebar dan panel
mobile. Panel menu selalu dirender dengan atribut `hidden` saat tertutup
sehingga `aria-controls` pada tombol menu selalu menunjuk elemen yang ada;
tombol memakai `aria-expanded`. Menu menutup saat navigasi dipilih, saat
breakpoint mencapai desktop (`min-width: 1024px`), dengan Escape sambil
mengembalikan fokus ke tombol menu, dan saat klik di luar panel/tombol menu.
Sidebar dan header memakai surface solid dengan border 1px tanpa blur/glow
dekoratif. Elemen lebar seperti grid/kartu memakai `min-w-0`/`flex-wrap` untuk
mencegah horizontal overflow.

**Struktur komponen dasar**

- `components/ui/Button.tsx` + `buttonStyles.ts`: variant `primary`,
  `secondary`, `outline`, `ghost`, `danger`; ukuran `sm` (32px), `md` (40px),
  `lg` (44px); `buttonClassName` dipakai ulang untuk tautan bergaya tombol.
- `components/ui/Input.tsx` dan `Select.tsx`: berbagi kelas kontrol dari
  `fieldStyles.ts` (border `control-border`, background `background`, radius
  `lg`, focus ring, state disabled, dan error lewat `aria-invalid`); label
  eksplisit, hint/error terhubung lewat `aria-describedby`, `hideLabel` pada
  Select tetap menyediakan label screen reader.
- `components/ui/Card.tsx` dan `CardHeader.tsx`: container `div` dengan
  surface, border, radius, dan shadow card; dapat dirender sebagai `section`
  lewat prop `as="section"`; `CardHeader` menyeragamkan judul, deskripsi, dan
  slot aksi card.
- `components/ui/Badge.tsx`: variant `neutral`, `primary`, `success`,
  `warning`, `danger`, `info`, opsi dot status; role pengguna selalu memakai
  badge netral.
- `components/ui/PageHeader.tsx`: eyebrow, judul halaman, deskripsi, dan slot
  aksi.
- `components/ui/Pagination.tsx`: footer pagination bersama yang dipakai
  halaman pengguna (nomor halaman aktif dengan `aria-current="page"`, tombol
  Sebelumnya/Berikutnya, `nav` berlabel, status memuat halaman). Records
  memakai `components/records/RecordsPagination.tsx` khusus karena kebutuhan
  navigasi cursor yang lebih lengkap.
- `components/ui/EmptyState.tsx`, `ErrorState.tsx`, dan `Skeleton.tsx`: state
  bersama untuk empty/no-results, error + retry, dan placeholder loading;
  `ErrorState` memakai `FormAlert` dan `Skeleton` menghormati reduced motion
  global.
- `components/ui/TableShell.tsx`: wrapper tabel semantik dengan region
  focusable, label aksesibel, `overflow-x-auto`, dan `min-w-[46rem]` default
  yang dapat ditimpa lewat `minWidthClassName`. Tabel Records memakai minimum
  `40rem` agar seluruh kolom tetap terbaca pada desktop sempit; tabel pengguna
  memakai default `46rem`, sedangkan kartu mobile tetap menjadi fallback di
  bawah breakpoint `md`.
- `components/HealthStatusCard.tsx`: memakai Card (`as="section"`)/Badge/Button
  dan token; membedakan error jaringan ("Backend tidak terhubung") dari
  respons HTTP 503 backend hidup dengan database unavailable ("Degraded"),
  dengan teks netral tanpa alamat dev/proxy yang di-hardcode. Kontrak
  `/healthz` backend tidak berubah.
- `pages/NotFoundPage.tsx`: halaman 404 memakai skala `text-page-title` /
  `lg:text-page-title-lg` agar konsisten dengan judul halaman lain.
- `pages/FoundationPage.tsx`: galeri living style guide (tipografi, warna,
  badge, button, input, card, grid responsif, status health check). Bukan
  dashboard records; dapat diakses di `/foundation` (terproteksi) sebagai
  referensi pengujian dan tidak ditautkan dari navigasi utama.

**Keputusan UI/UX**

- Tidak menambah library UI, ikon, chart, atau tema; CSS variables Tailwind v4
  + React + SVG/CSS sudah cukup dan menjaga bundle tetap kecil.
- Dark-only: satu palet gelap tanpa percabangan tema atau skrip pre-paint;
  `index.html` hanya menetapkan `color-scheme: dark` dan `theme-color`.
- Navigasi mobile/tablet memakai disclosure panel sederhana (bukan overlay
  berat) yang tetap dapat diakses keyboard dan screen reader.
- Ikon memakai SVG inline ringan di komponen yang membutuhkan; tidak ada
  dependency ikon eksternal.
- Halaman foundation dibatasi sebagai demonstrasi komponen; fitur data
  berikutnya akan memakai komponen dan token yang sama (Stage 7 semula
  mendukung light/dark; Stage 15 menyederhanakannya menjadi dark-only).

#### Autentikasi Frontend (Stage 8)

**Kontrak API** (mengikuti implementasi backend tanpa perubahan):

| Aksi | Request | Respons sukses | Error relevan |
|---|---|---|---|
| Register | `POST /api/v1/auth/register` `{ email, password }` | `201 { data: { id, email, role, created_at } }` | `400 VALIDATION_ERROR`, `409 EMAIL_TAKEN` |
| Login | `POST /api/v1/auth/login` `{ email, password }` | `200 { data: { token, token_type: "Bearer", expires_at, user: { id, email, role } } }` | `400 VALIDATION_ERROR`, `401 INVALID_CREDENTIALS` |
| Profil sesi | `GET /api/v1/auth/me` + `Authorization: Bearer <token>` | `200 { data: { id, email, role, created_at } }` | `401 UNAUTHORIZED` |

- `services/auth.ts` memakai `apiClient` yang sama; tidak ada HTTP client
  kedua. `services/api.ts` memasang header `Authorization: Bearer <token>` dari
  `services/authSession.ts` pada setiap request.
- Response interceptor menormalkan error lewat `utils/apiError.ts` dan memicu
  `notifySessionExpired()` pada 401, kecuali request login (401 login adalah
  `INVALID_CREDENTIALS` dan cukup ditampilkan di form). Ini menangani token
  kedaluwarsa saat `/me` maupun request terproteksi berikutnya.
- `services/authSession.ts` menyimpan token di `sessionStorage`
  (`dataflow-auth-token`) dengan fallback memori tab bila storage diblokir.
  Tidak ada password atau data sensitif lain di storage.
- `context/AuthProvider.tsx` memegang status `checking | authenticated |
  unauthenticated`, `user`, dan aksi `login`, `register`, `logout` yang
  diekspos lewat `useAuth()`. Saat aplikasi dimuat dan token tersedia, satu
  query `/me` (`queryKey: ['auth', 'me']`, `enabled` hanya bila token ada,
  `retry: false`, `staleTime: Infinity`) memeriksa sesi. Login mengisi cache
  user langsung sehingga tidak memanggil `/me` tambahan; logout/401 menghapus
  token dan state auth.
- Route guard ada di `components/routing/RouteGuards.tsx`:
  - `/` → redirect ke `/app` (sudah login) atau `/login` (belum).
  - `/login` dan `/register` → `PublicOnlyRoute`; pengguna terautentikasi
    dialihkan ke `/app`.
  - `/app`, `/records`, dan `/foundation` → `ProtectedRoute`; pengguna belum
    login dialihkan ke `/login`.
  - `/users` → `RoleRoute allowedRoles={['admin']}` di dalam
    `ProtectedRoute`; non-admin dialihkan ke `/app` (otorisasi tetap
    ditegakkan backend).
  - Selama status `checking`, ditampilkan state "Memeriksa sesi..." sehingga
    tidak terjadi flicker atau infinite redirect.
- `layouts/AuthLayout.tsx` dipakai halaman login/register dan 404 (header brand
  + indikator "Akses aman", card terpusat `max-w-md`). `layouts/RootLayout.tsx`
  adalah shell area terproteksi: sidebar desktop, menu mobile/tablet yang tetap
  mendukung Escape/resize, panel akun berisi email, badge role, dan tombol
  Keluar. `AppNavigation` menampilkan tautan **Dashboard** dan **Records** untuk
  semua role, serta **Manajemen Pengguna** hanya untuk admin; galeri komponen
  tidak muncul di navigasi utama.
- `pages/LoginPage.tsx` dan `pages/RegisterPage.tsx` memakai `Card`, `Input`,
  `Button`, dan `FormAlert`. Validasi klien mencakup email (trim, lowercase,
  maks 254) dan password register 8–72 byte serta konfirmasi password; error
  dari API ditampilkan jelas (`role="alert"`). Tombol submit dinonaktifkan dan
  handler menolak submit ganda selama request berlangsung (`aria-busy`).
  Register sukses mengarahkan ke `/login` dengan email terisi dan pesan sukses.
- `pages/AppHomePage.tsx` sempat menjadi halaman sementara `/app` pada Stage 8
  dan dihapus pada Stage 9 ketika `/app` menjadi halaman Records.

#### Records UI & Integrasi Data (Stage 9)

**Kontrak API yang dipakai** (`GET /api/v1/records`, Bearer token):

| Aspek | Implementasi frontend |
|---|---|
| Parameter | `limit=20` (batas server 1–100; halaman terakhir memakai sisa `count % limit` atau `limit`), `cursor` hanya bila ada, `page` hanya untuk direct page pada scope default tanpa `cursor`, `direction=forward|reverse` (`reverse` tanpa cursor untuk `Terakhir`), `category`/`status` whitelist, `q` hanya bila valid, `sort=created_at|amount`, `order=asc|desc` |
| Response | `data: RecordItem[]` (id, code, name, category, status, amount string, created_at) dan `page: { limit, has_more_forward, has_more_reverse, next_cursor, prev_cursor }` |
| Count | `GET /api/v1/records/count?category=&status=&q=` mengembalikan `{ count }`; filter/search sama dengan list, cache in-memory per konteks filter TTL 5 menit, single-flight, stale-while-revalidate, timeout handler 10 detik |
| Service | `services/records.ts` memanggil `apiClient.get('/api/v1/records', { params, signal })` dan `fetchRecordsCount` ke `/api/v1/records/count`; tidak ada HTTP client kedua dan `AbortSignal` dari TanStack Query diteruskan ke Axios |
| Query | `hooks/useRecords.ts` memakai key `['records', limit, cursor, page, direction, category, status, q, sort, order]` untuk list (descriptor direct page dan cursor dibedakan oleh slot `page`/`cursor`) dan `['records', 'count', category, status, q]` untuk count, `retry: false`; cache memakai `staleTime` global 30 detik sehingga halaman yang baru dikunjungi dapat ditampilkan ulang tanpa request berulang, sedangkan direct page selalu meminta data segar |
| Tanpa data lama | Tidak memakai `placeholderData`; saat query key baru belum ada di cache, tabel diganti skeleton 6 baris sehingga data filter lama tidak tampil seolah hasil query baru. Perubahan key membatalkan request lama; race condition diuji dengan dua perubahan filter beruntun |
| Tanpa OFFSET | Tidak pernah mengirim `offset` atau mengambil seluruh data; total record hanya diambil lewat endpoint count yang di-cache dan dihitung menjadi `totalPages = max(1, ceil(count / limit))`; bila count gagal, total tetap `null` (`/ ?`) dan `Terakhir` disabled. Halaman terakhir diambil dengan `direction=reverse` tanpa cursor dan `limit = count % limit` (atau `limit` jika habis dibagi), sehingga urutan data tetap mengikuti `sort`/`order` aktif |

**State dan komponen:**

- `pages/RecordsPage.tsx`: state search input, debounced search, kategori,
  status, sort, order, serta state pagination `{ filterKey, pages,
  pageNumber, totalPages }` di memori. `filterKey` merangkum query aktif;
  descriptor halaman hanya dipakai bila konteksnya cocok. Setiap entri
  `pages[n]` menyimpan `{ direction, cursor?, page?, limit }`; descriptor
  direct page memakai `page` tanpa `cursor`, sedangkan halaman cursor memakai
  `next_cursor`/`prev_cursor`. **Berikutnya** menyimpan `next_cursor` dengan
  mode forward; **Terakhir** langsung menyimpan descriptor halaman terakhir
  `{ direction: 'reverse', limit: lastPageSize }` tanpa cursor lalu berpindah
  ke `totalPages`; **Sebelumnya** memakai descriptor tersimpan atau
  `prev_cursor` dari respons aktif dengan mode reverse sehingga halaman
  sebelum halaman terakhir dapat dituju tanpa melewati halaman satu per satu;
  **Pertama** kembali ke descriptor halaman pertama. Input nomor halaman
  (Tahap 3) aktif hanya untuk konteks default `limit=20`, `sort=created_at`,
  `order=desc`, tanpa filter/search; Enter mengirim `page=N` tanpa cursor
  untuk `N >= 2`, halaman 1 memakai keyset normal, dan setelah direct page
  `Berikutnya`/`Sebelumnya` memakai cursor respons. Di luar scope input
  disabled dan tidak mengirim request `page`. Handler filter/status/sort/order
  dan timer debounce search mereset pagination dan draft ke halaman pertama,
  membatalkan request direct page yang masih berjalan, serta mengabaikan hasil
  basi lewat loader dengan `AbortController` dan ID request. Hook count berjalan
  otomatis saat `/records` dibuka dan setiap filter/search berubah (konsisten
  dengan debounce 350 ms); `totalPages` dihitung dari `count` dan
  dipertahankan selama konteks filter sama. Bila count belum/tidak tersedia,
  fallback memakai halaman terakhir yang tercapai (`has_more_forward=false`)
  atau `null` (`/ ?`) sehingga kontrol tidak mengarang total. Validasi input:
  bilangan bulat positif 1..total, total belum tersedia ditolak, request
  berjalan dinonaktifkan agar tidak dobel, error ditampilkan inline lewat
  `role="alert"`, input sinkron ke halaman baru setelah sukses dan kembali ke
  halaman aktif terakhir setelah gagal. `Berikutnya` dinonaktifkan saat
  `has_more_forward=false` atau sudah berada di halaman terakhir.
- `components/records/RecordsPagination.tsx`: footer pagination khusus Records
  dengan urutan `Pertama | Sebelumnya | Halaman [input] dari total | Berikutnya |
  Terakhir` (tanpa tombol Go/Apply). Enter mengirim form, Escape mereset
  draft/error ke halaman aktif, perubahan filter mereset komponen lewat
  `filterKey`; input menampilkan halaman target saat request berjalan lalu
  sinkron ke halaman baru setelah sukses atau kembali ke halaman aktif dengan
  error inline setelah gagal. Tombol pertama/sebelumnya disabled di halaman
  pertama (atau saat memuat), berikutnya disabled saat `has_more_forward=false`,
  terakhir disabled saat total belum diketahui atau halaman terakhir; input
  disabled saat request halaman berjalan atau di luar scope direct page. Saat
  `totalPages === null`, status menjelaskan bahwa total halaman belum diketahui
  dan `Terakhir` tetap disabled. Label tombol `Pertama` dan `Terakhir`
  disembunyikan pada lebar `lg` sampai sebelum `xl` agar navigasi tidak
  terpotong di desktop dengan sidebar.
- `components/records/RecordsFilterPanel.tsx`: input `type="search"` dengan
  hint dan feedback aturan API, debounce 350 ms, batas 3–100 karakter
  (`Array.from` menghitung rune/kode poin), serta select Kategori (8 nilai
  valid), Status (`active|inactive|pending`), Urutkan berdasarkan
  (`created_at|amount`), dan Arah urutan (`desc|asc`). `q` tidak dikirim saat
  kosong atau belum valid; status "Menerapkan pencarian..." tampil selama
  menunggu debounce, dan reset filter mengosongkan search/kategori/status
  tanpa mengubah sort/order.
- `components/records/RecordsTable.tsx`: menampilkan dua representasi data
  yang saling menggantikan: kartu daftar (`ul`) pada layar `<768px` dan tabel
  semantik pada `≥768px`. Tabel memakai caption `sr-only`, header
  `scope="col"`, kolom Kode (format `code` monospace), Nama, Kategori (label
  Indonesia), Status (`Badge` dengan warna/dot), Nominal (`Rp 1.234,56`,
  `tabular-nums`, rata kanan), dan Tanggal dibuat (`Intl.DateTimeFormat('id-ID')`
  di dalam `<time dateTime>`). Wrapper tabel memakai `TableShell` dengan
  `overflow-x-auto` internal, `role="region"`, `aria-label`, `tabIndex={0}`,
  dan `minWidthClassName="min-w-[40rem]"`; `RecordsTableSkeleton` memiliki
  varian kartu mobile dan tabel desktop dengan min-width yang sama.
- Info jumlah data: `Menampilkan N record di halaman X · masih ada data
  berikutnya|halaman terakhir` dengan `role="status"`/`aria-live="polite"`,
  serta state `Memuat data records...` / `Data records gagal dimuat`.
- State: skeleton 4 kartu mobile / 6 baris desktop (`role="status"`,
  `aria-busy="true"`), empty state dibedakan antara dataset kosong dan filter
  tanpa hasil (dengan tombol reset), error state menampilkan pesan API aman +
  tombol **Coba lagi** manual (`refetch`, tanpa retry otomatis).
- `components/ui/Select.tsx`: komponen select design-system dengan label,
  hint/error, `aria-describedby`, dan focus ring yang sama dengan `Input`.
- `router.tsx`: `/records` memakai `RecordsPage` (sejak Stage 15; `/app`
  menjadi `DashboardPage`); `AppNavigation` menautkan **Dashboard**, **Records**,
  dan (khusus admin) **Manajemen Pengguna**; `FoundationPage` tetap di
  `/foundation` tanpa tautan navigasi.

#### RBAC & Manajemen Pengguna (Stage 14)

**Role dan matriks akses**

| Role | Records (`GET /api/v1/records`) | Manajemen pengguna (`/api/v1/users*`) |
|------|----------------------------------|----------------------------------------|
| `admin` | Boleh | Boleh (list + ubah role) |
| `operator` | Boleh | Ditolak `403 FORBIDDEN` |
| `viewer` | Boleh | Ditolak `403 FORBIDDEN` |

- Role disimpan di kolom `users.role` (migration `004_users_rbac.sql`) dengan
  CHECK `admin`/`operator`/`viewer`; user lama otomatis `viewer`.
- JWT tetap hanya membawa `sub` (user id). Middleware `requireAuth` memuat user
  dan role terbaru dari database pada setiap request terautentikasi, lalu
  `requireRole` memeriksa whitelist role. Promosi/demosi karena itu langsung
  berlaku tanpa menunggu token kedaluwarsa.
- Semua role terautentikasi boleh membaca records; belum ada endpoint tulis
  records sehingga `operator` dan `viewer` belum dibedakan pada data.

**Kontrak endpoint admin-only**

| Aksi | Request | Respons sukses | Error relevan |
|---|---|---|---|
| Daftar user | `GET /api/v1/users?limit=20&cursor=...` | `200 { data: [{ id, email, role, created_at }], page: { limit, has_more, next_cursor } }` | `400 VALIDATION_ERROR`, `401 UNAUTHORIZED`, `403 FORBIDDEN` |
| Ubah role | `PATCH /api/v1/users/:id/role` `{ "role": "operator" }` | `200 { data: { id, email, role, created_at } }` | `400 VALIDATION_ERROR`, `401 UNAUTHORIZED`, `403 FORBIDDEN`, `404 USER_NOT_FOUND`, `409 LAST_ADMIN` |

- `limit` user 1–100 (default 20), cursor keyset opaque base64url maksimum 128
  byte; tidak memakai `OFFSET`/`COUNT(*)` per request. Respons tidak pernah
  memuat `password_hash`.
- Ubah role dan pengecekan admin terakhir dijalankan dalam satu transaksi
  dengan `pg_advisory_xact_lock`, sehingga dua admin tidak dapat saling
  menurunkan secara bersamaan hingga admin tersisa nol.
- Bootstrap admin aman melalui `BOOTSTRAP_ADMIN_EMAIL` (opsional, tanpa akun
  atau password default): seluruh registrasi publik selalu `viewer`, termasuk
  saat email sama dengan `BOOTSTRAP_ADMIN_EMAIL` (pengetahuan email bukan bukti
  kepemilikan). Saat start API, `EnsureBootstrapAdmin` mempromosikan akun
  terdaftar dengan email tersebut menjadi admin hanya bila belum ada admin dan
  email sudah terdaftar; bila email belum terdaftar, bootstrap no-op dan tidak
  membuat akun. `cmd/api` mencatat log saat bootstrap diterapkan.

**Frontend**

- `types/api.ts` menambahkan `UserRole`, role pada `AuthUser`/login, serta tipe
  respons daftar/ubah user. `services/users.ts` memakai `apiClient` yang sama;
  `hooks/useUsers.ts` memakai query key `['users', limit, cursor]` dan mutation
  yang memperbarui cache `['auth', 'me']` bila user saat ini diubah lalu
  menginvalidasi daftar user.
- `pages/UsersPage.tsx` menampilkan data user dengan kartu mobile (`<768px`) dan
  tabel desktop (`≥768px`): Email (penanda "Anda"), Peran saat ini, Terdaftar,
  dan kontrol ubah role + tombol Simpan per baris; memakai stack cursor di
  memori untuk Sebelumnya/Berikutnya, skeleton, empty state, error + retry,
  feedback sukses/error, notice batasan Admin, serta komponen `Select` yang
  mendapat opsi `hideLabel` untuk label aksesibel `sr-only`.
- Setelah admin menurunkan role dirinya sendiri, dialog `window.confirm`
  menjelaskan pencabutan akses Admin; setelah dikonfirmasi cache auth
  diperbarui dan `RoleRoute`/navigasi langsung menyembunyikan halaman admin;
  backend juga sudah menolak request berikutnya. `AppNavigation` dan panel akun
  membaca role dari `useAuth()`.

#### Dashboard SaaS, Dark-only & Polish UI (Stage 15)

**Kontrak endpoint dashboard**

| Aksi | Request | Respons sukses | Error relevan |
|---|---|---|---|
| Ringkasan dashboard | `GET /api/v1/dashboard` + Bearer | `200 { data: { summary, categories, statuses, recent_records } }` | `401 UNAUTHORIZED`, `403 FORBIDDEN` (role tidak dikenal), `500 INTERNAL_ERROR` tanpa detail internal |

- Semua role terautentikasi (`admin`, `operator`, `viewer`) boleh membaca
  dashboard; otorisasi memakai `requireAuth` + `requireRole` yang sama dengan
  records. Tidak ada data sensitif/user di respons.
- `summary`: `{ total, active, inactive, pending }`. `categories`: 8 bucket
  tetap berurutan (`electronics`, `fashion`, `home`, `books`, `sports`, `toys`,
  `food`, `health`) berisi `{ category, count }`. `statuses`: 3 bucket tetap
  (`active`, `inactive`, `pending`) berisi `{ status, count }`. `recent_records`:
  maksimal 5 record dengan bentuk `RecordItem` yang sama dengan list records.
- Bucket dengan count 0 tetap dikembalikan agar chart dan daftar stabil.

**Agregasi dan performa**

- Summary + distribusi dihitung dengan satu query parameterized
  `SELECT category, status, count(*) FROM records GROUP BY category, status`
  (20 baris hasil) lalu diagregasi di Go menjadi 8 kategori + 3 status.
- Hasil agregat di-cache in-memory per proses selama 5 menit
  (`dashboardCacheTTL`) dengan single-flight dependency-free (mutex hanya
  melindungi state cache/flight, query dijalankan di luar lock). Request
  bersamaan berbagi satu flight; waiter menunggu channel hasil sambil
  menghormati `ctx.Done()`, memeriksa ulang cache setelah bangun, dan tidak
  memakai ulang hasil gagal/dibatalkan. Hasil sukses di-cache sebagai salinan
  defensif; query gagal atau context selesai tidak mengisi cache. Tidak ada
  Redis/worker/materialized view/tabel baru.
- Setelah TTL kedaluwarsa, permintaan pertama memicu flight refresh dan
  menunggu hasil baru. Request bersamaan yang datang selama flight aktif dan
  sudah memiliki hasil sukses terakhir segera menerima salinan statistik lama
  (stale-while-revalidate) alih-alih menunggu query penuh. Ini berarti
  statistik yang dikembalikan dapat sedikit tertinggal sampai refresh selesai,
  tetapi request tidak menumpuk di belakang agregasi dan tetap menghormati
  cancellation/deadline.
- Saat API start, `cmd/api` menjalankan prewarm `Dashboard` di background
  dengan context timeout 20 detik. Prewarm tidak memblokir startup; shutdown
  memakai `sync.WaitGroup` untuk menunggu goroutine prewarm selesai sebelum
  `pool.Close()`. Kegagalan prewarm hanya dicatat di log.
- `recent_records` selalu dibaca live dari database lewat `Service.List`
  (`ORDER BY created_at DESC, id DESC LIMIT 5`) sehingga memakai indeks
  `records_created_at_id_idx`; tidak ikut di-cache.
- Handler memakai timeout 15 detik (`dashboardQueryTimeout`) karena agregasi
  pertama saat cache disk dingin bisa lama; handler records tetap 3 detik.
  Client dashboard memberi timeout per-request 25 detik
  (`DASHBOARD_TIMEOUT_MS`) tanpa menaikkan timeout global `apiClient` 10 detik.
  HTTP server memakai `WriteTimeout` 20 detik, lebih besar dari timeout handler
  dashboard 15 detik agar respons error JSON tetap sempat ditulis dan tetap di
  bawah timeout client 25 detik. Error timeout (`ECONNABORTED`/`ETIMEDOUT`) dan pembatalan
  (`ERR_CANCELED`) dinormalisasi menjadi kode `TIMEOUT`/`CANCELED`.
- Bukti ukur read-only pada `dataflow_benchmark` (1.500.000 record,
  `EXPLAIN (ANALYZE, BUFFERS, TIMING)`):
  - Agregasi `GROUP BY category, status`: Parallel Seq Scan + HashAggregate,
    cache disk hangat **2.968 ms**; kondisi cache disk dingin **8.973 ms**
    (18.963 buffer read). Rencana alternatif index-only scan dengan
    `enable_seqscan=off` justru **8.464 ms** (CPU acak lebih tinggi), sehingga
    rencana seq scan dipertahankan. Pada hardware pengujian, agregasi
    dashboard cold secara umum dapat memakan sekitar **9–15 detik**;
    prewarm startup dan cache mengurangi biaya request berulang.
  - Query 5 record terbaru: Index Scan `records_created_at_id_idx`,
    **0.340 ms** (8 buffer hit).
  - Konsekuensi: request pertama setelah proses start/cache kedaluwarsa dapat
    memakan beberapa detik; request berikutnya dalam jendela TTL hanya membaca
    cache + query recent yang sub-milidetik. Target list records ≤3 detik tidak
    berubah dan tidak diukur ulang di sini.

**Frontend**

- `services/dashboard.ts` memanggil `apiClient.get('/api/v1/dashboard')` dengan
  timeout 25 detik dan mengembalikan `response.data.data`;
  `hooks/useDashboard.ts` memakai query key `['dashboard']`, meneruskan
  `AbortSignal`, `retry: false`. Tidak ada polling atau state manager tambahan.
- `pages/DashboardPage.tsx` menampilkan PageHeader ringkas (tanpa eyebrow/badge
  cache) dengan tautan ke `/records`, empat kartu ringkasan
  (Total/Aktif/Nonaktif/Menunggu dengan persentase dan `tabular-nums`), grid
  distribusi dua kolom sejak `lg` (rasio 0.9/1.5 pada `xl`),
  `StatusDistributionCard` (donut SVG dengan `role="img"` dan label
  aksesibel), `CategoryDistributionCard` (bar CSS solid dengan lebar
  proporsional), dan kartu "Record terbaru" dengan `CardHeader` +
  `RecordsTable` (5 record, selalu live). Tersedia skeleton, error + retry
  manual, dan empty state memakai komponen state bersama; angka dan
  persentase diformat `id-ID` lewat `utils/dashboard.ts`.
- Records dan Users memakai kartu mobile di `<768px` (bukan tabel yang
  diperkecil) dan tabel desktop di `≥768px`; tabel desktop tetap memiliki
  wrapper scroll internal yang focusable untuk layar sempit di atas breakpoint.
- RootLayout/AuthLayout tidak lagi memiliki ThemeToggle; `ThemeToggle.tsx`,
  `useTheme.ts`, `dataflow-theme`, `.dark`, dan skrip tema di `index.html`
  dihapus. Navigasi role-aware: Dashboard + Records untuk semua role,
  Manajemen Pengguna khusus admin.
- Verifikasi browser headless Firefox pada viewport 640/768/1024/1440 px dan
  simulasi viewport 375 CSS px (iframe 375×812; Firefox headless di mesin ini
  membatasi lebar jendela native minimum 500 px): login/register, dashboard,
  records (termasuk pagination halaman 2 dan kembali), users, menu mobile,
  role-aware redirect viewer, serta konfirmasi self-demotion. Semua halaman
  tanpa horizontal overflow, chart tampil dan resize, tabel/kartu berganti
  sesuai breakpoint, dan label select aksesibel.

### Backend (Go + Gin + pgx)
- Backend Stage 1–5 sudah berjalan: entrypoint `cmd/api`, migrasi
  `cmd/migrate`, generator `cmd/seed`, autentikasi JWT, dan API records.
- Stage 14 menambahkan layanan role/otorisasi: `internal/auth/role.go`
  (whitelist role + `ErrInvalidRole`/`ErrLastAdmin`),
  `internal/httpapi/users.go` (handler list/ubah role + validasi cursor user),
  dan middleware `requireRole` di `internal/httpapi/middleware.go`.
- Stage 15 menambahkan `internal/records/dashboard.go` (tipe hasil, agregasi
  `buildDashboardStats`, cache TTL 5 menit dengan single-flight, query agregat
  + recent) dan `internal/httpapi/dashboard.go` (handler `/api/v1/dashboard`
  dengan timeout 15 detik, normalisasi slice `[]`, dan error JSON aman), tanpa
  migrasi/index/tabel baru. Test mencakup cache/TTL, kegagalan query,
  single-flight konkuren, pembatalan/deadline waiter, pembatalan/timeout
  query, deadline/cancellation handler, dan normalisasi slice.
- Struktur ringan: `cmd/api` untuk entrypoint, `internal/` untuk handler,
  service, repository, middleware, config.
- Satu proses API. Tanpa worker terpisah; generator data dijalankan sebagai
  command offline `cmd/seed`. Satu-satunya pekerjaan background adalah prewarm
  cache dashboard saat startup (timeout 20 detik, ditunggu WaitGroup saat
  shutdown sebelum pool ditutup).
- Middleware dasar: recovery, logging, autentikasi JWT yang memuat user/role
  dari DB, otorisasi role, rate limiting auth, security headers, dan body
  limit. CORS tidak diperlukan karena dev memakai proxy Vite (`/api`,
  `/healthz`) dan produksi same-origin.
- Handler tipis: parsing/validasi input → service → repository → response JSON.
- HTTP server memakai `ReadHeaderTimeout` 5 detik, `ReadTimeout` 10 detik,
  `WriteTimeout` 20 detik, dan `IdleTimeout` 60 detik.
- Menyajikan file statis frontend hasil build pada mode produksi.

### Database (PostgreSQL 16 + pgx)
- Akses memakai `pgxpool` dengan `MaxConns=5` (dibatasi maksimal 5),
  `MinConns=1` agar RAM tetap aman.
- Skema MVP (DDL lengkap di `docs/mvp-design.md`):
  - `users`: `id`, `email` (unik, lowercase), `password_hash`, `role`
    (`admin`/`operator`/`viewer`, default `viewer`, CHECK valid),
    `created_at`.
  - `records`: `id`, `code` (unik), `name`, `category`, `status`,
    `amount NUMERIC(14,2)`, `created_at` — kolom tetap, bukan JSONB.
  - Tidak ada `datasets` dan tidak ada FK di MVP; `records` adalah dataset
    dummy bersama yang read-only.
- Migrasi berupa file SQL berurutan di `backend/migrations/`:
  - `001_init.sql`: ekstensi `pg_trgm`, tabel, constraint, index user.
  - `002_records_indexes.sql`: indeks `records` (code unik, komposit, GIN
    trigram). Seluruh migrasi diterapkan oleh `cmd/migrate`; `cmd/seed` tidak
    membuat indeks dan tidak menjalankan `VACUUM`.
  - `003_records_category_status_amount_index.sql`: indeks tambahan untuk
    filter `category` + `status` + sort `amount` (Stage 9.1).
  - `004_users_rbac.sql`: kolom `users.role` + constraint
    `users_role_valid` (Stage 14).
  - `005_page_anchors.sql`: tabel `page_anchor_generations` dan
    `page_anchors` untuk dense page anchors; dibangun oleh
    `cmd/anchor-builder` (Tahap 1) dan dibaca API direct page `page>=2`
    (Tahap 2).
- Indeks `records`: PK `id`, 1 unique btree `code`, **6 btree komposit**
  (`(created_at,id)`, `(amount,id)`, `(category,created_at,id)`,
  `(status,created_at,id)`, `(category,status,created_at,id)`,
  `(category,status,amount,id)`), dan 1 GIN trigram pada `name`.
  Indeks `(category,status,amount,id)` ditambahkan di Stage 9.1 untuk
  mendukung kombinasi filter `category` + `status` + sort `amount`
  (lihat `docs/mvp-design.md` dan `docs/roadmap.md`).

## 4. Alur Request Utama

Contoh: mengambil daftar record dengan pencarian, filter, dan sort.

1. Frontend mengirim
   `GET /api/v1/records?limit=20&cursor=...&q=...&category=...&status=...&sort=created_at&order=desc`
   dengan header `Authorization: Bearer <token>`.
2. Middleware JWT memvalidasi token (HS256, issuer, `exp`), memuat user dan
   role terbaru dari database berdasarkan `sub`, lalu menyimpan keduanya di
   context; `requireRole` memeriksa role sebelum handler dijalankan.
3. Handler memvalidasi parameter: `limit` 1–100, `q` 3–100 karakter, whitelist
   `category`/`status`/`sort`/`order`/`direction`, `page` opsional sebagai
   integer positif murni (tanpa `0`/negatif/desimal/non-numerik/kosong
   eksplisit/duplikat, tidak boleh bersama `cursor`), serta cursor versi 2
   (base64url, maks 512 byte, cocok dengan sort/order dan hash konteks
   `category`/`status`/`q`). `page` hanya valid untuk `limit=20`,
   `sort=created_at`, `order=desc`, arah `forward`, tanpa filter/search; di
   luar itu ditolak `400 VALIDATION_ERROR` tanpa fallback.
4. Repository menyusun query parameterized dari fragmen SQL konstan dan
   mengambil `limit + 1` baris dengan keyset predicate
   `(sort_col, id) < atau > (cursor_value, cursor_id)`; mode `direction=reverse`
   membaca dari ujung akhir urutan dengan predikat terbalik lalu baris dibalik
   agar tampilan tetap mengikuti `sort`/`order` forward. `Terakhir` memakai
   `direction=reverse` tanpa cursor dan `limit = count % limit` (atau `limit`).
   Untuk direct page, `page=1` memakai keyset normal; `page>=2` menjalankan
   satu query `SELECT` generation `active` + `LEFT JOIN page_anchors` (snapshot
   yang sama saat rebuild), memvalidasi konteks, `record_count`/`anchor_count`,
   batas total halaman, keberadaan anchor, dan `DecodeCursor` cursor v2, lalu
   memasukkan cursor anchor ke `Service.List`/query keyset yang sama. `page`
   yang melebihi total halaman menghasilkan `400 VALIDATION_ERROR`; generation
   tidak tersedia/anchor hilang/cursor rusak/metadata tidak konsisten
   menghasilkan `503` dengan kode `PAGE_GENERATION_UNAVAILABLE`,
   `PAGE_ANCHOR_NOT_FOUND`, `PAGE_ANCHOR_INVALID`, atau
   `PAGE_GENERATION_INVALID` tanpa detail internal. Tidak ada `OFFSET`,
   `ROW_NUMBER`, atau query pagination kedua.
5. Backend mengembalikan JSON `{ data, page: { limit, has_more_forward,
   has_more_reverse, next_cursor, prev_cursor } }`.
6. Frontend memanggil `GET /api/v1/records/count` dengan filter/search aktif
   (tanpa `limit`/`cursor`) untuk menghitung total halaman; backend menyajikan
   hasil dari cache 5 menit per konteks filter atau query count terparameter.
7. Setelah halaman terakhir dimuat, `Sebelumnya` mengirim `direction=reverse`
   dengan `cursor=prev_cursor` (dan filter/search/sort/order aktif) untuk
   mengambil halaman sebelumnya tanpa `OFFSET`.

## 5. Strategi Performa untuk 1,5 Juta Record

Prinsip: **jangan pernah memuat seluruh data ke memori** dan **jangan
melakukan pekerjaan yang tumbuh linear tanpa batas pada tiap request**.

- **Pagination keyset/cursor wajib**, tanpa `OFFSET`; urutan selalu memakai
  tiebreaker `id` agar stabil. `limit` default 20, maksimum 100. Direct page
  `page>=2` hanya mengganti titik awal dengan cursor anchor dari generation
  `active` (scope unfiltered default), bukan pagination kedua.
- **Indeks tepat guna** sesuai pola query (lihat daftar di bagian Database).
  Indeks komposit: kolom equality filter → kolom sort → `id`.
  Tambah/ubah indeks hanya berdasarkan `EXPLAIN (ANALYZE, BUFFERS)` dan k6.
- **List tanpa COUNT penuh per request.** Respons list memakai
  `has_more_forward`/`next_cursor`; total halaman diambil lewat endpoint
  terpisah `GET /api/v1/records/count` yang di-cache in-memory 5 menit per
  konteks filter (single-flight + stale-while-revalidate) dan memakai query
  `count(*)` parameterized dengan predikat yang sama seperti list.
- **Search kode exact atau nama**: `code = $q` (unique index
  `records_code_uidx`) **atau** `name ILIKE '%q%'` (min 3 karakter, GIN
  `gin_trgm_ops`); kedua cabang digabung dengan `UNION`, input di-escape dan
  dikirim sebagai parameter. Pada pengukuran lanjutan, search warm terukur
  sekitar 116 ms pada hardware uji; search dengan cache disk dingin sekitar 6,2
  detik (di luar target 3 detik).
- **Proyeksi kolom**: pilih kolom eksplisit, tanpa `SELECT *`.
- **Generator efisien**: command Go streaming, batch 5.000 baris via
  `pgx.CopyFrom`, commit per batch, tanpa menyimpan 1,5 juta baris di memori.
  `cmd/seed` memeriksa skema dan menolak tabel yang sudah berisi tanpa
  `--truncate --confirm-truncate`; `cmd/migrate` menerapkan seluruh migrasi
  termasuk indeks sebelum seed, dan `cmd/seed` tidak membuat indeks atau
  menjalankan `VACUUM`. Rancangan awal membuat indeks setelah bulk load;
  perilaku CLI aktual dijelaskan di `docs/mvp-design.md`.
- **Dense page anchors (Tahap 1–2).** `cmd/anchor-builder` membangun anchor
  halaman untuk scope unfiltered `limit=20`, `sort=created_at`, `order=desc`
  dengan keyset scan yang sama seperti list query, batch `CopyFrom`, dan satu
  generation `active` per konteks. Anchor halaman `N` menyimpan cursor v2
  record terakhir halaman `N-1`; halaman 1 tidak punya anchor. Build berjalan
  di luar request HTTP, gagal tidak mengganti generation aktif, dan rebuild
  membuat generation baru secara atomik. API `GET /api/v1/records?page=N`
  me-resolve anchor generation `active` dalam satu statement lalu memakai
  query keyset yang sama; lookup memakai PK `page_anchors_pkey` dan list
  memakai `records_created_at_id_idx`, tanpa `OFFSET`. Direct page hanya
  didukung untuk scope di atas; filter/sort lain tetap memakai cursor biasa.
  Detail operasional, validasi, error, konsistensi, test, dan hasil ukur ada
  di `docs/page-anchors.md`.
- **Payload dibatasi.** Maks 100 record per respons (kompresi ditunda sampai
  terukur perlu).
- **Pool database kecil** (`MaxConns=5`, maksimal 5) dan query memakai context
  timeout.
- **Frontend ringan.** Pagination server-side; virtualisasi ditunda.
- **Pengukuran wajib.** Validasi dengan `EXPLAIN ANALYZE` lalu k6 pada 1,5 juta
  record. Kombinasi `q`/filter dengan `sort=amount` telah diukur dengan
  `EXPLAIN (ANALYZE, BUFFERS)`; indeks komposit
  `(category, status, amount, id)` ditambahkan (migration `003`) berdasarkan
  hasil ukur, bukan asumsi.

## 6. Keamanan

- Password di-hash dengan bcrypt (password 8–72 byte).
- JWT HS256 ditandatangani dengan `JWT_SECRET` dari environment variable
  (minimal 32 byte); issuer dan masa berlaku (awal 1 jam) divalidasi eksplisit.
  Algoritma signing divalidasi secara eksklusif (`jwt.WithValidMethods`).
- Semua query parameterized; validasi seluruh input terhadap whitelist.
- Tidak ada secret di repository; sediakan `.env.example` tanpa nilai asli.
- Error internal tidak dibocorkan ke response; login gagal memakai pesan
  generik.
- Semua endpoint `/api/v1/records`, `/api/v1/dashboard`, `/api/v1/auth/me`,
  dan `/api/v1/users*` wajib Bearer token. `/api/v1/records` dan
  `/api/v1/dashboard` dapat diakses semua role terautentikasi
  (`admin`/`operator`/`viewer`); `/api/v1/users` dan
  `PATCH /api/v1/users/:id/role` hanya `admin` (`403 FORBIDDEN` untuk role
  lain, `401 UNAUTHORIZED` untuk token tidak valid/tanpa token).
- Otorisasi RBAC memakai role dari database yang dimuat ulang pada setiap
  request, bukan klaim role di JWT; token tetap hanya membawa `sub`. Demosi
  langsung berlaku pada request berikutnya.
- Admin terakhir tidak dapat diturunkan (`409 LAST_ADMIN`) melalui transaksi
  dengan advisory lock; bootstrap admin hanya lewat `BOOTSTRAP_ADMIN_EMAIL`
  saat start dan tidak pernah membuat akun/password default. Registrasi publik
  selalu `viewer`; promosi hanya untuk akun yang sudah terdaftar. Respons user
  tidak memuat `password_hash`.
- Tidak ada otorisasi per-kepemilikan karena `records` bersama di MVP.
- Frontend menyimpan JWT hanya di `sessionStorage` key `dataflow-auth-token`;
  logout dan respons 401 menghapus token serta state auth. Password tidak
  pernah disimpan di storage atau ditampilkan ulang.
- Rate limiting diterapkan pada endpoint autentikasi (`POST /api/v1/auth/register`,
  `POST /api/v1/auth/login`): 10 request per menit per IP, fixed-window
  in-memory (tidak menggunakan dependency eksternal). `GET /api/v1/auth/me`
  tidak terkena limiter ini agar cek sesi tidak dianggap percobaan login;
  frontend hanya membersihkan sesi pada respons `401`, bukan `429`/`500`.
- Respons endpoint sensitif (`/api/v1/auth/*`, `/api/v1/users*`) membawa
  `Cache-Control: no-store`; endpoint lain dan static frontend tidak diubah.
- Header keamanan HTTP diterapkan pada semua respons:
  `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`,
  `Content-Security-Policy` (default-src 'self', frame-ancestors 'none',
  dll.), dan `Referrer-Policy: strict-origin-when-cross-origin`.
  `X-XSS-Protection` tidak dikirim karena sudah deprecated.
- Body size request dibatasi 1 MiB pada semua endpoint untuk mencegah
  payload besar (DoS); handler JSON autentikasi menambahkan batas 4 KiB.
- Konfigurasi production gagal secara aman jika `APP_ENV=production` dan
  `JWT_SECRET` menggunakan nilai placeholder dari `.env.example`.
- Pada production, path `/api...` dan `/assets/*` yang tidak ditemukan
  mengembalikan JSON 404 (`NOT_FOUND`); path non-API non-asset fallback ke
  `index.html` untuk SPA. Path ber-extensi aset atau referensi `..` tidak
  disajikan sebagai halaman SPA. Development tidak memasang route static;
  Vite dev server yang menangani frontend.
- Static frontend hanya dipasang ketika `APP_ENV=production` dan
  `dist/index.html` serta `dist/assets` tersedia. Jika tidak, backend mencatat
  `DATAFLOW ERROR`, menonaktifkan static, dan mengembalikan JSON 404 untuk
  SPA/assets (bukan halaman kosong); API tetap berjalan. Directory listing
  dimatikan dan path traversal/`..` ditolak.

## 7. Deployment Native (Rencana)

- **Database:** PostgreSQL 16 dengan migrasi SQL `001_init.sql`,
  `002_records_indexes.sql`, `003_records_category_status_amount_index.sql`,
  dan `004_users_rbac.sql`; kredensial lokal hanya lewat env dan tidak
  di-commit.
- **Bootstrap admin:** daftarkan akun lebih dulu saat `BOOTSTRAP_ADMIN_EMAIL`
  kosong (role `viewer`), lalu set `BOOTSTRAP_ADMIN_EMAIL` ke email akun
  terdaftar tersebut, restart backend, verifikasi role `admin`, kemudian
  kosongkan `BOOTSTRAP_ADMIN_EMAIL` dan restart kembali. Tidak ada
  akun/password default; registrasi publik tidak pernah mempromosikan admin,
  dan bootstrap tidak membuat akun atau mengubah role setelah admin ada.
- **Backend:** build `go build`, jalankan sebagai service systemd atau proses
  manual; konfigurasi via env file dengan permission terbatas. Untuk static
  SPA, `APP_ENV=production` dan `frontend/dist` lengkap wajib tersedia; jika
  tidak, backend log error dan static non-aktif (API tetap jalan).
- **Frontend:** `npm run build`, hasil `dist/` disajikan oleh backend Go
  (same-origin) hanya di production. Dev memakai Vite dev server dengan proxy
  `/api` dan `/healthz` ke backend Go.
- **Tanpa Docker.** Tidak ada dependency container.

## 8. Keputusan MVP & Hal yang Ditunda

Sudah diputuskan (detail di `docs/mvp-design.md`):
- Satu tabel `records` bersama, tanpa `datasets`/FK, read-only, kolom tetap.
- Endpoint: health, register, login, me, list records, dashboard overview, serta
  RBAC admin-only untuk list user dan ubah role.
- Role `admin`/`operator`/`viewer` per user dari database; semua role membaca
  records; manajemen user hanya admin; admin terakhir dilindungi.
- Keyset pagination dengan total halaman dari endpoint count ter-cache
  (5 menit per filter); search kode exact atau substring nama; filter
  kategori/status; sort `created_at`/`amount`.
- JWT HS256 1 jam di `sessionStorage`; frontend produksi disajikan backend Go.
- Generator Go streaming + `pgx.CopyFrom`; migrasi diterapkan lebih dulu oleh
  `cmd/migrate` (termasuk indeks), dan `cmd/seed` hanya memuat data bertahap
  tanpa membuat indeks atau menjalankan `VACUUM`.

Ditunda sampai ada kebutuhan/hasil ukur:
- Multi-dataset dan kepemilikan per user.
- Refresh token/cookie HttpOnly + CSRF, rate limiting canggih di luar
  fixed-window in-memory untuk login/register.
- CRUD/import/export record.
- Indeks tambahan untuk kombinasi `sort=amount` + filter/search di luar
  `category` + `status` + `amount` yang sudah diindeks (migration `003`).
- Total count real-time tanpa cache, kompresi gzip, virtualisasi baris frontend.
