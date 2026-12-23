# Roadmap DataFlow

Roadmap ini disusun bertahap. Setiap fase harus selesai dan terverifikasi
sebelum lanjut ke fase berikutnya. Fokus: sederhana, native tanpa Docker,
dan mencapai target performa 1,5 juta record ≤ 3 detik.

Rancangan teknis MVP dan database: `docs/mvp-design.md`.

## Status Implementasi (2026-12-23)

- **Backend Stage 1–5 selesai:** fondasi Go + Gin + pgx, migrasi PostgreSQL,
  autentikasi JWT, generator 1,5 juta record, indeks, dan API
  `GET /api/v1/records` dengan keyset pagination/search/filter/sort. Bukti
  benchmark query ada di `docs/benchmark-before-index.md` dan
  `docs/benchmark-after-index.md`.
- **Frontend Stage 6 selesai:** scaffold React + TypeScript + Vite +
  Tailwind CSS di `frontend/`, routing dasar, layout, Axios API client,
  TanStack Query untuk health check, serta proxy Vite `/api` dan `/healthz` ke
  backend Go.
- **Frontend Stage 7 selesai:** design system Tailwind CSS v4 (token warna
  semantik light/dark saat itu, skala tipografi, spacing, radius, shadow,
  focus ring), komponen dasar reusable, layout responsif dengan sidebar
  desktop dan menu mobile/tablet, serta halaman foundation sebagai galeri
  komponen. Sejak Stage 15 frontend dark-only. Detail di
  `docs/architecture.md` bagian Design System.
- **Frontend Stage 7.1 selesai (Accessibility & UI Polish):** kontras
  placeholder dan border kontrol, offset skip link, hint/error input, reset
  menu mobile, `Card` default `div` dengan opsi `as="section"`, fallback tema
  sistem saat storage tidak tersedia, custom variant `dark`, dan pembersihan
  token yang tidak terpakai.
- **Frontend Stage 8 selesai (Authentication UI & Frontend Integration):**
  halaman Login/Register dengan validasi klien, loading, error API, dan
  pencegahan submit ganda; integrasi register/login/me lewat Axios service
  yang sama; auth state terpusat; JWT di `sessionStorage`; pemeriksaan `/me`
  saat aplikasi dimuat; protected route; redirect pengguna terautentikasi;
  logout; dan penanganan 401 global. Setelah login pengguna diarahkan ke `/app`;
  `FoundationPage` dipindahkan ke `/foundation` sebagai referensi tanpa tautan
  di navigasi utama.
- **Frontend Stage 9 selesai (Records UI & Data Integration):** `/app` menjadi
  halaman Records dengan tabel 6 kolom yang terintegrasi `GET /api/v1/records`
  melalui `apiClient` dan TanStack Query (Bearer token). Tersedia search
  kode/nama ter-debounce 350 ms (3–100 karakter) dengan feedback aturan API,
  filter kategori/status, sorting `created_at`/`amount` dan `asc`/`desc`,
  pagination cursor `next_cursor` dengan stack cursor di memori, reset cursor
  saat query berubah, skeleton/loading, empty state, error + retry, info jumlah
  data per halaman, serta layout responsif 375–1440 px dengan scroll tabel
  internal. `AppHomePage` dihapus; `FoundationPage` tetap di `/foundation`.
  Sejak Stage 15, Records menempati `/records` dan `/app` menjadi Dashboard.
- **Backend Stage 9.1 selesai (Records Query Optimasi):** sorting `amount`
  menggunakan kolom `NUMERIC` (`records.amount`, bukan teks) dengan alias
  output `amount::text AS amount_text` agar pengurutan numerik dan presisi
  JSON tetap terpisah; indeks komposit
  `records_category_status_amount_id_idx (category, status, amount DESC, id DESC)`
  ditambahkan via migration `003_records_category_status_amount_index.sql`
  untuk mengatasi kombinasi filter `category` + `status` + sort `amount` yang
  sebelumnya melebihi 3 detik. Terverifikasi via `EXPLAIN (ANALYZE, BUFFERS)`
  pada 1,5 juta record dan integration test (amount ASC/DESC, tie-breaker ID,
  paginasi tanpa duplikasi/kehilangan, category+amount, status+amount,
  category+status+amount, cursor konteks tidak cocok).
