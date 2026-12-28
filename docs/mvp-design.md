# Rancangan MVP & Database DataFlow

Status: **keputusan desain; backend Stage 1–5, frontend Stage 6–9, pengerasan
Stage 11–13, RBAC Stage 14, serta redesign dark-only dan dashboard Stage
15–15.1 sudah diimplementasikan** (detail implementasi di
`docs/architecture.md`).
Dokumen ini melengkapi `docs/architecture.md` dan `docs/roadmap.md`.
Bagian berlabel "rancangan" atau "historis" mempertahankan keputusan awal
sebagai konteks; perilaku CLI dan implementasi aktual dijelaskan di bagian
terkait.

## 1. Ringkasan Keputusan MVP

| Topik | Keputusan MVP | Alasan |
|-------|---------------|--------|
| Tabel data | Satu tabel `records` bersama (tanpa `datasets`) | Sesuai kebutuhan 1,5 juta data dummy; menghindari join dan indeks tambahan |
| Relasi | `users` berdiri sendiri; `records` tidak punya FK | Data dummy bersifat read-only bersama; semua user terautentikasi boleh membaca records |
| Akses data | Read-only: list, search, filter, sort, pagination | Fokus performa baca; generator mengisi data, bukan API tulis |
| Auth | Register, login, `me`; JWT HS256; role `admin`/`operator`/`viewer` | Login tetap sederhana; RBAC cukup untuk manajemen pengguna (tanpa refresh token) |
| Manajemen user | Admin-only list user (cursor) + ubah role; admin terakhir dilindungi | Kebutuhan otorisasi dasar; tanpa CRUD user/hapus akun di MVP |
| Search | Kode exact (`code = q`) atau substring case-insensitive pada `name` via `pg_trgm` GIN | Mendukung pencarian kode dan potongan nama; ekstensi tersedia di environment |
| Filter | `category`, `status` | Cukup untuk kebutuhan MVP dan jumlah indeks tetap terkendali |
| Sort | `created_at` (default), `amount`; arah `asc`/`desc` | Dua pola urutan utama dengan indeks yang jelas |
| Pagination | Keyset/cursor, `limit` maks 100; total via `GET /api/v1/records/count` ter-cache 5 menit | Stabil dan cepat di halaman dalam; menghindari `OFFSET` dan `COUNT(*)` per request list |
| Generator | Command Go streaming + `pgx.CopyFrom` per batch | Memori tetap kecil; `COPY` jauh lebih cepat dari insert per baris |
| Frontend produksi | Build statis disajikan backend Go (same-origin) | Satu proses native, tanpa CORS; dev memakai proxy Vite |
| Token di frontend | Disimpan di `sessionStorage` | Bertahan saat reload tab; trade-off XSS dicatat, bukan cookie/CSRF di MVP |

### Lingkup MVP
- Autentikasi: register, login, ambil profil sendiri.
- RBAC: role `admin`/`operator`/`viewer`; manajemen pengguna (daftar + ubah
  role) khusus admin; bootstrap admin aman.
- Tabel `records` berisi 1.500.000 data dummy yang dihasilkan generator.
- Halaman login/register dan halaman tabel record dengan:
  - pencarian kode exact atau substring nama,
  - filter kategori dan status,
  - sorting `created_at`/`amount`,
  - pagination server-side (berikutnya/sebelumnya).
- Endpoint health check.

### Non-lingkup MVP
- CRUD record, upload/import CSV, edit/hapus massal.
- Tabel `datasets`, kepemilikan per user, multi-tenant.
- CRUD user (hapus/ubah email/reset password), audit log, verifikasi email.
- Refresh token, logout server-side/token revocation.
- Total record exact per request, cache eksternal (Redis), Elasticsearch.
- Export data, rate limiting canggih, audit log.

## 2. Evaluasi Rancangan MVP & Endpoint API

Rancangan awal di `docs/architecture.md` menyebut `datasets` dan
`/api/datasets/:id/records`. Untuk MVP keputusan diubah menjadi satu tabel
`records` bersama:
- Kebutuhan hanya satu kumpulan 1,5 juta data dummy.
- Tidak ada fitur multi-dataset di MVP.
- Menghapus `dataset_id` dari semua query dan indeks membuat query lebih
  sederhana dan hemat memori/disk.
- Bila nanti butuh banyak dataset, tambahkan tabel `datasets` dan kolom
  `records.dataset_id` di depan indeks; jangan lakukan sekarang.

### Daftar Endpoint

Base path: `/api/v1`. Format respons sukses: JSON `{ "data": ... }`.

| Method | Path | Auth | Keterangan |
|--------|------|------|------------|
| `GET` | `/healthz` | Tidak | Cek proses + `Ping` database dengan timeout singkat |
| `POST` | `/api/v1/auth/register` | Tidak | Daftar user baru |
| `POST` | `/api/v1/auth/login` | Tidak | Login, dapat JWT |
| `GET` | `/api/v1/auth/me` | Bearer | Profil user saat ini (role dari database) |
| `GET` | `/api/v1/records` | Bearer (semua role) | List record: pagination, search, filter, sort |
| `GET` | `/api/v1/dashboard` | Bearer (semua role) | Ringkasan dashboard: summary, distribusi kategori/status, 5 record terbaru |
| `GET` | `/api/v1/users` | Bearer admin | List user dengan cursor pagination |
| `PATCH` | `/api/v1/users/:id/role` | Bearer admin | Ubah role user (kecuali menurunkan admin terakhir) |

