# Roadmap DataFlow

Roadmap ini disusun bertahap. Setiap fase harus selesai dan terverifikasi
sebelum lanjut ke fase berikutnya. Fokus: sederhana, native tanpa Docker,
dan mencapai target performa 1,5 juta record ≤ 3 detik.

Rancangan teknis MVP dan database: `docs/mvp-design.md`.

## Fase 0 — Fondasi & Persiapan (sedang berjalan)
- [x] Cek repository dan environment.
- [x] `AGENTS.md`, `docs/architecture.md`, `docs/roadmap.md`.
- [x] Perencanaan MVP, endpoint API, skema database, indeks, strategi
      generator 1,5 juta record, serta pagination/search/filter/sort
      (`docs/mvp-design.md`).
- [x] Verifikasi ketersediaan `pg_trgm` (paket `postgresql-contrib` terpasang;
      ekstensi belum dibuat di database).
- [ ] Pasang `k6` (belum terpasang).
- [ ] Siapkan database dan role PostgreSQL untuk development; kredensial
      disimpan via environment variable (tidak di-commit).
- [ ] Tambahkan `.gitignore` dan `.env.example` saat kode dimulai.

**Kriteria selesai:** keputusan MVP tercatat di dokumen, tool testing lengkap,
database dev siap dipakai.

## Fase 1 — Kerangka Backend & Database
- [ ] Inisialisasi modul Go di `backend/` dengan Gin dan pgx.
- [ ] Konfigurasi environment + koneksi `pgxpool` (pool dibatasi maksimal 5,
      `MaxConns=5`, `MinConns=1`).
- [ ] Migrasi SQL `001_init.sql`: ekstensi `pg_trgm`, tabel `users` dan
      `records`, constraint (tanpa indeks sekunder `records`).
- [ ] Migrasi SQL `002_records_indexes.sql`: unique `code`, 5 indeks btree
      komposit, GIN trigram `name` (diterapkan setelah seed).
- [ ] `GET /healthz`, middleware logging, dan test dasar `go test`.

**Kriteria selesai:** server berjalan lokal, health check OK, koneksi DB
terverifikasi, test dasar lolos.

## Fase 2 — Autentikasi JWT
- [ ] `POST /api/v1/auth/register`: validasi email/password, hash bcrypt,
      normalisasi email lowercase.
- [ ] `POST /api/v1/auth/login`: verifikasi kredensial, terbitkan JWT HS256
      (issuer, `sub`, `iat`, `exp` 1 jam; secret dari env).
- [ ] Middleware JWT + `GET /api/v1/auth/me`.
- [ ] Test autentikasi (register duplikat, login salah, token invalid/expired).

**Kriteria selesai:** endpoint terproteksi menolak tanpa token valid dan
menerima dengan token yang benar; password tidak pernah tersimpan plaintext.

## Fase 3 — Generator 1,5 Juta Record
- [ ] Command Go `backend/cmd/seed`: data dummy deterministik, batch 5.000
      baris via `pgx.CopyFrom`, commit per batch, log progres tiap 100.000.
- [ ] `--truncate` (`TRUNCATE records RESTART IDENTITY`) untuk mengulang bila
      seeding terputus.
- [ ] Terapkan `001_init.sql` → jalankan generator → terapkan
      `002_records_indexes.sql` → `VACUUM (ANALYZE) records`.
- [ ] Verifikasi `count(*) = 1.500.000`, ukuran tabel/indeks, dan waktu/RSS
      proses seeding.

**Kriteria selesai:** tabel `records` berisi tepat 1,5 juta baris dengan
seluruh indeks terbentuk, memakai RAM terbatas (bukan memuat semua baris di
memori).

## Fase 4 — Query API Berperforma
- [ ] `GET /api/v1/records` (Bearer): keyset/cursor pagination, `limit` 1–100,
      tanpa `total`/`COUNT(*)` per request.
- [ ] Search `q` (3–100 karakter, `name ILIKE ...` ter-escape) memakai GIN
      trigram.
- [ ] Filter `category`/`status` dan sort `created_at`/`amount` (asc/desc)
      dengan whitelist + fragmen SQL konstan dan argumen parameterized.
- [ ] Validasi cursor (sort/order cocok, base64url, maks 512 byte) dan format
      error JSON konsisten.
- [ ] `EXPLAIN (ANALYZE, BUFFERS)` untuk query default, halaman dalam, filter,
      search, sort amount, dan kombinasi filter + sort amount.
- [ ] Ukur waktu respons pada data 1,5 juta record.

**Kriteria selesai:** query utama memakai indeks yang direncanakan dan respons
endpoint list berada dalam anggaran menuju target ≤ 3 detik; kombinasi lambat
teridentifikasi beserta rencana optimasinya.

## Fase 5 — Frontend
- [ ] Scaffold React + TypeScript + Vite di `frontend/` (proxy `/api` ke Go).
- [ ] Halaman register/login, simpan token di `sessionStorage`, redirect ke
      halaman record; tangani 401.
- [ ] Tabel record: search ter-debounce, filter kategori/status, sorting
      `created_at`/`amount`, tombol berikutnya/sebelumnya dengan stack cursor
      di memori; reset cursor saat query berubah.
- [ ] Loading/empty/error state sederhana.

**Kriteria selesai:** alur register/login dan penelusuran record dapat dipakai
end-to-end di browser.

## Fase 6 — Validasi Performa (k6)
- [ ] Pasang k6 (prasyarat dari Fase 0).
- [ ] Skenario k6: load, stress, serta query list dengan filter, search, dan
      halaman dalam pada 1,5 juta record.
- [ ] Catat p95/p99 latency, throughput, error rate, dan pemakaian RAM/CPU;
      jalankan tanpa aplikasi berat lain di mesin.
- [ ] Optimasi berdasarkan bottleneck terukur (indeks tambahan, query plan,
      pool, payload).
- [ ] Simpan laporan hasil nyata di dokumentasi.

**Kriteria selesai:** endpoint list utama mencapai p95 < 3 detik pada dataset
1,5 juta record di environment lokal, dengan error rate yang dapat diterima;
hasil nyata terdokumentasi.

## Fase 7 — Pengerasan & Penyelesaian
- [ ] Review keamanan (validasi input, JWT, secret, error handling).
- [ ] Build produksi backend dan frontend; backend Go menyajikan
      `frontend/dist` (same-origin).
- [ ] Jalankan native (systemd/manual) dan dokumentasikan cara menjalankan,
      migrasi, seeding, testing, serta hasil benchmark.
- [ ] Pemeriksaan akhir kesiapan tes PKL.

**Kriteria selesai:** aplikasi dapat dijalankan dari awal sesuai dokumentasi,
semua test lolos, dan laporan performa tersedia.