- **Stage 11 selesai (Performance & Load Testing dengan k6):** k6 v2.4.0
  dipasang (binary resmi, native tanpa Docker). Skrip reproduzibel di
  `testing/k6/` (`dataflow-load.js`, `run.sh`) memakai skenario login dan
  records dengan paginasi cursor + kombinasi filter/search/sort, pada 1 VU
  (smoke), 5 VU (load), dan 10 VU (load lanjutan). Hasil akurat di
  `docs/benchmark-load.md`: smoke dan load5 lulus semua threshold (records
  p95 6,21 ms dan 18,75 ms; 0 error); load10 menunjukkan 5 error transient
  dan login p95 2,06 s karena saturasi CPU 2 core (load average ~10, mem
  available ~255 MiB) — endpoint list tetap p95 48,78 ms. 5 VU dipakai sebagai
  beban valid pada mesin ini; 10 VU tidak dinyatakan lulus penuh. Tidak ada
  perubahan backend/frontend/db/data user; kredensial tidak di-commit.
- **Stage 12 selesai (Security & Production Hardening):** rate limiting
  login/register (10 req/menit/IP, in-memory fixed window), HTTP security
  headers (X-Content-Type-Options, X-Frame-Options DENY, CSP, Referrer-Policy;
  X-XSS-Protection dihapus karena deprecated), body size limit 1 MiB semua
  endpoint, validasi konfigurasi production (JWT_SECRET tidak boleh placeholder
  di APP_ENV=production), serta handler 404 JSON. Unit test middleware
  ditambahkan. Semua test Go dan build frontend produksi lolos.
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
- **Stage 14 selesai (RBAC & Manajemen Pengguna):** role per user
  (`admin`/`operator`/`viewer`) via migration `004_users_rbac.sql` (user lama
  default `viewer`), otorisasi berbasis role terbaru dari database pada tiap
  request, endpoint admin-only `GET /api/v1/users` dan
  `PATCH /api/v1/users/:id/role`, perlindungan admin terakhir, bootstrap aman
  lewat `BOOTSTRAP_ADMIN_EMAIL`, serta frontend role-aware dengan halaman
  Manajemen Pengguna `/users`. Semua role tetap dapat membaca records. Test
  unit/middleware/integration dan frontend checks lolos.
- **Stage 15 selesai (Dashboard SaaS & Redesign Dark-only):** frontend
  dark-only tanpa toggle tema/`useTheme`/skrip pre-paint; `/app` menjadi
  Dashboard berbasis `GET /api/v1/dashboard` (summary total/active/inactive/
  pending, distribusi 8 kategori, distribusi 3 status, 5 record terbaru) dengan
  chart SVG/CSS tanpa library chart; `/records` mempertahankan cursor
  pagination/search/filter/sort; `/users` tetap admin-only dengan konfirmasi
  self-demotion. Records/Users memakai kartu mobile `<768px` dan tabel desktop
  `≥768px`. Handler dashboard memakai query `GROUP BY category, status` +
  cache in-memory TTL 5 menit, recent live via indeks `created_at`, timeout 15
  detik (bukti EXPLAIN ANALYZE: agregat hangat 2,968 ms / disk dingin 8,973 ms,
  recent 0,340 ms). Audit browser 375/640/768/1024/1440 px lolos tanpa overflow
  horizontal; test Go, typecheck, lint, dan build frontend lolos.
- **Stage 15.1 selesai (Dashboard Audit Fixes):** timeout dashboard client 25
  detik (timeout global tetap 10 detik) dengan normalisasi `TIMEOUT`/`CANCELED`;
  cache agregat memakai single-flight tanpa memegang lock saat query, waiter
  menghormati cancellation/deadline, dan query gagal/dibatalkan tidak mengisi
  cache; border kontrol memakai token kontras penuh ≥3:1; respons dashboard
  menormalkan slice `nil` menjadi array; copy cache/record terbaru diperjelas;
  warna dekoratif memakai token semantik; test service/handler dan test
  frontend timeout ditambahkan. Semua verifikasi Go (termasuk `-race`) dan
  frontend lolos.
- **Limitasi performa terukur (2026-12-23):** dataset 1,5 juta record pada
  hardware uji (2 core, ±3,2 GiB RAM). Pengukuran lanjutan search records warm
  sekitar 116 ms, tetapi search dengan cache disk dingin sekitar 6,2 detik
  sehingga **tidak memenuhi target 3 detik** untuk kondisi cold-cache.
  Agregasi dashboard cold sekitar 9–15 detik; dashboard memakai cache
  in-memory 5 menit, prewarm
  startup background dengan timeout 20 detik (ditunggu WaitGroup saat
  shutdown), single-flight, dan stale-while-revalidate untuk request bersamaan
  saat refresh. Target p95 < 3 detik hanya berlaku pada hasil pengujian list
  yang tercatat, bukan jaminan semua kondisi cache/beban.
