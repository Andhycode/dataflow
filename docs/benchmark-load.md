# Benchmark Beban k6 — Stage 11 (Performance & Load Testing)

Tanggal: 21 Desember 2026
Status: **laporan benchmark tervalidasi; skrip `testing/k6/` dan dokumen ini
sudah tercatat di repository.** Semua hasil di bawah adalah hasil aktual yang
dijalankan, bukan estimasi.

## 1. Tujuan

Mengukur ketahanan dan latensi API records pada dataset **1.500.000 record**
dengan beban virtual user (VU) bertahap, memverifikasi target awal **p95 < 3
detik** dan **HTTP failure rate < 1%**, serta mengidentifikasi bottleneck.
Skrip k6 reproduzibel disimpan di `testing/k6/`; kredensial dan JWT tidak
di-commit.

Batasan lingkup (sesuai instruksi): tidak mengubah kode backend/frontend,
schema database, konfigurasi autentikasi, maupun data user. Tujuannya
pengukuran, bukan optimasi kode.

## 2. Environment dan Konfigurasi

| Item | Nilai |
|------|-------|
| OS | Linux Mint 22.3 (kernel 6.8.0), x86_64/amd64 |
| CPU | AMD A4-9125, 2 core online |
| RAM | ±3,2 GiB total (swap 6,4 GiB) |
| PostgreSQL | 16.16, cluster `16/main`, `127.0.0.1:5432` |
| Backend | Go + Gin, biner `backend/bin/api` (build dari source) |
| Database uji | `dataflow_benchmark` (1.500.000 baris `records`, ±665 MB) |
| Instance API benchmark | `http://127.0.0.1:8081` (port terpisah, `DATABASE_URL` → `dataflow_benchmark`) |
| Instance dev (tidak diubah) | `:8080` → `dataflow_dev` (0 record) |
| k6 | v2.4.0 (`~/.local/bin/k6`), binary resmi Grafana |
| `shared_buffers` / `work_mem` | 128 MB / 4 MB (default cluster) |
| Pool DB | `DB_MAX_CONNS=5`, `DB_MIN_CONNS=1` |

Validasi sebelum pengujian:

- `git status` bersih (tidak ada perubahan hilang/stash/untracked sebelum kerja).
- k6 belum terpasang → dipasang binary resmi v2.4.0 (tanpa Docker/sudo).
- `/healthz` :8081 → `200 {"status":"ok","checks":{"database":"ok"}}`.
- Dataset: `SELECT count(*) FROM records` → `1500000` di `dataflow_benchmark`.
- Migrasi: `001_init.sql`, `002_records_indexes.sql`, `003_records_category_status_amount_index.sql`.
- User load-test dibuat **baru** lewat `POST /api/v1/auth/register`
  (`loadtest@example.com`, id 1) di `dataflow_benchmark`. Tidak ada user existing
  yang diubah; DB benchmark awalnya 0 user. Password hanya di file sementara di
  luar repo (mode 600), tidak di-commit.

Konfigurasi runtime (file env sementara di luar repo, mode 600):
`HTTP_ADDR=:8081`, `DATABASE_URL=.../dataflow_benchmark`, JWT secret diambil
dari `.env` (gitignored). Credential k6 lewat environment variable
`BASE_URL`, `EMAIL`, `PASSWORD` — tidak di-hardcode.

## 3. Skenario Pengujian

File: `testing/k6/dataflow-load.js`, runner: `testing/k6/run.sh`.

Dua skenario berjalan bersamaan dalam satu eksekusi k6:

1. **`login`** — `POST /api/v1/auth/login`, arrival rate 1 req/detik, durasi
   sesuai skenario (smoke 20 s, load5 60 s, load10 90 s).
2. **`records`** — `GET /api/v1/records` dengan Bearer token dari `setup()`
   (login sekali, token dipakai semua VU). Setiap iterasi memilih satu dari 6
   profil query dan **menelusuri cursor** sampai `MAX_PAGES` (default 5):
   - `default` — limit 20, `sort=created_at&order=desc`
   - `filter_amount` — `category=electronics&status=active&sort=amount&order=desc`
   - `search_created` — `q=falcon&sort=created_at&order=desc`
   - `cat_status_created_asc` — `category=books&status=pending&sort=created_at&order=asc`
   - `amount_asc` — limit 50, `sort=amount&order=asc`
   - `category_status_amount` — limit 100, `category=home&status=inactive&sort=amount&order=desc`

   Setiap halaman divalidasi (status 200, `data` array, `page.has_more`/
   `next_cursor`), dan dicek tidak ada `id` duplikat saat menelusuri cursor.
   `MAX_PAGES` dibatasi 5 agar tiap iterasi tetap terkendali.

