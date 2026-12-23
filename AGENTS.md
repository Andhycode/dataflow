# AGENTS.md — DataFlow

Panduan singkat untuk agen/AI dan kontributor yang bekerja di repository ini.
Baca dokumen ini sebelum mengubah kode.

## Tentang Project

DataFlow adalah aplikasi high-performance data management untuk persiapan
tes PKL. Fokus utamanya adalah pengelolaan dataset berukuran besar dengan
response API yang cepat.

**Target utama:** dataset 1,5 juta record dengan response API maksimal 3 detik.

## Stack

| Bagian    | Teknologi                                      |
|-----------|------------------------------------------------|
| Frontend  | React + TypeScript + Vite + Tailwind CSS (npm) |
| Backend   | Go + Gin                                       |
| Database  | PostgreSQL                                     |
| Driver    | pgx                                            |
| Auth      | JWT                                            |
| Testing   | Go `testing`, Node test runner, dan k6         |
| Runtime   | Native di Linux, **tanpa Docker**              |

## Status Implementasi (dicek 2026-12-23)

- **Backend Stage 1–5 selesai:** fondasi Go + Gin + pgx, migrasi PostgreSQL,
  autentikasi JWT, generator 1,5 juta record, indeks, dan API
  `GET /api/v1/records` dengan keyset pagination/search/filter/sort.
- **Frontend Stage 6 selesai:** scaffold React + TypeScript + Vite +
  Tailwind CSS di `frontend/`, routing dasar, layout, Axios API client,
  TanStack Query untuk health check, serta proxy Vite `/api` dan `/healthz`.
- **Frontend Stage 7 selesai:** design system Tailwind CSS v4 (token warna
  semantik, skala tipografi, spacing, radius, shadow, focus ring), komponen
  dasar reusable, shell layout responsif (sidebar desktop, menu
  mobile/tablet), dan halaman foundation sebagai galeri komponen. Semula
  light/dark; sejak Stage 15 frontend dark-only.
- **Frontend Stage 7.1 selesai (Accessibility & UI Polish):** kontras
  placeholder dan border kontrol, offset skip link, hint/error input, reset
  menu mobile, `Card` default `div` dengan opsi `as="section"`, fallback tema
  sistem saat storage tidak tersedia, custom variant `dark`, dan pembersihan
  token yang tidak terpakai.
- **Frontend Stage 8 selesai (Authentication UI & Frontend Integration):**
  halaman login/register dengan validasi klien, loading, error API, dan
  pencegahan submit ganda; integrasi `POST /api/v1/auth/register`,
  `POST /api/v1/auth/login`, dan `GET /api/v1/auth/me` lewat Axios service yang
  sama; auth state terpusat dengan token JWT di `sessionStorage`; pemeriksaan
  sesi `/me` saat aplikasi dimuat; protected route dan redirect pengguna
  terautentikasi; logout; serta penanganan 401 global. Setelah login pengguna
  diarahkan ke `/app` (kini Dashboard, lihat Stage 15). `FoundationPage`
  tetap tersedia di `/foundation` sebagai referensi pengujian tanpa tautan di
  navigasi utama.
- **Frontend Stage 9 selesai (Records UI & Data Integration):** `/app` kini
  menampilkan halaman Records yang terintegrasi dengan `GET /api/v1/records`
  lewat `apiClient` (Bearer token) dan TanStack Query. Mencakup tabel 6 kolom
  (Kode, Nama, Kategori, Status, Nominal, Tanggal dibuat), format Rupiah dan
  tanggal, info jumlah data per halaman, skeleton/loading, empty state, error
  + retry manual, pencarian kode/nama dengan debounce 350 ms dan batas 3–100
  karakter, filter kategori/status, sorting `created_at`/`amount` arah
  `asc`/`desc`, serta pagination cursor `next_cursor` dengan stack cursor di
  memori. Perubahan filter/search/sort/order mereset pagination; query key
  membedakan seluruh parameter; tidak memakai `OFFSET`, `COUNT(*)`, atau data
  dummy. `AppHomePage` dihapus dan navigasi utama menjadi Records;
  `FoundationPage` tetap di `/foundation` tanpa tautan navigasi. Sejak Stage 15,
  Records menempati `/records` (bukan lagi `/app`).