- **Belum dikerjakan:** deployment produksi (systemd/manual).

## Fase 0 — Fondasi & Persiapan (selesai)
- [x] Cek repository dan environment.
- [x] `AGENTS.md`, `docs/architecture.md`, `docs/roadmap.md`.
- [x] Perencanaan MVP, endpoint API, skema database, indeks, strategi
      generator 1,5 juta record, serta pagination/search/filter/sort
      (`docs/mvp-design.md`).
- [x] Verifikasi ketersediaan `pg_trgm` (paket `postgresql-contrib` terpasang;
      ekstensi dibuat oleh migrasi `001_init.sql`).
- [x] Pasang `k6` (binary resmi v2.4.0, native tanpa Docker).
- [x] Siapkan database dan role PostgreSQL untuk development; kredensial
      disimpan via environment variable (tidak di-commit).
- [x] Tambahkan `.gitignore` dan `.env.example` saat kode dimulai.

**Kriteria selesai:** keputusan MVP tercatat di dokumen, tool testing lengkap,
database dev siap dipakai.

## Fase 1 — Kerangka Backend & Database
- [x] Inisialisasi modul Go di `backend/` dengan Gin dan pgx.
- [x] Konfigurasi environment + koneksi `pgxpool` (pool dibatasi maksimal 5,
      `MaxConns=5`, `MinConns=1`).
- [x] Migrasi SQL `001_init.sql`: ekstensi `pg_trgm`, tabel `users` dan
      `records`, constraint (tanpa indeks sekunder `records`).
- [x] Migrasi SQL `002_records_indexes.sql`: unique `code`, 5 indeks btree
      komposit, GIN trigram `name`; seluruh migrasi `001`–`004` diterapkan
      lewat `cmd/migrate` sebelum seed (rancangan awal membuat indeks setelah
      seed sudah tidak berlaku).
- [x] `GET /healthz`, middleware logging, dan test dasar `go test`.

**Kriteria selesai:** server berjalan lokal, health check OK, koneksi DB
terverifikasi, test dasar lolos.

## Fase 2 — Autentikasi JWT
- [x] `POST /api/v1/auth/register`: validasi email/password, hash bcrypt,
      normalisasi email lowercase.
- [x] `POST /api/v1/auth/login`: verifikasi kredensial, terbitkan JWT HS256
      (issuer, `sub`, `iat`, `exp` 1 jam; secret dari env).
- [x] Middleware JWT + `GET /api/v1/auth/me`.
- [x] Test autentikasi (register duplikat, login salah, token invalid/expired).

**Kriteria selesai:** endpoint terproteksi menolak tanpa token valid dan
menerima dengan token yang benar; password tidak pernah tersimpan plaintext.

## Fase 3 — Generator 1,5 Juta Record
- [x] Command Go `backend/cmd/seed`: data dummy deterministik, batch 5.000
      baris via `pgx.CopyFrom`, commit per batch, log progres tiap 100.000.
- [x] `--truncate` (`TRUNCATE records RESTART IDENTITY`) untuk mengulang bila
      seeding terputus.
- [x] Skema dan indeks diterapkan lewat `cmd/migrate` (`001_init.sql`–`003_records_category_status_amount_index.sql`), lalu generator mengisi data bertahap via `CopyFrom`; `cmd/seed` tidak membuat indeks dan tidak menjalankan `VACUUM`. Catatan historis: rancangan awal membuat indeks setelah bulk load dan menjalankan `VACUUM (ANALYZE) records` manual.
- [x] Verifikasi `count(*) = 1.500.000`, ukuran tabel/indeks, dan waktu/RSS
      proses seeding.

**Kriteria selesai:** tabel `records` berisi tepat 1,5 juta baris dengan
seluruh indeks terbentuk, memakai RAM terbatas (bukan memuat semua baris di
memori).

## Fase 4 — Query API Berperforma
- [x] `GET /api/v1/records` (Bearer): keyset/cursor pagination, `limit` 1–100,
      tanpa `total`/`COUNT(*)` per request.
- [x] Search `q` (3–100 karakter): exact `code` atau substring `name`
      case-insensitive (ter-escape) digabung dengan `UNION`; cabang kode
      memakai unique index dan cabang nama memakai GIN trigram.
- [x] Filter `category`/`status` dan sort `created_at`/`amount` (asc/desc)
      dengan whitelist + fragmen SQL konstan dan argumen parameterized.