Tahapan (menggunakan `ramping-vus` untuk `records`, `constant-arrival-rate`
untuk `login`):

| Skenario | Ramp `records` | Tahan | Turun | Durasi total | login |
|----------|----------------|-------|-------|--------------|-------|
| `smoke` | 0→1 (10 s), tahan 1 (30 s), →0 (10 s) | | | ~51 s | 20 s |
| `load5` | 0→5 (30 s), tahan 5 (120 s), →0 (30 s) | | | ~3 m | 60 s |
| `load10` | 0→10 (30 s), tahan 10 (180 s), →0 (30 s) | | | ~4 m | 90 s |

Urutan eksekusi: **smoke → periksa → load5 → (cek resource) load10**.
Tidak ada test berjalan bersamaan. Stress ekstrem tidak dijalankan.

Threshold k6:

- `http_req_failed`: `rate<0.01`
- `http_req_duration` (semua): `p(95)<3000`
- `checks`: `rate>0.99`
- `http_req_duration{name:records}`: `p(95)<3000`
- `http_req_duration{name:login}`: `p(95)<1500`

## 4. Perintah Menjalankan Test

```bash
# 1) Pastikan instance benchmark jalan (:8081 → dataflow_benchmark)
cd backend
set -a; . ./.env; set +a
export DATABASE_URL='postgres://USER:PASSWORD@127.0.0.1:5432/dataflow_benchmark?sslmode=disable'
export HTTP_ADDR=:8081
./bin/api &   # atau lewat runner proses yang dipilih
cd ..         # kembali ke repository root untuk runner k6

# 2) Siapkan kredensial (password TIDAK di-commit)
export BASE_URL=http://127.0.0.1:8081
export EMAIL="loadtest@example.com"
export PASSWORD='<password dari penyimpanan aman>'

# 3) Jalankan berurutan dari repository root
./testing/k6/run.sh smoke
./testing/k6/run.sh load5
./testing/k6/run.sh load10   # hanya jika resource masih aman
```

`run.sh` men-set `SCENARIO`, `BASE_URL`, `EMAIL`, `PASSWORD`, `MAX_PAGES`
dan memanggil `k6 run`. Hasil mentah bisa disimpan dengan `--out json=...`
(k6 `run` langsung). Sampel resource (RAM/load/koneksi PG) diamati manual
selama uji.

## 5. Hasil Setiap Skenario (aktual)

### 5.1 Smoke — 1 VU (~51 s)

- Request: 2562, berhasil 2562, gagal 0 (0,00%).
- `checks`: 6138/6138 lolos (100%), termasuk 8 jenis validasi + tanpa duplikat.
- Throughput: ~50 req/s; 529 iterasi; 1 VU (maks 3).

| Metrik | All | login | records |
|--------|----:|------:|--------:|
| Average | 5,88 ms | 121,09 ms | 4,50 ms |
| Median | 2,65 ms | 112,16 ms | 2,62 ms |
| P90 | 5,05 ms | 166,02 ms | 4,93 ms |
| P95 | 6,62 ms | 177,26 ms | 6,21 ms |
| Max | 1,09 s | 204,38 ms | 667,08 ms |

Threshold: semua lulus. Satu outlier records 667 ms (GC) masih jauh
di bawah 3 s.

### 5.2 Load 5 VU (~3 menit)

- Request: 36.851, berhasil 36.851, gagal 0 (0,00%).
- `checks`: 81.058/81.058 lolos (100%).
- Throughput: ~204,5 req/s; 7.418 iterasi; 5 VU records (+ VU login).
- Data diterima: ~238 MB.

| Metrik | All | login | records |
|--------|----:|------:|--------:|
| Average | 8,10 ms | 195,60 ms | 7,79 ms |
| Median | 6,09 ms | 205,91 ms | 6,08 ms |
| P90 | 14,91 ms | 264,33 ms | 14,82 ms |
| P95 | 18,96 ms | 283,91 ms | 18,75 ms |
| Max | 524,58 ms | 367,01 ms | 524,58 ms |