Tidak ada endpoint CRUD record dan tidak ada `GET /records/:id` di MVP.

#### `POST /api/v1/auth/register`
Request:
```json
{ "email": "user@example.com", "password": "rahasia-minimal-8" }
```
- Email di-trim dan diubah ke lowercase sebelum disimpan; validasi format
  dasar dan panjang maks 254.
- Password 8–72 byte (batas bcrypt), di-hash bcrypt sebelum disimpan.
- Respons `201`: `{ "data": { "id": 1, "email": "...", "role": "viewer", "created_at": "..." } }`.
  Registrasi normal selalu `viewer`; satu-satunya pengecualian adalah
  bootstrap admin via `BOOTSTRAP_ADMIN_EMAIL` saat belum ada admin.
- Email sudah terdaftar → `409 EMAIL_TAKEN`.

#### `POST /api/v1/auth/login`
Request: `{ "email": "...", "password": "..." }`.
- Respons `200`:
```json
{
  "data": {
    "token": "<jwt>",
    "token_type": "Bearer",
    "expires_at": "2026-12-19T12:00:00Z",
    "user": { "id": 1, "email": "user@example.com", "role": "viewer" }
  }
}
```
- Kredensial salah → `401 INVALID_CREDENTIALS` dengan pesan generik (tidak
  membedakan email tidak ada vs password salah).

#### `GET /api/v1/auth/me`
Header `Authorization: Bearer <token>`.
Respons `200`: `{ "data": { "id": 1, "email": "...", "role": "viewer", "created_at": "..." } }`.
Role dibaca ulang dari database pada tiap request terautentikasi, sehingga
perubahan role langsung terlihat walau token lama belum kedaluwarsa.

#### `GET /api/v1/users`
Header `Authorization: Bearer <token>` milik role `admin`.
- Query `limit` 1–100 (default 20) dan `cursor` opaque base64url maksimum 128
  byte untuk keyset berdasarkan `id` ascending.
- Respons `200`:
```json
{
  "data": [
    {
      "id": 1,
      "email": "admin@example.com",
      "role": "admin",
      "created_at": "2026-05-01T10:20:30Z"
    }
  ],
  "page": {
    "limit": 20,
    "has_more": true,
    "next_cursor": "<base64url>"
  }
}
```
- Tidak pernah memuat `password_hash`; non-admin `403 FORBIDDEN`; tanpa/token
  tidak valid `401 UNAUTHORIZED`.

#### `PATCH /api/v1/users/:id/role`
Header `Authorization: Bearer <token>` milik role `admin`.
Request: `{ "role": "operator" }` dengan role `admin`, `operator`, atau
`viewer`.
- Respons `200`: `{ "data": { "id": 2, "email": "...", "role": "operator", "created_at": "..." } }`.
- `400 VALIDATION_ERROR` untuk id/role tidak valid, `404 USER_NOT_FOUND` bila
  user tidak ada, `409 LAST_ADMIN` bila mencoba menurunkan admin terakhir.
  Pengecekan dan update berjalan dalam satu transaksi dengan advisory lock.

#### Bootstrap Admin
`BOOTSTRAP_ADMIN_EMAIL` opsional (default kosong). Tidak ada akun atau password
default. Seluruh registrasi publik selalu menghasilkan role `viewer`, termasuk
bila emailnya sama dengan `BOOTSTRAP_ADMIN_EMAIL`; pengetahuan tentang alamat
email bukan bukti kepemilikan email. Promosi hanya dilakukan saat API start
oleh `EnsureBootstrapAdmin`: bila belum ada admin dan email tersebut sudah
terdaftar, akun itu dipromosikan menjadi `admin`. Jika email belum terdaftar,
bootstrap tidak membuat akun dan tidak mengubah role apa pun. Setelah ada
admin, bootstrap tidak mengubah role lagi. Email harus dinormalisasi lowercase
dan valid seperti email registrasi. Urutan yang benar: daftar akun saat
`BOOTSTRAP_ADMIN_EMAIL` kosong, isi env dengan email akun terdaftar, restart,
verifikasi role `admin`, lalu kosongkan env dan restart kembali.

#### `GET /api/v1/records`

Query parameter:

| Parameter | Tipe | Default | Validasi |
|-----------|------|---------|----------|
| `limit` | int | `20` | 1–100; wajib `20` saat memakai `page` |
| `cursor` | string | – | Cursor opaque dari respons sebelumnya; maks 512 byte; tidak boleh digabung dengan `page` |
| `page` | int | – | Integer positif murni; hanya untuk `limit=20`, `sort=created_at`, `order=desc`, `direction=forward`, tanpa `category`/`status`/`q`, dan membutuhkan anchor generation `active` (Direct Page Navigation Tahap 2–3) |
| `q` | string | – | Kode persis atau substring `name`; setelah trim 3–100 karakter |
| `category` | string | – | Salah satu dari 8 kategori valid |
| `status` | string | – | `active`, `inactive`, `pending` |
| `sort` | string | `created_at` | `created_at` atau `amount` |
| `order` | string | `desc` | `asc` atau `desc` |
| `direction` | string | `forward` | `forward` atau `reverse`; `reverse` tanpa cursor mengambil halaman terakhir, dengan `cursor=prev_cursor` mengambil halaman sebelumnya |

