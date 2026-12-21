# Arsitektur DataFlow

Status: **backend Stage 1–5 dan fondasi frontend Stage 6 sudah
diimplementasikan**. Halaman login/register dan tabel records frontend,
validasi performa k6, serta pengerasan/deployment produksi belum selesai.
Detail keputusan MVP, skema database, indeks, endpoint, dan strategi generator
ada di `docs/mvp-design.md`.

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
- Development: Vite mem-proxy `/api` dan `/healthz` ke backend Go. Target
  proxy diatur lewat `DEV_PROXY_TARGET` (default `http://127.0.0.1:8080`).
- `VITE_API_BASE_URL` opsional berisi **origin** backend (skema + host + port,
  bukan path `/api/v1`); nilai kosong berarti same-origin.
- Rencana fitur frontend lanjutan (belum dibuat): halaman login/register dan
  halaman tabel `records`.
- Tabel `records` akan memakai pencarian nama, filter kategori/status, sorting
  `created_at`/`amount`, dan pagination keyset server-side (tombol
  berikutnya/sebelumnya dengan stack cursor di memori). Virtualisasi baris
  ditunda sampai DOM terbukti berat.
- Token JWT akan disimpan di `sessionStorage`. Risiko XSS dicatat; jangan
  merender HTML dari input pengguna.

### Backend (Go + Gin + pgx)
- Backend Stage 1–5 sudah berjalan: entrypoint `cmd/api`, migrasi
  `cmd/migrate`, generator `cmd/seed`, autentikasi JWT, dan API records.
- Struktur ringan: `cmd/api` untuk entrypoint, `internal/` untuk handler,
  service, repository, middleware, config.
- Satu proses API. Tanpa worker terpisah; generator data dijalankan sebagai
  command offline `cmd/seed`.
- Middleware dasar: recovery, logging, autentikasi JWT. CORS tidak diperlukan
  karena dev memakai proxy Vite (`/api`, `/healthz`) dan produksi same-origin.
- Handler tipis: parsing/validasi input → service → repository → response JSON.
- Menyajikan file statis frontend hasil build pada mode produksi.

### Database (PostgreSQL 16 + pgx)
- Akses memakai `pgxpool` dengan `MaxConns=5` (dibatasi maksimal 5),
  `MinConns=1` agar RAM tetap aman.
- Skema MVP (DDL lengkap di `docs/mvp-design.md`):
  - `users`: `id`, `email` (unik, lowercase), `password_hash`, `created_at`.
  - `records`: `id`, `code` (unik), `name`, `category`, `status`,
    `amount NUMERIC(14,2)`, `created_at` — kolom tetap, bukan JSONB.
  - Tidak ada `datasets` dan tidak ada FK di MVP; `records` adalah dataset
    dummy bersama yang read-only.
- Migrasi berupa file SQL berurutan di `backend/migrations/`:
  - `001_init.sql`: ekstensi `pg_trgm`, tabel, constraint, index user.
  - `002_records_indexes.sql`: indeks `records` dibuat setelah bulk load.
- Indeks `records`: PK `id`, unique `code`, 5 btree komposit
  (`(created_at,id)`, `(amount,id)`, `(category,created_at,id)`,
  `(status,created_at,id)`, `(category,status,created_at,id)`), dan GIN
  trigram pada `name`. Detail alasan di `docs/mvp-design.md`.

## 4. Alur Request Utama

Contoh: mengambil daftar record dengan pencarian, filter, dan sort.

1. Frontend mengirim
   `GET /api/v1/records?limit=20&cursor=...&q=...&category=...&status=...&sort=created_at&order=desc`
   dengan header `Authorization: Bearer <token>`.
2. Middleware JWT memvalidasi token (HS256, issuer, `exp`) dan menyimpan
   identitas user di context.
3. Handler memvalidasi parameter: `limit` 1–100, `q` 3–100 karakter, whitelist
   `category`/`status`/`sort`/`order`, serta cursor (base64url, maks 512 byte,
   cocok dengan sort/order).
4. Repository menyusun query parameterized dari fragmen SQL konstan dan
   mengambil `limit + 1` baris dengan keyset predicate
   `(sort_col, id) < atau > (cursor_value, cursor_id)`.
5. Backend mengembalikan JSON `{ data, page: { limit, has_more, next_cursor } }`
   tanpa total count.