- [x] Validasi cursor versi 2 (base64url, maks 512 byte, sort/order cocok,
      hash konteks `category`/`status`/`q` cocok) dan format error JSON
      konsisten.
- [x] `EXPLAIN (ANALYZE, BUFFERS)` untuk query default, halaman dalam, filter,
      search, sort amount, dan kombinasi filter + sort amount.
- [x] Ukur waktu respons end-to-end endpoint pada data 1,5 juta record;
      validasi beban via k6 dilakukan pada Fase 6 (lihat `docs/benchmark-load.md`; smoke/load5 lulus, load10 tidak lulus penuh karena saturasi CPU). Catatan limitasi cold-cache search dan dashboard ada di bagian Status Implementasi.

**Kriteria selesai:** query utama memakai indeks yang direncanakan dan respons
endpoint list berada dalam anggaran menuju target ≤ 3 detik; kombinasi lambat
teridentifikasi beserta rencana optimasinya.

## Fase 5 — Frontend (Stage 6–9 selesai)
- [x] Scaffold React + TypeScript + Vite + Tailwind CSS di `frontend/`
      (routing dasar, layout, API client Axios, TanStack Query health check,
      proxy `/api` dan `/healthz` ke Go).
- [x] Stage 7 — design system & fondasi responsive: token warna semantik
      light/dark, skala tipografi, spacing/radius/shadow/focus ring, komponen
      dasar (`Button`, `Input`, `Card`, `Badge`, `PageHeader`), shell layout
      dengan sidebar desktop dan menu mobile/tablet, serta halaman foundation
      sebagai galeri komponen.
- [x] Stage 7.1 — accessibility & UI polish: kontras placeholder/border
      kontrol, offset skip link, hint/error input, reset menu mobile, `Card`
      default `div` + opsi `section`, fallback tema sistem saat storage
      tidak tersedia, custom variant `dark`, dan pembersihan token (Stage 15
      menyederhanakan frontend menjadi dark-only dan menghapus mekanisme tema).
- [x] Stage 8 — authentication UI & frontend integration: halaman login/register,
      validasi klien, loading/error, pencegahan submit ganda, integrasi
      register/login/me, auth state terpusat, token di `sessionStorage`,
      pemeriksaan sesi `/me` saat load, protected route, redirect pengguna
      terautentikasi, logout, dan penanganan 401. Setelah login diarahkan ke
      `/app` (pada Stage 9 menjadi Records; sejak Stage 15 `/app` adalah
      Dashboard dan Records di `/records`); `FoundationPage` di `/foundation`
      sebagai referensi tanpa tautan navigasi.
- [x] Stage 9 — Records UI & data integration: halaman `/app` berisi tabel
      Kode/Nama/Kategori/Status/Nominal/Tanggal dibuat dari
      `GET /api/v1/records`, search kode persis atau nama substring dengan
      debounce 350 ms dan validasi 3–100 karakter, filter kategori/status,
      sorting `created_at`/`amount` arah `asc`/`desc`, tombol Berikutnya/
      Sebelumnya dengan stack cursor di memori, reset cursor saat
      filter/search/sort/order berubah, query key lengkap, dan state
      skeleton/empty/error + retry manual. Tidak memakai `OFFSET`, `COUNT(*)`,
      data dummy, atau CRUD.
- [x] Layout responsif tabel records (wrapper scroll horizontal internal,
      focusable) dan audit browser 375/640/768/1024/1440 px (historis: saat
      itu light/dark; sejak Stage 15 dark-only); `FoundationPage` tetap
      tersedia di `/foundation`.

**Kriteria selesai:** alur register/login dan penelusuran record dapat dipakai
end-to-end di browser.

## Fase 6 — Validasi Performa (k6)
- [x] Pasang k6 (binary resmi v2.4.0, native; prasyarat Fase 0).
- [x] Skenario k6: login, records dengan paginasi cursor, filter/search/sort,
      dan beban bertahap 1/5/10 VU pada 1,5 juta record
      (`testing/k6/dataflow-load.js`, `run.sh`).
- [x] Catat p95/p99 latency, throughput, error rate, dan pemakaian RAM/CPU;
      jalankan tanpa aplikasi berat lain di mesin (dipantau; 10 VU menunjukkan
      saturasi CPU 2 core).
- [x] Optimasi berdasarkan bottleneck terukur: tidak ada perubahan kode/db
      karena query list sudah p95 6–49 ms; login (bcrypt) menjadi bottleneck
      CPU pada 10 VUs. Lihat `docs/benchmark-load.md`.