Catatan:
- `q` minimal 3 karakter agar pencarian substring nama memakai indeks trigram
  dan kode exact memakai unique index; permintaan lebih pendek ditolak `400`
  agar tidak memicu scan lambat. `q` dicocokkan sebagai `code = q` (persis,
  memakai unique index `code`) ATAU `name ILIKE '%<q>%' ESCAPE '\'` (escape
  `\`, `%`, `_`; GIN trigram).
- Bila `q`, filter, `sort`, atau `order` berubah, frontend wajib mereset
  `cursor`. Server menolak cursor yang `sort`/`order`-nya tidak cocok dengan
  parameter request atau hash konteks `category`/`status`/`q`-nya berbeda.
- Nilai `category` dan `status` adalah whitelist tetap (lihat bagian 3).
- `page=1` memakai keyset normal; `page>=2` me-resolve cursor anchor dari
  generation `active` (satu statement generation + anchor) lalu memakai query
  keyset yang sama. `page` di luar scope atau melewati total halaman ditolak
  `400 VALIDATION_ERROR`; snapshot anchor tidak tersedia/rusak ditolak `503`
  dengan kode aman (`PAGE_GENERATION_UNAVAILABLE`, `PAGE_ANCHOR_NOT_FOUND`,
  `PAGE_ANCHOR_INVALID`, `PAGE_GENERATION_INVALID`). Tidak ada fallback ke
  `OFFSET` atau cursor. Sejak Tahap 3 frontend memakai `page` hanya untuk scope
  tersebut lewat input nomor halaman; di luar scope input disabled dan request
  tetap memakai cursor.

Respons `200`:
```json
{
  "data": [
    {
      "id": 1500000,
      "code": "REC-1500000",
      "name": "Contoh nama record",
      "category": "electronics",
      "status": "active",
      "amount": "125000.00",
      "created_at": "2026-05-01T10:20:30Z"
    }
  ],
  "page": {
    "limit": 20,
    "has_more_forward": true,
    "has_more_reverse": false,
    "next_cursor": "<base64url>",
    "prev_cursor": ""
  }
}
```
- `amount` dikirim sebagai string desimal 2 angka di belakang koma agar
  presisi `NUMERIC(14,2)` tidak hilang di JSON/JavaScript.
- Tidak ada `total`/`total_pages` di respons list. Frontend mengambil total
  lewat `GET /api/v1/records/count` (cache 5 menit) untuk menghitung
  `totalPages`; tombol **Terakhir** langsung mengambil halaman terakhir dengan
  `direction=reverse` tanpa cursor dan `limit = count % limit` (atau `limit`
  bila habis dibagi), lalu **Sebelumnya** memakai `prev_cursor` dengan mode
  reverse. Tidak ada `OFFSET`.

#### `GET /api/v1/dashboard`
Header `Authorization: Bearer <token>`; semua role (`admin`, `operator`,
`viewer`) boleh mengakses. Tidak menerima query parameter.

Respons `200`:
```json
{
  "data": {
    "summary": { "total": 1500000, "active": 900000, "inactive": 450000, "pending": 150000 },
    "categories": [
      { "category": "electronics", "count": 187500 }
    ],
    "statuses": [
      { "status": "active", "count": 900000 },
      { "status": "inactive", "count": 450000 },
      { "status": "pending", "count": 150000 }
    ],
    "recent_records": [
      {
        "id": 1500000,
        "code": "REC-1500000",
        "name": "Contoh nama record",
        "category": "electronics",
        "status": "active",
        "amount": "125000.00",
        "created_at": "2026-05-01T10:20:30Z"
      }
    ]
  }
}
```
- `categories` selalu berisi 8 kategori valid berurutan; `statuses` selalu
  berisi `active`, `inactive`, `pending`; bucket tanpa data bernilai `0`.
- `recent_records` maksimal 5 record terbaru berdasarkan `(created_at DESC, id
  DESC)` dan selalu live.
- Summary/distribusi dihitung satu query `GROUP BY category, status` dan
  di-cache in-memory per proses selama 5 menit; tidak ada `COUNT(*)` per
  request, tabel ringkasan, atau background worker terpisah. Handler memakai timeout 15
  detik untuk mengakomodasi agregasi pertama saat cache disk dingin; client
  dashboard memakai timeout 25 detik agar tidak memutus request lebih awal.
  Saat API start, prewarm dashboard dijalankan di background dengan timeout 20
  detik (tidak memblokir startup; shutdown menunggu goroutine prewarm selesai).
  Query agregat memakai single-flight sehingga request bersamaan berbagi satu
  flight dan waiter menghormati pembatalan/deadline; setelah TTL kedaluwarsa,
  request bersamaan yang datang saat refresh berjalan dapat menerima statistik
  terakhir yang tersimpan (stale-while-revalidate), sedangkan request pemicu
  refresh menunggu hasil baru. Respons selalu berisi array untuk `categories`,
  `statuses`, dan `recent_records` (bukan `null`).
- `401 UNAUTHORIZED` tanpa/token tidak valid, `403 FORBIDDEN` untuk role tidak
  dikenal, `500 INTERNAL_ERROR` dengan pesan generik bila query gagal.

#### Format Error
```json
{ "error": { "code": "VALIDATION_ERROR", "message": "limit harus 1-100" } }
```
Kode status yang dipakai: `400` validasi, `401` auth/token tidak valid,
`403` akses ditolak (non-admin di endpoint manajemen user), `404` user tidak
ditemukan, `409` email terdaftar atau admin terakhir (`LAST_ADMIN`), `500`
error internal (detail hanya di log server).

### Keputusan JWT
- Algoritma `HS256`; secret dari env `JWT_SECRET` minimal 32 byte acak.
- Claims: `sub` (user id), `iss` `dataflow`, `iat`, `exp`; role tidak
  ditanam di token. Middleware memuat user + role terbaru dari database per
  request sehingga demosi langsung berlaku, sementara respons `/me`, login,
  register, dan endpoint user tetap menyertakan role.
- Masa berlaku awal 1 jam (`JWT_TTL`), tanpa refresh token di MVP.
- Validasi eksplisit: algoritma harus HS256, issuer cocok, `exp` belum lewat,
  `sub` valid.
- Password di-hash bcrypt; login salah selalu pesan generik.
- Produksi: frontend dan API same-origin (Go menyajikan `frontend/dist`),
  dev: Vite proxy `/api` ke backend sehingga tidak perlu CORS longgar.
- Token disimpan di `sessionStorage` frontend (key `dataflow-auth-token`).
  Konsekuensi: rentan bila ada XSS; mitigasi di MVP adalah tidak merender HTML
  dari input user. Bila butuh keamanan lebih tinggi nanti, pertimbangkan cookie
  `HttpOnly` + CSRF.

## 3. Database Schema & Relasi

Database: PostgreSQL 16, driver `pgx`/`pgxpool`. Migrasi berupa file SQL biasa.
Awalnya migrasi dibagi menjadi file terpisah dengan rencana membuat indeks
tabel besar setelah data dimuat; Stage 9.1 dan Stage 14 menambahkan file
berikutnya. Runner `cmd/migrate` saat ini menerapkan seluruh file berurutan
sebelum seed dijalankan:

- `001_init.sql`: ekstensi, tabel, constraint dasar, index unik user.
- `002_records_indexes.sql`: seluruh indeks `records` (termasuk unik `code`).
- `003_records_category_status_amount_index.sql`: indeks untuk filter
  `category` + `status` dan sort `amount` (ditambahkan Stage 9.1).
- `004_users_rbac.sql`: kolom `users.role` dengan default `viewer` dan CHECK
  `admin`/`operator`/`viewer` (ditambahkan Stage 14; user lama menjadi
  `viewer`).
- `005_page_anchors.sql`: `page_anchor_generations` dan `page_anchors` untuk
  dense page anchors Direct Page Navigation Tahap 1–2 (dikonsumsi frontend
  Tahap 3).

### Relasi
```text
+-----------+          +-----------------------------+
|  users    |          |          records            |
|-----------|          |-----------------------------|
| id (PK)   |          | id (PK)                     |
| email (U) |          | code (U)                    |
| password_ |          | name, category, status      |
|   hash    |          | amount, created_at          |
| role      |          |                             |
| created_at|          |                             |
+-----------+          +-----------------------------+
```
- Tidak ada FK di MVP. `records` adalah dataset dummy bersama; semua user yang
  terautentikasi boleh membaca.
- Role user (`admin`/`operator`/`viewer`) hanya mengatur akses manajemen
  pengguna; belum ada kepemilikan record.
- Relasi kepemilikan (`users 1—N datasets 1—N records`) hanya ditambahkan bila
  fitur multi-dataset/ownership masuk lingkup.

### DDL — `001_init.sql` (rancangan)
```sql
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_email_unique UNIQUE (email),
    CONSTRAINT users_email_lowercase CHECK (email = lower(email)),
    CONSTRAINT users_email_not_blank CHECK (btrim(email) <> '')
);