Threshold: semua lulus. records p95 18,75 ms << 3 s. Ini titik beban yang
stabil dan direkomendasikan untuk mesin ini.

### 5.3 Load 10 VU (~4 menit) — di luar kapasitas aman

- Request: 43.960, berhasil 43.955, gagal 5 (0,01%).
- `checks`: 96.685/96.697 lolos (99,98%); 12 check gagal.
- Throughput: ~182,9 req/s; 8.857 iterasi; 10 VU records; 13 `dropped_iterations`.
- Data diterima: ~282 MB.

| Metrik | All | login | records |
|--------|----:|------:|--------:|
| Average | 30,17 ms | 738,57 ms | 28,91 ms |
| Median | 15,57 ms | 329,84 ms | 15,55 ms |
| P90 | 38,55 ms | 1,31 s | 38,29 ms |
| P95 | 49,37 ms | **2,06 s** ✗ | 48,78 ms |
| Max | 23,15 s | 12,86 s | 23,15 s |
| P95 (expected response saja) | 49,31 ms | — | — |

**Kegagalan 5 request (transient):**

1. 2× HTTP **500** (`error_code 1500`, ~5,27–5,72 s) pada `20:25:56` —
   awal ramp-up ke 10 VU — profile `category_status_amount` (page 0) dan
   `search_created` (page 2). Backend mengembalikan 500 bila query melewati
   timeout 3 s (`recordsQueryTimeout`) atau saat saturasi.
2. 3× **`unexpected EOF`** (`error_code 1000`, status 0, ~23 s) pada
   `20:29:19–20:29:20` — masa teardown/berakhir uji.

Saat itu, sampler mencatat **load average memuncaki ~10 pada 2 core** dan
`mem available` turun ke ~255 MiB, meski `pg_active` tetap rendah (1–3) dan
koneksi PG di kapasitas (6 = 5 pool + 1 admin). Artinya bottleneck adalah
**saturasi CPU mesin (2 core)**, bukan konkurensi database. Login (bcrypt)
paling sensitif terhadap CPU → p95 login melonjak ke 2,06 s dan melewati
ambang 1500 ms. Sesuai instruksi ("hentikan jika mesin kehabisan resource",
"10 VUs hanya jika aman"), uji 10 VU **tidak dinyatakan lulus**; 5 VU adalah
beban valid.

## 6. Tabel Metrik Ringkas

| Skenario | VU | Request | Gagal | Error rate | Req/s | Iterasi | Dropped | P95 all | P95 login | P95 records | Threshold |
|----------|---:|-------:|-----:|-----------:|-----:|-------:|--------:|--------:|---------:|-----------:|-----------|
| smoke | 1 | 2.562 | 0 | 0,00% | ~50 | 529 | 0 | 6,62 ms | 177,26 ms | 6,21 ms | Lulus |
| load5 | 5 | 36.851 | 0 | 0,00% | ~204,5 | 7.418 | 0 | 18,96 ms | 283,91 ms | 18,75 ms | Lulus |
| load10 | 10 | 43.960 | 5 | 0,01% | ~182,9 | 8.857 | 13 | 49,37 ms | 2,06 s ✗ | 48,78 ms | Tidak lulus (saturasi CPU) |

Catatan: "P95 all" untuk load10 mencakup 5 request yang gagal/kehabisan
koneksi; pada `expected_response:true` saja, P95 = 49,31 ms dan maks = 12,86 s.

## 7. Analisis Bottleneck

- **Query records sangat cepat dan stabil.** records p95 6–49 ms di semua
  skenario; `EXPLAIN` sudah menunjukkan Index Scan (lihat
  `docs/benchmark-after-index.md`). Endpoint list bukan titik gangguan.
- **Login adalah beban CPU terbesar.** bcrypt + JWT sign per login (1 req/det
  plus login di `setup`). Pada 10 VU dengan CPU 2 core, p95 login naik ke
  2,06 s. Ini batas alami mesin, bukan bug API.
- **Saturasi CPU, bukan DB.** Load average ~10 di 2 core, `pg_active` rendah
  (1–3), koneksi PG di kapasitas. Karena itu 2 request 500 (timeout 3 s) dan
  beberapa EOF terjadi pada transisi/beban puncak, bukan pola kinerja DB.
- **Pagination cursor & kombinasi filter/sort/search** tidak menimbulkan
  kegagalan konsisten; `MAX_PAGES=5` menjaga tiap iterasi ringan.