- [x] Simpan laporan hasil nyata di dokumentasi (`docs/benchmark-load.md`).

**Kriteria selesai:** endpoint list utama mencapai p95 < 3 detik pada dataset
1,5 juta record di environment lokal, dengan error rate yang dapat diterima;
hasil nyata terdokumentasi. (load5 dan smoke lulus; load10 memenuhi target
latensi list tetapi tidak lulus penuh karena saturasi CPU mesin, bukan
kegagalan endpoint list.)

## Fase 7 — Pengerasan & Penyelesaian
- [x] Review keamanan (validasi input, JWT, secret, error handling).
- [x] Build produksi backend dan frontend; backend Go menyajikan
      `frontend/dist` (same-origin).
- [x] Dokumentasikan cara menjalankan, migrasi, seeding, testing, serta hasil
      benchmark (README, `docs/demo-guide.md`, `AGENTS.md`, dokumen benchmark).
- [ ] Jalankan/deploy native (systemd/manual) sebagai layanan produksi dan
      selesaikan runbook deployment.
- [ ] Pemeriksaan akhir kesiapan tes PKL.

**Kriteria selesai:** aplikasi dapat dijalankan dari awal sesuai dokumentasi,
semua test lolos, dan laporan performa tersedia.

## Fase 8 — RBAC & Manajemen Pengguna (Stage 14)
- [x] Migration `004_users_rbac.sql`: kolom `users.role` dengan CHECK
      `admin`/`operator`/`viewer`, default `viewer` untuk user lama.
- [x] Otorisasi backend membaca role terbaru dari database per request;
      token JWT tetap hanya membawa `sub` sehingga demosi/promosi langsung
      berlaku.
- [x] Endpoint `GET /api/v1/users` (keyset pagination, limit 1–100, tanpa
      `password_hash`) dan `PATCH /api/v1/users/:id/role` khusus admin.
- [x] Proteksi admin terakhir (transaksi + advisory lock) dan bootstrap admin
      aman via `BOOTSTRAP_ADMIN_EMAIL` untuk akun terdaftar (registrasi selalu
      `viewer`, tanpa akun/password default; env dikosongkan setelah verifikasi).
- [x] Frontend role-aware: `RoleRoute`, navigasi admin, badge role akun, dan
      halaman Manajemen Pengguna `/users` dengan ubah role + feedback error.
- [x] Test unit, middleware, integration RBAC (termasuk perubahan role
      langsung berlaku) dan verifikasi frontend typecheck/lint/build.
- [x] Dokumentasi arsitektur, MVP design, demo guide, dan AGENTS diperbarui.

## Fase 9 — Dashboard SaaS & Redesign Dark-only (Stage 15)
- [x] Jadikan frontend dark-only: hapus `ThemeToggle`, `useTheme`, key
  `dataflow-theme`, skrip pre-paint di `index.html`, dan `.dark`; perbarui token
  semantik gelap di `frontend/src/styles/index.css`.
- [x] Backend `GET /api/v1/dashboard` (auth semua role) dengan satu query
  `GROUP BY category, status`, cache in-memory TTL 5 menit, recent 5 record
  live via `Service.List`/indeks `created_at`, timeout 15 detik, error JSON
  aman, dan unit/integration test.
- [x] Frontend dashboard `/app`: kartu summary, donut status SVG, bar kategori
  CSS, recent records, skeleton/error/empty state, hook TanStack Query
  `['dashboard']`.
- [x] Routing baru `/app` (Dashboard), `/records` (Records), `/users` (Users
  admin), `/foundation` (referensi); navigasi role-aware diperbarui.
- [x] Polish Records/Users: kartu mobile `<768px` + tabel desktop `≥768px`,
  `Pagination` bersama, notice admin, konfirmasi self-demotion tetap ada,
  kontrak cursor/search/filter/sort dan RBAC tidak berubah.
- [x] Audit responsif 375/640/768/1024/1440 px dan aksesibilitas kontrol;
  verifikasi typecheck/lint/build, Go test termasuk `-race`, vet/build, serta
  `EXPLAIN (ANALYZE, BUFFERS)` read-only pada dataflow_benchmark.
- [x] Stage 15.1: perbaiki temuan audit dashboard (timeout client 25 detik,
  single-flight cache, kontras border kontrol, normalisasi slice, copy cache,
  token semantik, dan test service/handler/frontend).
- [x] Perbarui AGENTS, architecture, MVP design, roadmap, dan demo guide.