CREATE TABLE records (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code VARCHAR(32) NOT NULL,
    name VARCHAR(160) NOT NULL,
    category VARCHAR(32) NOT NULL,
    status VARCHAR(16) NOT NULL,
    amount NUMERIC(14,2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT records_name_not_blank CHECK (btrim(name) <> ''),
    CONSTRAINT records_amount_non_negative CHECK (amount >= 0),
    CONSTRAINT records_category_valid CHECK (category IN (
        'electronics', 'fashion', 'home', 'books',
        'sports', 'toys', 'food', 'health'
    )),
    CONSTRAINT records_status_valid CHECK (status IN (
        'active', 'inactive', 'pending'
    ))
);
```

### DDL — `004_users_rbac.sql` (tambahan Stage 14)
```sql
ALTER TABLE users
    ADD COLUMN role VARCHAR(16) NOT NULL DEFAULT 'viewer',
    ADD CONSTRAINT users_role_valid CHECK (role IN ('admin', 'operator', 'viewer'));
```
Catatan:
- `pg_trgm` tersedia di mesin (paket `postgresql-contrib` terpasang) dan
  ekstensi dibuat oleh migrasi `001_init.sql` (`CREATE EXTENSION IF NOT
  EXISTS pg_trgm`). Catatan perencanaan awal bahwa ekstensi belum dibuat di
  database sudah tidak berlaku.
- `id` identity `BIGINT` menjadi tiebreaker unik dan stabil untuk cursor.
- Kolom tetap (bukan JSONB) agar tipe, constraint, dan indeks jelas.
- `amount` memakai `NUMERIC(14,2)` untuk nilai uang; dikirim sebagai string di
  JSON.
- `created_at` dan `status`/`category` memakai `TEXT/VARCHAR + CHECK`, bukan
  enum PostgreSQL, agar perubahan nilai mudah dimigrasikan.
- `records.name` tidak unik; duplikasi nama wajar untuk data dummy.
- Tidak ada `updated_at` karena record read-only di MVP.

### DDL — `002_records_indexes.sql` (rancangan)
```sql
CREATE UNIQUE INDEX records_code_uidx
    ON records (code);

CREATE INDEX records_created_at_id_idx
    ON records (created_at DESC, id DESC);

CREATE INDEX records_amount_id_idx
    ON records (amount DESC, id DESC);

CREATE INDEX records_category_created_at_id_idx
    ON records (category, created_at DESC, id DESC);

CREATE INDEX records_status_created_at_id_idx
    ON records (status, created_at DESC, id DESC);

CREATE INDEX records_category_status_created_at_id_idx
    ON records (category, status, created_at DESC, id DESC);

CREATE INDEX records_name_trgm_idx
    ON records USING gin (name gin_trgm_ops);
```

## 4. Strategi Indeks & Alasannya

| Indeks | Definisi | Alasan / query yang dilayani |
|--------|----------|------------------------------|
| PK `records_pkey` | btree `(id)` | Identitas baris, lookup by id, tiebreaker; dibuat otomatis |
| `users_email_unique` | unique btree `(email)` | Login lookup + mencegah email ganda; tabel kecil |
| `records_code_uidx` | unique btree `(code)` | Integritas kode unik dan lookup exact `code = q` pada pencarian |
| `records_name_trgm_idx` | GIN `(name gin_trgm_ops)` | `name ILIKE '%kata%'` untuk pencarian substring 3+ karakter |
| `records_created_at_id_idx` | btree `(created_at DESC, id DESC)` | Default list + sort `created_at` kedua arah (backward scan untuk ASC) |
| `records_amount_id_idx` | btree `(amount DESC, id DESC)` | Sort `amount` tanpa filter, kedua arah |
| `records_category_created_at_id_idx` | btree `(category, created_at DESC, id DESC)` | Filter `category` + sort default |
| `records_status_created_at_id_idx` | btree `(status, created_at DESC, id DESC)` | Filter `status` + sort default |
| `records_category_status_created_at_id_idx` | btree `(category, status, created_at DESC, id DESC)` | Filter `category` + `status` + sort default |
| `records_category_status_amount_id_idx` | btree `(category, status, amount DESC, id DESC)` | Filter `category` + `status` + sort `amount` (ditambahkan Stage 9.1; lihat `docs/architecture.md`) |

Jumlah indeks aktual pada `records`: PK `records_pkey` pada `(id)`, 1 unique
btree `records_code_uidx`, **6 btree komposit** (`created_at`, `amount`,
`category+created_at`, `status+created_at`, `category+status+created_at`,
`category+status+amount`), dan 1 GIN trigram `records_name_trgm_idx`.

Prinsip:
- Indeks komposit mengikuti urutan: kolom **equality filter** lebih dulu, lalu
  kolom **sort** (`created_at DESC`), terakhir tiebreaker `id DESC`.
- Tidak membuat indeks untuk setiap kombinasi filter × sort. Kombinasi
  `sort=amount` dengan filter atau `q` diuji dengan `EXPLAIN ANALYZE`;
  indeks komposit/partial hanya ditambahkan bila hasil ukur melewati anggaran.
  Kombinasi `category` + `status` + `sort=amount` telah diukur dan diindeks
  lewat migration `003_records_category_status_amount_index.sql`.
- Rancangan awal membuat seluruh indeks `records` **setelah** `COPY` selesai
  lalu menjalankan `VACUUM (ANALYZE) records`. Implementasi CLI saat ini
  berbeda: `cmd/migrate` menerapkan semua migrasi (`001`–`004`) termasuk
  seluruh indeks, lalu `cmd/seed` hanya memeriksa skema dan memuat data
  bertahap; `cmd/seed` tidak membuat indeks dan tidak menjalankan `VACUUM`.
  Lihat bagian 5 untuk alur aktual.
- Setelah benchmark, indeks yang tidak pernah dipakai `EXPLAIN`/k6 dievaluasi
  untuk dihapus.
- Konfigurasi PostgreSQL tidak diubah agresif. Saran awal: biarkan
  `shared_buffers` default (atau maks 256 MB), `work_mem` 4 MB;
  `maintenance_work_mem` 256 MB hanya diset pada sesi pembuatan indeks.

## 5. Strategi Generator 1.500.000 Data

Direncanakan sebagai command Go `backend/cmd/seed` memakai `pgx` + `CopyFrom`
(tanpa dependency tambahan, tanpa menulis file CSV raksasa).

### Ukuran & Distribusi Data
- Target tepat `1.500.000` baris, ID identity berurutan 1..1.500.000.
- Seed PRNG deterministik (misal seed tetap `42`) agar data bisa diulang.
- `code`: `REC-%07d` (mis. `REC-0000001`) → unik.
- `name`: kombinasi daftar kata sifat + kata benda + nomor urut agar bervariasi
  dan bisa dicari.
- `category`: pilihan dari 8 kategori (merata).
- `status`: `active` 60%, `inactive` 30%, `pending` 10%.
- `amount`: bilangan acak dalam sen, rentang wajar (misal 1.000–50.000.000
  sen = 10,00–500.000,00), dikirim sebagai desimal 2 angka.
- `created_at`: acak dalam rentang 2 tahun dari tanggal dasar tetap, agar
  distribusi urutan tidak identik dengan `id` dan tiebreaker teruji.

### Alur Pemuatan Aktual
1. Terapkan seluruh migrasi dengan `go run ./cmd/migrate`: `001_init.sql`,
   `002_records_indexes.sql`,
   `003_records_category_status_amount_index.sql`, `004_users_rbac.sql`, dan
   `005_page_anchors.sql`. Semua indeks `records` sudah terbentuk pada tahap
   ini.
2. Jalankan generator dengan `SEED_DATABASE_URL` eksplisit:
   - periksa tabel, kolom, dan constraint `records`;
   - jika `--truncate` diberikan (wajib `--confirm-truncate`), jalankan
     `TRUNCATE records RESTART IDENTITY`; jika tabel sudah berisi data tanpa
     `--truncate`, command **gagal** dan meminta truncate eksplisit;
   - stream baris per baris ke buffer batch **5.000 baris** lalu
     `CopyFrom` per batch (commit per batch, ±300 batch untuk 1,5 juta baris);
   - log progres tiap 100.000 baris (bukan per baris);
   - tidak pernah menyimpan 1,5 juta baris di memori.
3. Generator memverifikasi `SELECT count(*) FROM records;` = jumlah target
   (default 1.500.000; hanya saat seeding, bukan di request API). Generator
   tidak membuat indeks dan tidak menjalankan `VACUUM`; ukuran tabel/indeks dan
   `EXPLAIN ANALYZE` diperiksa terpisah saat benchmark.

Catatan historis: rancangan awal memisahkan pembuatan indeks
(`002`/`003`) setelah bulk load dan menjalankan `VACUUM (ANALYZE) records`
secara manual agar `COPY` tidak memelihara indeks sekunder. CLI yang
diimplementasikan menerapkan semua migrasi lebih dulu; jangan mengasumsikan
`cmd/seed` menjalankan langkah indeks atau `VACUUM`.

### Anggaran Memori & Waktu
- Memori generator dominan: batch 5.000 baris (perkiraan beberapa MB termasuk
  buffer `CopyFrom`) + runtime Go; bukan O(1,5 juta).
- Tidak menjalankan satu transaksi raksasa untuk 1,5 juta baris: batch commit
  membatasi WAL/lock dan rollback; kekurangan atomisitas ditangani
  `TRUNCATE` + ulang.
- Generator dijalankan offline (tanpa API/k6 berjalan) agar RAM 4 GB tidak
  dipakai bersamaan. Waktu seeding tidak diklaim sebelum diukur.
- Menghindari: `INSERT` per baris, file SQL berisi 1,5 juta statement, ORM,
  atau menyimpan semua record di slice Go. Catatan historis: rancangan awal
  juga menyarankan `COPY` tanpa indeks sekunder aktif; CLI aktual menerapkan
  indeks terlebih dahulu lewat `cmd/migrate`.

## 6. Pagination, Search, Filter, Sorting & Optimasi Query

### 6.1 Keyset/Cursor Pagination
- Urutan selalu diakhiri tiebreaker `id` searah sort:
  - `created_at desc` → `ORDER BY created_at DESC, id DESC`
  - `created_at asc` → `ORDER BY created_at ASC, id ASC`
  - `amount desc` → `ORDER BY amount DESC, id DESC`
  - `amount asc` → `ORDER BY amount ASC, id ASC`
- Ambil `limit + 1` baris; bila hasil > `limit`, ada halaman berikutnya.
  Kembalikan `limit` baris pertama dan buat `next_cursor` dari baris terakhir
  yang dikembalikan.
- Mode `direction=reverse` membalik arah `ORDER BY` dan predikat keyset untuk
  membaca dari ujung akhir urutan (tanpa cursor) atau ke belakang dari
  `prev_cursor`, lalu service membalik baris agar tampilan tetap forward
  sesuai `sort`/`order`. `has_more_forward`/`has_more_reverse`,
  `next_cursor`, dan `prev_cursor` dihitung dari hasil ini. Halaman terakhir
  dapat diambil langsung dengan `direction=reverse` tanpa cursor dan
  `limit = count % limit` (atau `limit`), tanpa `OFFSET`.
- Predikat cursor memakai row comparison agar cocok dengan indeks komposit:
  - DESC: `(created_at, id) < ($nilai, $id)`
  - ASC: `(created_at, id) > ($nilai, $id)`
  - untuk `amount` gunakan kolom `amount` dengan pola yang sama.
- Contoh query default (first page, tanpa predikat cursor):
```sql
SELECT id, code, name, category, status, amount, created_at
FROM records
ORDER BY created_at DESC, id DESC
LIMIT $1;  -- limit + 1
```
  Halaman berikutnya dengan filter:
```sql
SELECT id, code, name, category, status, amount, created_at
FROM records
WHERE category = $1
  AND status = $2
  AND (created_at, id) < ($3, $4)
ORDER BY created_at DESC, id DESC
LIMIT $5;  -- limit + 1
```
- Jangan menulis `($1 IS NULL OR kolom = $1)` di SQL final; susun fragmen
  `WHERE` secara kondisional dari potongan SQL konstan + argumen parameterized
  agar planner bisa memakai indeks dengan baik.
- Tidak memakai `OFFSET`; halaman dalam tetap `O(limit)` karena langsung
  mencari posisi lewat indeks.
- Cursor: base64url tanpa padding dari JSON versi 2:
```json
{ "v": 2, "sort": "created_at", "order": "desc",
  "ctx": "<base64url SHA-256 dari category, status, q>",
  "value": "2026-05-01T10:20:30.123456Z", "id": 123456 }
```
  `value` berupa string ISO timestamp atau string desimal untuk `amount`.
  `ctx` adalah hash SHA-256 (base64url tanpa padding) dari konteks filter
  `{ category, status, q }` yang sudah dinormalisasi, sehingga cursor hanya
  berlaku untuk filter/search yang sama. Validasi versi, tipe, panjang maks
  512 byte, `sort`/`order` cocok dengan request, dan `ctx` cocok dengan
  konteks request. Nilai cursor hanya dipakai sebagai argumen query
  parameterized. Tidak perlu tanda tangan HMAC karena bukan nilai rahasia;
  jika dimanipulasi hanya mengubah posisi baca dan tetap tervalidasi tipe.

### 6.2 Search
- `q` setelah trim harus 3–100 karakter. Pencarian mencocokkan **kode exact**
  (`code = $q`) **atau substring nama case-insensitive**
  (`name ILIKE '%<q>%' ESCAPE '\'`). Pola nama di-escape di Go (`\`, `%`,
  `_`) dan dikirim sebagai parameter.