## 5. Strategi Performa untuk 1,5 Juta Record

Prinsip: **jangan pernah memuat seluruh data ke memori** dan **jangan
melakukan pekerjaan yang tumbuh linear tanpa batas pada tiap request**.

- **Pagination keyset/cursor wajib**, tanpa `OFFSET`; urutan selalu memakai
  tiebreaker `id` agar stabil. `limit` default 20, maksimum 100.
- **Indeks tepat guna** sesuai pola query (lihat daftar di bagian Database).
  Indeks komposit: kolom equality filter → kolom sort → `id`.
  Tambah/ubah indeks hanya berdasarkan `EXPLAIN (ANALYZE, BUFFERS)` dan k6.
- **Tanpa COUNT penuh per request.** Respons memakai `has_more` dan
  `next_cursor`.
- **Search via trigram**: `name ILIKE '%q%'` (min 3 karakter) memakai GIN
  `gin_trgm_ops`; input di-escape dan dikirim sebagai parameter.
- **Proyeksi kolom**: pilih kolom eksplisit, tanpa `SELECT *`.
- **Generator efisien**: command Go streaming, batch 5.000 baris via
  `pgx.CopyFrom`, commit per batch, tanpa menyimpan 1,5 juta baris di memori.
  Indeks sekunder `records` dibuat setelah data selesai dimuat, lalu
  `VACUUM (ANALYZE) records`.
- **Payload dibatasi.** Maks 100 record per respons (kompresi ditunda sampai
  terukur perlu).
- **Pool database kecil** (`MaxConns=5`, maksimal 5) dan query memakai context
  timeout.
- **Frontend ringan.** Pagination server-side; virtualisasi ditunda.
- **Pengukuran wajib.** Validasi dengan `EXPLAIN ANALYZE` lalu k6 pada 1,5 juta
  record. Kombinasi `q`/filter dengan `sort=amount` belum punya indeks khusus
  dan menjadi kandidat optimasi berdasarkan hasil ukur.

## 6. Keamanan

- Password di-hash dengan bcrypt (password 8–72 byte).
- JWT HS256 ditandatangani dengan `JWT_SECRET` dari environment variable
  (minimal 32 byte); issuer dan masa berlaku (awal 1 jam) divalidasi eksplisit.
- Semua query parameterized; validasi seluruh input terhadap whitelist.
- Tidak ada secret di repository; sediakan `.env.example` tanpa nilai asli.
- Error internal tidak dibocorkan ke response; login gagal memakai pesan
  generik.
- Semua endpoint `/api/v1/records` dan `/api/v1/auth/me` wajib Bearer token.
  Tidak ada otorisasi per-kepemilikan karena `records` bersama di MVP.

## 7. Deployment Native (Rencana)

- **Database:** PostgreSQL 16 dengan migrasi SQL `001_init.sql` dan
  `002_records_indexes.sql`; kredensial lokal hanya lewat env dan tidak
  di-commit.
- **Backend:** build `go build`, jalankan sebagai service systemd atau proses
  manual; konfigurasi via env file dengan permission terbatas.
- **Frontend:** `npm run build`, hasil `dist/` disajikan oleh backend Go
  (same-origin). Dev memakai Vite dev server dengan proxy `/api` dan
  `/healthz` ke backend Go.
- **Tanpa Docker.** Tidak ada dependency container.

## 8. Keputusan MVP & Hal yang Ditunda

Sudah diputuskan (detail di `docs/mvp-design.md`):
- Satu tabel `records` bersama, tanpa `datasets`/FK, read-only, kolom tetap.
- Endpoint: health, register, login, me, list records.
- Keyset pagination tanpa total count; search trigram nama; filter
  kategori/status; sort `created_at`/`amount`.
- JWT HS256 1 jam di `sessionStorage`; frontend produksi disajikan backend Go.
- Generator Go streaming + `pgx.CopyFrom`; indeks sekunder dibuat setelah load.

Ditunda sampai ada kebutuhan/hasil ukur:
- Multi-dataset dan kepemilikan per user.
- Refresh token/cookie HttpOnly + CSRF, rate limiting.
- CRUD/import/export record.
- Indeks tambahan untuk kombinasi `sort=amount` + filter/search.
- Total count, kompresi gzip, virtualisasi baris frontend.