- **Stage 11 selesai (Performance & Load Testing k6):** k6 v2.4.0 dipasang
  (binary resmi native, tanpa Docker). Skrip reproduzibel di `testing/k6/`
  (`dataflow-load.js`, `run.sh`) memakai skenario login + records dengan
  paginasi cursor dan kombinasi filter/search/sort pada 1/5/10 VU. Hasil
  akurat di `docs/benchmark-load.md`: smoke dan load5 lulus threshold
  (records p95 6,21 ms / 18,75 ms; 0 error); load10 memenuhi target latensi
  list (p95 48,78 ms) tetapi ada 5 error transient dan login p95 2,06 s
  karena saturasi CPU 2 core (load average ~10, mem available ~255 MiB), jadi
  tidak dinyatakan lulus penuh; 5 VU dipakai sebagai beban valid. Tidak ada
  perubahan backend/frontend/db/data user; kredensial tidak di-commit.
- **Stage 12 selesai (Security & Production Hardening):** rate limiting
  login/register (10 req/menit/IP, in-memory fixed window), HTTP security
  headers (X-Content-Type-Options, X-Frame-Options DENY, CSP, Referrer-Policy,
  X-XSS-Protection dihapus karena deprecated), body size limit 1 MiB semua
  endpoint, validasi konfigurasi production (JWT_SECRET tidak boleh placeholder
  di APP_ENV=production), handler 404 JSON, dan penyajian `frontend/dist`
  oleh backend Go (same-origin). Unit test middleware ditambahkan. Semua test
  Go dan build frontend produksi lolos.
- **Stage 13 selesai (Final Integration Audit & Production Readiness):** audit
  menyeluruh Stage 1–12, verifikasi end-to-end via HTTP (register, login, JWT,
  /me, records, pagination cursor, filter, search, sorting, rate limiting,
  security headers, body size limit, 404 JSON, static file serving, SPA
  fallback), audit database (read-only), dokumentasi demo di
  `docs/demo-guide.md`. Static production-only: `APP_ENV=production` plus
  `dist/index.html`+`assets` lengkap; SPA fallback non-API, API/asset 404 JSON,
  tanpa directory listing/traversal, dan dist tidak lengkap menghasilkan log
  error plus JSON 404 (bukan halaman kosong). Unit test static ditambahkan.
  Semua test Go (termasuk -race), vet, build, dan
  frontend typecheck/lint/build lolos.
- **Stage 14 selesai (RBAC & Manajemen Pengguna):** migration
  `004_users_rbac.sql` menambahkan `users.role` (`admin`/`operator`/`viewer`,
  default `viewer`, CHECK constraint) tanpa mengubah migrasi lama. Middleware
  JWT memuat user dan role terbaru dari database pada tiap request (token tetap
  hanya membawa `sub`), sehingga perubahan role langsung berlaku. Endpoint
  `GET /api/v1/users` (keyset cursor, limit 1–100) dan
  `PATCH /api/v1/users/:id/role` hanya untuk admin dengan respons JSON aman
  tanpa `password_hash`; admin terakhir tidak dapat diturunkan (transaksi +
  advisory lock). Registrasi publik selalu `viewer`; bootstrap admin aman lewat
  `BOOTSTRAP_ADMIN_EMAIL` hanya mempromosikan akun terdaftar saat API start
  bila belum ada admin (tanpa akun atau password default; email belum terdaftar
  = no-op). `/me` tidak terkena rate limiter login/register; respons
  `/api/v1/auth/*` dan `/api/v1/users*` memakai `Cache-Control: no-store`.
  Frontend menambahkan halaman `/users` khusus admin, navigasi role-aware, badge
  role di panel akun, `RoleRoute`, dialog konfirmasi saat admin menurunkan role
  sendiri, serta refetch `/me` saat window focus/reconnect dan hanya menghapus
  sesi pada 401; semua role tetap dapat membaca `/api/v1/records`. Test
  unit/middleware/integration (termasuk konkurensi admin terakhir) backend dan
  `npm run typecheck`/`lint`/`build` frontend lolos.