- Implementasi menyatukan dua cabang dengan `UNION` (lalu `ORDER BY` dan
  `LIMIT` di query luar) agar cabang kode dapat memakai unique index
  `records_code_uidx` dan cabang nama dapat memakai GIN trigram
  `records_name_trgm_idx`; `UNION` juga menghapus baris yang cocok di kedua
  cabang.
- Kategori bukan bagian dari pencarian `q`; kategori dipilih lewat filter
  `category`. Batas 3–100 karakter dihitung setelah trim.
- Query dengan `q` bisa memakai GIN lalu top-N sort; kinerja istilah umum
  harus diukur (lihat risiko). Hasil pengukuran lanjutan: search warm sekitar
  116 ms, sedangkan search dengan cache disk dingin sekitar 6,2 detik pada
  hardware uji (belum memenuhi target 3 detik untuk kondisi cold-cache).

### 6.3 Filter & Sorting
- Validasi `category` (8 nilai) dan `status` (3 nilai) terhadap whitelist yang
  sama dengan `CHECK` di database.
- Kolom `ORDER BY` dan arah tidak pernah diambil langsung dari input; gunakan
  `switch` ke string SQL konstan.
- Kolom yang dipilih eksplisit (tanpa `SELECT *`), maksimal 100 baris per
  respons.