- **Rekomendasi (bukan perubahan kode):** untuk 10 VUs yang stabil, perlu
  mesin dengan lebih banyak CPU/RAM atau penurunan beban login (mis. login
  rate lebih rendah / token dari `setup`). Pada mesin 2 core ini, 5 VU adalah
  batas aman terukur.

## 8. Perbandingan dengan Target 3 Detik

Target: p95 endpoint list utama < 3000 ms, failure rate < 1%, tanpa error
tidak terduga.

| Skenario | P95 records | < 3 s | Failure rate | < 1% | Kesimpulan |
|----------|-----------:|------|-------------:|------|-----------|
| smoke | 6,21 ms | Ya | 0,00% | Ya | Lulus |
| load5 | 18,75 ms | Ya | 0,00% | Ya | Lulus |
| load10 | 48,78 ms | Ya | 0,01% | Ya | Target latensi/error terpenuhi, **tapi** ada 5 error transient + login p95 2,06 s & saturasi CPU → tidak dinyatakan lulus penuh |

Endpoint list utama memenuhi target p95 < 3 detik di semua skenario, termasuk
10 VU (48,78 ms). Ketidaklulusan load10 bersifat **kondisi mesin** (CPU 2
core penuh, login bcrypt), bukan kegagalan target latensi list.

## 9. Keterbatasan Benchmark (satu mesin lokal)

- Semua komponen (k6, backend, PostgreSQL, terminal/agent) berjalan pada **satu
  mesin 2 core / 3,2 GiB**; beban k6 berbagi CPU dengan proses lain. Load
  average tinggi tidak sepenuhnya hanya dari k6.
- Tidak ada jaringan jarak jauh, TLS, atau proxy production; latensi lokal
  menghapus jitter jaringan dan DNS.
- Dataset dummy determinan 1,5 juta record, distribusi/kategori/status seperti
  generator; pola akses tidak mewakili pola pengguna nyata.
- Throughput/optimasi tidak disetarakan dengan hardware produksi; hasil berlaku
  untuk mesin ini saja.
- Login diukur terpisah (1 req/det) dan tidak mewakili pola login massal.
- `--out json` menghasilkan file besar (ratusan MB); angka ringkas diambil dari
  agregasi k6, bukan dari file mentah yang di-commit.
- Uji 10 VU dihentikan/dinyatakan tidak lulus karena saturasi CPU sesuai
  instruksi, bukan karena endpoint list gagal target.
- Pengujian beban ini tidak mengukur kondisi cold-cache search (sekitar 6,2
  detik pada pengukuran terpisah) maupun dashboard cold aggregation (sekitar
  9–15 detik pada hardware uji). Angka p95 records di sini mewakili skenario
  warm/indexed yang dijalankan k6.

## 10. Validasi dan Kebersihan Repository

- `k6 inspect` valid untuk `smoke` (2 skenario, executor `ramping-vus` dan
  `constant-arrival-rate`, threshold benar).
- Smoke diulang dengan script final: 6138/6138 check lolos, 0 request gagal.
- Tidak ada kredensial/JWT di `testing/k6/`; `run.sh` hanya contoh placeholder
  email. Password disimpan di file sementara di luar repo (mode 600).
- Saat benchmark dijalankan, `testing/` masih berupa file baru dan sengaja
  belum di-commit sesuai instruksi pengujian. Saat ini `testing/k6/` dan
  `docs/benchmark-load.md` sudah tercatat di repository; tidak ada perubahan
  backend/frontend/db pada tahap benchmark ini.
- Tidak ada truncate/hapus data benchmark, tidak ada perubahan data user existing
  (hanya ditambah 1 user load-test di DB benchmark), tidak ada perubahan skema/
  konfigurasi autentikasi.

## 11. Cara Reproduksi Ringkas

Dari repository root:

```bash
export BASE_URL=http://127.0.0.1:8081
export EMAIL="loadtest@example.com"
export PASSWORD='<secret>'
./testing/k6/run.sh smoke    # periksa threshold & checks
./testing/k6/run.sh load5    # beban valid pada mesin ini
# load10 hanya dengan CPU/RAM masih aman; catat load avg & mem saat jalan
```

Catatan: jalankan berurutan, jangan paralel; hentikan jika load average
membengkak atau mem available menurun drastis (seperti pada load10).