- **Stage 15 selesai (Dashboard SaaS & Redesign Dark-only):** frontend kini
  dark-only; toggle tema terang/gelap, `useTheme`, dan skrip tema di `index.html`
  dihapus. `/app` menjadi dashboard overview berbasis `GET /api/v1/dashboard`
  (total/active/inactive/pending, distribusi 8 kategori, distribusi 3 status, 5
  record terbaru) dengan chart SVG/CSS tanpa library chart; `/records` tetap
  halaman Records dengan cursor pagination, search debounce, filter, dan sorting
  yang sama; `/users` tetap admin-only dengan konfirmasi self-demotion. Endpoint
  dashboard tersedia untuk semua role terautentikasi, memakai satu query
  `GROUP BY category, status` dengan cache in-memory TTL 5 menit per proses
  (single-flight, query di luar lock, waiter menghormati cancellation/deadline)
  dan 5 record terbaru selalu live lewat indeks `created_at`; timeout handler 15
  detik untuk cold aggregation dan timeout client dashboard 25 detik (timeout
  global tetap 10 detik), dengan respons array selalu non-null. Saat API start
  dijalankan prewarm dashboard di background dengan timeout 20 detik (tidak
  memblokir startup; shutdown menunggu WaitGroup sebelum pool ditutup). Setelah
  TTL habis, request bersamaan saat refresh dapat menerima statistik terakhir
  yang tersimpan (stale-while-revalidate), sedangkan request pemicu refresh
  menunggu hasil baru. Agregasi dashboard cold terukur sekitar 9–15 detik pada
  hardware uji. Records/Users memakai kartu di `<768px` dan tabel di `≥768px`;
  audit browser 375/640/768/1024/1440 px tanpa overflow horizontal. Test
  service/handler dashboard (cache, TTL, single-flight, cancellation/timeout,
  normalisasi), test frontend timeout, typecheck/lint/build lolos.
- **Stage 15.1 selesai (Dashboard Audit Fixes):** timeout dashboard client 25
  detik (timeout global tetap 10 detik) dengan normalisasi `TIMEOUT`/`CANCELED`;
  cache agregat memakai single-flight tanpa memegang lock saat query, waiter
  menghormati cancellation/deadline, stale-while-revalidate, dan query
  gagal/dibatalkan tidak mengisi cache; border kontrol memakai token kontras
  penuh ≥3:1; respons dashboard menormalkan slice `nil` menjadi array; test
  service/handler dan test frontend timeout ditambahkan. Semua verifikasi Go
  (termasuk `-race`) dan frontend lolos.
- **Limitasi performa terukur:** dataset 1,5 juta record pada hardware uji
  (2 core, ±3,2 GiB RAM). Pengukuran lanjutan search warm sekitar 116 ms,
  tetapi cold-cache search sekitar 6,2 detik (tidak memenuhi target 3 detik
  untuk kondisi cold-cache). Dashboard cold aggregation sekitar 9–15 detik dan
  dibantu cache 5 menit, prewarm startup, single-flight, serta
  stale-while-revalidate. Target p95 < 3 detik hanya berlaku pada hasil
  pengujian list yang tercatat, bukan jaminan semua kondisi cache/beban.
- **Belum dikerjakan:** deployment produksi (systemd/manual).

## Kondisi Environment (dicek 2026-12-19)

- OS: Linux Mint 22.3 (Zena), kernel 6.8.0
- CPU: AMD A4-9125, 2 core online
- RAM: ±3,2 GiB total (swap 6,4 GiB), disk root masih tersedia ±38 GiB
- Go 1.22.2
- Node v24.21.0, npm 12.2.1 (pnpm/yarn tidak tersedia)
- PostgreSQL 16.16, cluster `16/main` online di `127.0.0.1:5432` (systemd)
- `psql` tersedia; binary server (`postgres`, `pg_ctl`) tidak di PATH
- `postgresql-contrib` + ekstensi `pg_trgm` tersedia (dibuat oleh migrasi
  `001_init.sql`)