- Tanpa filter & sort default memakai `records_created_at_id_idx`; filter
  `category`/`status` memakai indeks komposit yang sesuai; sort `amount` tanpa
  filter memakai `records_amount_id_idx`.
- Kombinasi `q`/filter dengan `sort=amount` dapat memakai Bitmap Index Scan +
  Sort top-N. Kombinasi `category` + `status` + `sort=amount` telah diukur
  dengan `EXPLAIN ANALYZE` dan sekarang dilayani indeks
  `records_category_status_amount_id_idx` (migration `003`); kombinasi lain
  (`category` + `amount`, `status` + `amount`) masih memakai
  `records_amount_id_idx` dengan waktu eksekusi di bawah target.

### 6.4 Tanpa Count per Request
- `COUNT(*)` pada 1,5 juta baris (apalagi dengan filter/search) adalah scan
  yang tidak perlu untuk setiap request.
- Respons list hanya berisi `has_more_forward`/`has_more_reverse`,
  `next_cursor`, dan `prev_cursor`; tidak ada `COUNT(*)` per request list.
  Total untuk UI diambil lewat endpoint terpisah `GET /api/v1/records/count`
  yang di-cache in-memory 5 menit per konteks filter. Ukur ulang bila pola
  query berubah.

### 6.5 Pool, Timeout, dan Sumber Daya
- `pgxpool`: `MaxConns=5` (dibatasi maksimal 5), `MinConns=1`,
  `MaxConnIdleTime=5m`,
  `MaxConnLifetime=30m`, `HealthCheckPeriod=1m`. Koneksi tidak boleh tanpa
  batas.