- Koneksi `psql` ke `127.0.0.1` meminta password; kredensial lokal hanya di env
  (tidak di-commit)
- Git 2.43.0
- k6 v2.4.0 (pasang via binary resmi Grafana ke `~/.local/bin`; tanpa Docker/sudo)

Catat perubahan environment penting di bagian ini bila relevan.

## Aturan Wajib

1. **Native, tanpa Docker.** Jangan menambah Dockerfile, docker-compose, atau
   dependency yang membutuhkan container.
2. **Ringan dan sederhana.** Mesin hanya 2 core dan RAM ±4 GiB. Hindari
   framework berat, ORM, message broker, atau layanan tambahan yang belum
   jelas kebutuhannya. Tanya dulu sebelum menambah dependency besar.
3. **Jangan over-engineering.** Mulai dari solusi paling sederhana yang
   memenuhi kebutuhan. Buat abstraksi hanya jika sudah ada kebutuhan nyata.
4. **Ikuti urutan roadmap** di `docs/roadmap.md`. Jangan melompati tahap atau
   membangun fitur yang belum diminta.
5. **Perubahan kecil dan terfokus.** Jangan membuat scaffold seluruh aplikasi
   sekaligus kecuali diminta.
6. **Konsisten dengan kode sekitar.** Ikuti penamaan, struktur folder, dan
   pola yang sudah ada.

## Aturan Backend (Go + Gin + pgx)

- Gunakan `pgx` (pgxpool) langsung, **tanpa ORM**.
- Semua query wajib **parameterized** (`$1`, `$2`, ...). Dilarang menyusun SQL
  dengan konkatenasi input pengguna.
- Query list wajib **paginated** dan memiliki batas maksimum `limit`.
  Tidak boleh ada endpoint yang mengembalikan seluruh 1,5 juta record.
- Hindari `SELECT *` pada tabel besar; pilih kolom yang dibutuhkan saja.
- Jangan jalankan `COUNT(*)` penuh pada setiap request list kecuali sudah
  diukur aman. Utamakan keyset/cursor pagination atau count yang di-cache.
- Semua kolom yang dipakai untuk filter/sort wajib punya indeks yang sesuai.
- Gunakan migrasi SQL biasa (file berurutan), bukan auto-migrate diam-diam.
- Seed memakai `SEED_DATABASE_URL` eksplisit (tanpa fallback `DATABASE_URL`);
  default tidak truncate. `--truncate` wajib `--confirm-truncate` dan hanya
  untuk database disposable; benchmark yang sudah penuh jangan di-seed ulang.
- Static frontend hanya aktif di production dengan `dist/index.html` dan
  `dist/assets` lengkap; development memakai Vite dev server. Dist tidak
  lengkap harus log error dan tidak menyajikan halaman kosong.
- Konfigurasi lewat environment variable. **Jangan pernah commit `.env`,
  secret JWT, atau kredensial database.**
- JWT: secret dari env, masa berlaku pendek, validasi algoritma secara
  eksplisit. Password user wajib di-hash (bcrypt/argon2).
- Otorisasi RBAC wajib memakai role terbaru dari database pada tiap request
  terautentikasi (jangan percaya role di token). Endpoint manajemen user hanya
  admin; cegah admin terakhir diturunkan/dihapus. Bootstrap admin hanya lewat
  `BOOTSTRAP_ADMIN_EMAIL` untuk akun yang sudah terdaftar (registrasi publik
  selalu `viewer`), tanpa akun/password default; kosongkan env setelah admin
  pertama terverifikasi.
- Connection pool PostgreSQL harus dibatasi (jangan default tak terbatas)
  karena RAM terbatas.
- Error API memakai format JSON yang konsisten; jangan bocorkan detail
  internal/stack trace ke client.
- Tambahkan middleware log sederhana (method, path, status, durasi).

## Aturan Frontend (React + TypeScript + Vite)

- TypeScript strict; hindari `any` yang tidak perlu.
- Tabel data besar wajib memakai pagination server-side (dan virtualisasi
  bila menampilkan banyak baris).
- Gunakan `fetch` atau HTTP client ringan; jangan menambah state manager besar
  tanpa alasan.
- Pisahkan konfigurasi API base URL lewat env Vite (`VITE_*`).
- Jaga bundle tetap kecil; hindari library UI berat bila komponen sederhana
  sudah cukup.
- Gunakan token semantik Tailwind dan komponen `components/ui` yang sudah ada;
  jangan menambah library UI, ikon, atau tema baru tanpa kebutuhan jelas.
- Layout responsif: mobile <640px, tablet 640–1023px, desktop ≥1024px (sidebar
  tampil pada `lg`). Frontend dark-only: jaga kontras token gelap dan navigasi
  keyboard; jangan menghidupkan kembali toggle tema tanpa kebutuhan baru.
- Token JWT hanya disimpan di `sessionStorage` (`dataflow-auth-token`); jangan
  menyimpan password/secret. Semua request lewat `apiClient` (Axios) dan
  tangani 401 secara terpusat melalui `AuthProvider`/`notifySessionExpired`.
- Navigasi dan route harus role-aware: menu/route manajemen pengguna hanya
  untuk `admin`; jangan mengandalkan hiding UI sebagai pengaman (backend tetap
  sumber otorisasi).

## Testing dan Performa

- Unit/integration test backend memakai `go test`.
- Test frontend memakai Node.js test runner (`npm test`) untuk
  `frontend/tests/dashboard.test.mjs` (timeout dashboard dan normalisasi error
  API).
- Sebelum mengklaim target performa tercapai, jalankan skenario k6 pada
  dataset 1,5 juta record dan catat hasilnya (latensi p95/p99, throughput,
  error rate, spesifikasi mesin).
- Definisi "response maksimal 3 detik" diukur pada endpoint list utama
  dengan dataset 1,5 juta record; target awal: p95 < 3 detik di environment
  lokal. Catat bila ada pengecualian (mis. cold-cache search sekitar 6,2 detik
  dan dashboard cold aggregation sekitar 9–15 detik pada hardware uji).
- Integration test backend hanya boleh memakai database bernama `dataflow_test`
  melalui `TEST_DATABASE_URL`; jika variabel kosong, integration test dilewati.
- Jangan mengklaim hasil benchmark tanpa benar-benar menjalankannya.

## Dokumentasi

- `README.md` — ringkasan project, quick start native Linux, environment
  variable, route/role, testing, benchmark, dan limitasi.
- `docs/architecture.md` — arsitektur, alur data, strategi performa, design
  system frontend, dashboard cache/prewarm, dan keamanan.
- `docs/mvp-design.md` — keputusan MVP, endpoint API, skema database, indeks,
  strategi generator, pagination/search/filter/sort.
- `docs/roadmap.md` — tahapan pengerjaan dan kriteria selesai.
- `docs/demo-guide.md` — panduan demo dan troubleshooting.
- `docs/benchmark-before-index.md` — baseline query sebelum indeks.
- `docs/benchmark-after-index.md` — benchmark query setelah indeks (sebelum
  migration 003) beserta limitasi cold-cache.
- `docs/benchmark-load.md` — benchmark beban k6 (smoke/load5/load10; load10
  tidak lulus penuh karena saturasi CPU).
- Perbarui dokumentasi bila keputusan arsitektur berubah.

## Struktur Repository