- Timeout request/query via context: handler records memakai guard 3 detik;
  handler dashboard memakai 15 detik untuk agregasi cold; client dashboard
  memakai timeout 25 detik (timeout global Axios tetap 10 detik); HTTP server
  memakai `WriteTimeout` 20 detik agar respons handler tetap sempat ditulis.
  Bila terlampaui, query dibatalkan dan
  dicatat di log — bukan cara memenuhi SLA, hanya perlindungan.
- Data dummy hanya dibaca; tidak ada beban tulis saat API berjalan.
- Agregasi dashboard cold pada hardware uji dapat memakan sekitar 9–15 detik;
  cache 5 menit, prewarm startup, single-flight, dan stale-while-revalidate
  mengurangi biaya request berulang tetapi bukan jaminan latensi cold.
- HTTP server dan frontend produksi berbagi mesin; tutup browser berat saat
  menjalankan k6 agar pengukuran tidak terganggu.
- Payload list maks 100 record relatif kecil; kompresi gzip ditunda sampai
  payload terukur butuh.

### 6.6 Checklist `EXPLAIN (ANALYZE, BUFFERS)`
Wajib diuji pada data 1,5 juta sebelum menyimpulkan performa:
1. Default page 1 dan halaman dalam (cursor setelah ribuan baris) → harus
   `Index Scan` pada `records_created_at_id_idx`, bukan `Seq Scan`, dan waktu
   tidak naik karena kedalaman halaman.