```text
dataflow/
├── README.md
├── AGENTS.md
├── .gitignore
├── docs/
│   ├── architecture.md
│   ├── benchmark-before-index.md
│   ├── benchmark-after-index.md
│   ├── benchmark-load.md
│   ├── demo-guide.md
│   ├── mvp-design.md
│   └── roadmap.md
├── testing/
│   └── k6/           # dataflow-load.js, run.sh
├── backend/          # Go + Gin + pgx
│   ├── .env.example
│   ├── cmd/api/
│   ├── cmd/migrate/
│   ├── cmd/seed/     # generator 1,5 juta record (CopyFrom)
│   ├── internal/
│   └── migrations/   # 001_init.sql, 002_records_indexes.sql, 003_records_category_status_amount_index.sql, 004_users_rbac.sql
└── frontend/         # React + TS + Vite + Tailwind CSS
    ├── .env.example
    ├── index.html    # meta color-scheme dark
    ├── tests/        # dashboard.test.mjs (Node test runner)
    └── src/
        ├── components/
        │   ├── dashboard/ # DashboardSummaryCards, StatusDistributionCard, CategoryDistributionCard, DashboardSkeleton
        │   ├── layout/    # AppNavigation, Brand
        │   ├── records/   # RecordsFilterPanel, RecordsTable, RecordsPagination
        │   ├── users/     # UsersTable, UsersPagination
        │   ├── routing/   # RouteGuards (ProtectedRoute, PublicOnlyRoute, RoleRoute, HomeRedirect)
        │   └── ui/        # Button, Input, Select, Card, Badge, PageHeader, FormAlert, Pagination
        ├── context/       # AuthProvider, authContext (useAuth)
        ├── hooks/         # useDashboard, useHealthCheck, useRecords, useUsers
        ├── layouts/       # AuthLayout, RootLayout (shell area terproteksi)
        ├── pages/         # DashboardPage, LoginPage, RegisterPage, RecordsPage, UsersPage, FoundationPage, NotFoundPage
        ├── services/      # api (Axios), auth, authSession, dashboard, health, records, users
        ├── styles/        # index.css: token dark-only Tailwind v4
        ├── types/         # tipe kontrak API
        └── utils/         # apiError, authValidation, cn, dashboard, queryClient, records, roles
```

## Perintah Umum

```bash
# Backend (dari repository root)
cd backend
cp .env.example .env && chmod 600 .env
go run ./cmd/migrate
go run ./cmd/api
go test ./...
go build ./...

# Seed (masih di backend/; eksplisit; cmd/seed tidak memuat .env dan tanpa fallback DATABASE_URL)
SEED_DATABASE_URL='postgres://user:password@127.0.0.1:5432/dataflow?sslmode=disable' \
  go run ./cmd/seed
# Opsi: --records, --batch-size; --truncate wajib --confirm-truncate (DB disposable)

# Integration test (masih di backend/; hanya database bernama dataflow_test; test dimutasi)
TEST_DATABASE_URL='postgres://user:password@127.0.0.1:5432/dataflow_test?sslmode=disable' \
  go test ./... -run Integration -v

# Frontend (kembali ke repository root lalu masuk frontend/)
cd ..
cd frontend
npm ci
npm run dev
npm run typecheck
npm run lint
npm test
npm run build
npm audit --audit-level=low
cd ..

# Database (dari repository root; contoh, sesuaikan nama db/user)
psql -h 127.0.0.1 -U postgres -d dataflow

# k6 (dari repository root; setelah dipasang; BASE_URL, EMAIL, PASSWORD dari environment)
BASE_URL=http://127.0.0.1:8080 EMAIL='<email>' PASSWORD='<password>' \
  ./testing/k6/run.sh smoke
```
Catatan: placeholder password `change-me` atau `user:password` harus diganti
konsisten di semua command terkait dan tidak boleh di-commit.

## Definisi Selesai (Definition of Done)

- Perubahan sesuai lingkup tugas dan tetap sederhana.
- Kode terformat (`gofmt` untuk Go) dan lolos test yang relevan.
- Tidak ada secret yang ikut ter-commit.
- Dokumentasi diperbarui bila ada perubahan arsitektur/perilaku.
- Untuk perubahan yang menyentuh query data besar: sertakan bukti pengukuran
  (explain analyze atau hasil k6), bukan asumsi.