2. `category` + default sort; `status` + default sort; keduanya → indeks
   komposit masing-masing.
3. `sort=amount` ascending/descending tanpa filter → `records_amount_id_idx`.
4. `q` (istilah jarang dan istilah umum) → GIN trigram; catat jika planner
   memilih seq scan/sort besar.
5. `sort=amount` + filter/search → catat rencana aktual; tambah indeks hanya
   jika hasil ukur melewati anggaran.

## 7. Risiko & Hal yang Harus Diukur
- **Search istilah umum**: `ILIKE '%umum%'` bisa cocok ratusan ribu baris;
  GIN membantu menemukan kandidat tetapi sorting tetap mahal. Ukur dengan k6;
  bila perlu batasi UX atau tambah strategi lain berdasarkan data.
- **Search cold-cache**: pengukuran lanjutan pada hardware uji sekitar 116 ms
  saat warm, tetapi sekitar 6,2 detik saat cache disk dingin. Target 3 detik
  tidak boleh diklaim untuk kondisi cold-cache; dokumentasikan sebagai limitasi.
- **Sort amount + filter**: kombinasi `category` + `status` + `amount` sudah
  dilayani indeks `records_category_status_amount_id_idx` (migration `003`);
  kombinasi lain seperti `category` + `amount` dan `status` + `amount` masih
  memakai `records_amount_id_idx` dan telah diukur di bawah target pada
  benchmark yang tercatat. Ukur ulang bila pola query berubah.
- **Dashboard cold aggregation**: agregasi `GROUP BY` pada 1,5 juta record
  dapat memakan sekitar 9–15 detik pada hardware uji saat cache disk dingin.
  Prewarm startup, cache 5 menit, single-flight, dan stale-while-revalidate
  membantu request berulang, tetapi request cold pertama tetap mahal dan
  dibatasi timeout handler 15 detik / client 25 detik.
- **RAM 4 GB**: PostgreSQL + backend + browser + k6 tidak boleh diasumsikan
  lega. Jaga pool kecil, batch seed kecil, dan ukur RSS tiap proses.
- **Waktu seeding/index**: CPU 2 core; pembuatan GIN dan btree pada 1,5 juta
  baris bisa lama. Jangan klaim angka sebelum menjalankan generator.
- **Koneksi psql**: `psql` ke `127.0.0.1:5432` meminta password (autentikasi
  password); kredensial lokal hanya disimpan di environment dan tidak
  di-commit. Catatan perencanaan awal bahwa role/database development belum
  dibuat sudah tidak berlaku.

## 8. Keputusan yang Ditunda
- Ownership/multi-dataset (`datasets` + FK) → hanya jika fitur diminta.
- Refresh token, cookie HttpOnly + CSRF; rate limiting login/register sudah
  diimplementasikan pada Stage 12 (10 request/menit/IP).
- Record CRUD/import CSV, export.
- Indeks tambahan untuk kombinasi `sort=amount` + filter/search di luar
  `category` + `status` + `amount` (menunggu kebutuhan dan hasil ukur baru).
- Total count real-time tanpa cache (count endpoint ter-cache 5 menit sudah tersedia).
- Kompresi gzip dan virtualisasi baris frontend (jika payload/DOM terbukti
  berat).
