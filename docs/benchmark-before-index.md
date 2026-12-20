# Benchmark Baseline Sebelum Indexing

Tanggal: 20 Desember 2026

## Tujuan

Mengukur performa query utama pada tabel `records` berisi 1.500.000 baris
**sebelum** secondary index dibuat. Hasil ini menjadi pembanding untuk
Stage 4 setelah indexing.

## Lingkungan

| Item | Nilai |
|------|-------|
| Database target | `dataflow_benchmark` |
| Validasi target | `SELECT current_database();` → `dataflow_benchmark` |
| PostgreSQL | 16.16 (Ubuntu 16.16-0ubuntu0.24.04.1) |
| Perkiraan jumlah baris | 1.500.000 (`pg_class.reltuples`) |
| Ukuran tabel | 180 MB total, 148 MB heap |
| Ukuran database | 188 MB |
| `shared_buffers` | 128 MB |
| `work_mem` | 4 MB |
| `effective_cache_size` | 4 GB |
| `max_parallel_workers_per_gather` | 2 |
| Index yang ada | Hanya `records_pkey` pada `(id)` |

Koneksi menggunakan `SEED_DATABASE_URL`. Tidak ada fallback ke
`DATABASE_URL`. Connection string dan password tidak ditampilkan.

## Schema `records`

| Kolom | Tipe | Nullable |
|-------|------|----------|
| `id` | `bigint` | tidak |
| `code` | `varchar(32)` | tidak |
| `name` | `varchar(160)` | tidak |
| `category` | `varchar(32)` | tidak |
| `status` | `varchar(16)` | tidak |
| `amount` | `numeric` | tidak |
| `created_at` | `timestamptz` | tidak |

Constraint yang aktif:

- `records_pkey`: PRIMARY KEY `(id)`
- `records_name_not_blank`: `btrim(name) <> ''`
- `records_amount_non_negative`: `amount >= 0`
- `records_category_valid`: 8 kategori (`electronics`, `fashion`, `home`,
  `books`, `sports`, `toys`, `food`, `health`)
- `records_status_valid`: 3 status (`active`, `inactive`, `pending`)

Index yang ada saat benchmark:

```text
records_pkey  CREATE UNIQUE INDEX records_pkey ON public.records USING btree (id)
```

Belum ada secondary index pada `created_at`, `category`, `status`, `amount`,
`name`, maupun `code`.

## Metode

- Semua query dijalankan berurutan, tidak paralel.
- Setiap query memakai `EXPLAIN (ANALYZE, BUFFERS)`.
- Pagination disimulasikan dengan `LIMIT 21` (20 baris + 1 baris penanda
  halaman berikutnya).
- Parameter representatif:
  - kategori: `electronics`
  - status: `active`
  - pencarian nama: `%falcon%`
  - kode exact: `REC-0750000`
- Tidak dilakukan dump tabel, perubahan data, pembuatan index, atau
  `COUNT(*)` berulang.
- Hasil adalah satu kali eksekusi per query. Angka buffer dan waktu dapat
  dipengaruhi cache PostgreSQL/HDD.

## Ringkasan Hasil

| ID | Query | Rencana utama | Planning (ms) | Execution (ms) | Rows | Shared hit | Shared read |
|----|-------|---------------|--------------:|---------------:|-----:|-----------:|------------:|
| Q1 | Data terbaru `created_at DESC, id DESC` | Parallel Seq Scan → Sort top-N → Limit | 2.687 | **5782.643** | 21 | 11.527 | 7.533 |
| Q2 | Filter `category = 'electronics'` | Parallel Seq Scan + filter → Sort top-N → Limit | 0.174 | **731.641** | 21 | 11.623 | 7.437 |
| Q3 | Filter `status = 'active'` | Parallel Seq Scan + filter → Sort top-N → Limit | 0.123 | **2585.454** | 21 | 11.719 | 7.341 |
| Q4 | Filter `category` + `status` | Parallel Seq Scan + filter → Sort top-N → Limit | 0.151 | **580.515** | 21 | 11.815 | 7.245 |
| Q5 | Sort `amount DESC, id DESC` | Parallel Seq Scan → Sort top-N → Limit | 30.153 | **3684.017** | 21 | 11.909 | 7.149 |
| Q6 | Cari nama `ILIKE '%falcon%'` | Parallel Seq Scan + filter → Sort top-N → Limit | 1.935 | **1890.669** | 21 | 12.007 | 7.053 |
| Q7 | Cari `code = 'REC-0750000'` | Parallel Seq Scan + filter → Limit | 0.117 | **257.719** | 1 | 12.015 | 6.957 |

Catatan: `shared hit/read` adalah angka pada node plan utama dan sudah
mencakup aktivitas pekerja paralel. Semua query menggunakan 2 worker paralel
(`Workers Launched: 2`).

## Detail Plan Penting

### Q1 — Pagination data terbaru

- Scan: `Parallel Seq Scan on records`, 500.000 baris per worker.
- Sort: `top-N heapsort`, memory 29 kB per worker.
- `Gather Merge` menggabungkan hasil worker.
- Execution time: **5782.643 ms**.
- Ini query paling lambat karena harus memindai seluruh tabel lalu melakukan
  top-N sort sebelum `LIMIT 21` dapat dipenuhi.

### Q2 — Filter kategori

- Scan: `Parallel Seq Scan on records` dengan filter
  `category = 'electronics'`.
- `Rows Removed by Filter`: 437.500 per worker.
- Sort: `top-N heapsort`, memory 29–30 kB.
- Execution time: **731.641 ms**.

### Q3 — Filter status

- Scan: `Parallel Seq Scan on records` dengan filter `status = 'active'`.
- `Rows Removed by Filter`: 200.000 per worker.
- Sort: `top-N heapsort`, memory 29 kB.
- Execution time: **2585.454 ms**.

### Q4 — Filter kategori dan status

- Scan: `Parallel Seq Scan on records` dengan filter
  `category = 'electronics' AND status = 'active'`.
- `Rows Removed by Filter`: 462.500 per worker.
- Sort: `top-N heapsort`, memory 29 kB.
- Execution time: **580.515 ms**.

### Q5 — Sorting nominal

- Scan: `Parallel Seq Scan on records`, 500.000 baris per worker.
- Sort: `top-N heapsort` pada `amount DESC, id DESC`, memory 29–30 kB.
- Execution time: **3684.017 ms**.

### Q6 — Pencarian nama

- Scan: `Parallel Seq Scan on records` dengan filter
  `name ILIKE '%falcon%'`.
- `Rows Removed by Filter`: 469.023 per worker.
- Sort: `top-N heapsort`, memory 29–30 kB.
- Execution time: **1890.669 ms**.

### Q7 — Pencarian kode exact

- Scan: `Parallel Seq Scan on records` dengan filter
  `code = 'REC-0750000'`.
- `Rows Removed by Filter`: 500.000 per worker.
- Tidak ada index pada `code`, sehingga pencarian exact tetap memindai tabel.
- Execution time: **257.719 ms**, menghasilkan 1 baris.

## SQL Benchmark

Jalankan setelah memastikan target benar:

```sql
SELECT current_database(); -- harus dataflow_benchmark
```

### Q1 — Pagination data terbaru

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, code, name, category, status, amount, created_at
FROM records
ORDER BY created_at DESC, id DESC
LIMIT 21;
```

### Q2 — Filter kategori

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, code, name, category, status, amount, created_at
FROM records
WHERE category = 'electronics'
ORDER BY created_at DESC, id DESC
LIMIT 21;
```

### Q3 — Filter status

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, code, name, category, status, amount, created_at
FROM records
WHERE status = 'active'
ORDER BY created_at DESC, id DESC
LIMIT 21;
```

### Q4 — Filter kategori dan status

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, code, name, category, status, amount, created_at
FROM records
WHERE category = 'electronics' AND status = 'active'
ORDER BY created_at DESC, id DESC
LIMIT 21;
```

### Q5 — Sorting nominal

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, code, name, category, status, amount, created_at
FROM records
ORDER BY amount DESC, id DESC
LIMIT 21;
```

### Q6 — Pencarian nama

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, code, name, category, status, amount, created_at
FROM records
WHERE name ILIKE '%falcon%'
ORDER BY created_at DESC, id DESC
LIMIT 21;
```

### Q7 — Pencarian kode exact

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, code, name, category, status, amount, created_at
FROM records
WHERE code = 'REC-0750000'
LIMIT 21;
```

## Bottleneck yang Ditemukan

1. **Tidak ada index pendukung selain primary key.** Semua query utama
   menggunakan `Parallel Seq Scan` pada 1.500.000 baris.
2. **Pagination dengan `LIMIT 21` belum membantu** karena PostgreSQL tetap
   harus memindai dan mengurutkan seluruh kandidat sebelum menghasilkan 21
   baris teratas.
3. **Q1 dan Q5 melewati target 3 detik** pada baseline:
   - Q1: 5.783 detik
   - Q5: 3.684 detik
4. **Q3 juga mahal** (2.585 detik) karena status `active` mencakup sekitar
   60% data, sehingga filter tidak cukup selektif.
5. **Pencarian `ILIKE '%...%'`** memindai seluruh tabel dan membuang sekitar
   469.000 baris per worker; dibutuhkan index trigram.
6. **Pencarian kode exact** masih memindai tabel karena `code` belum memiliki
   unique index.
7. Buffer read yang besar (sekitar 6.957–7.533 blok per query) menunjukkan
   banyak I/O; pada HDD ini menjadi faktor dominan.

## Kandidat Index Berdasarkan Hasil Aktual

Kandidat berikut **belum dibuat** dan menunggu persetujuan:

| Kebutuhan | Kandidat index |
|-----------|----------------|
| Pagination default `created_at DESC, id DESC` | `records (created_at DESC, id DESC)` |
| Filter kategori + sort default | `records (category, created_at DESC, id DESC)` |
| Filter status + sort default | `records (status, created_at DESC, id DESC)` |
| Filter kategori + status + sort default | `records (category, status, created_at DESC, id DESC)` |
| Sorting `amount DESC, id DESC` | `records (amount DESC, id DESC)` |
| Pencarian nama `ILIKE '%q%'` | GIN trigram `records USING gin (name gin_trgm_ops)` |
| Pencarian kode exact | unique btree `records (code)` |

`pg_trgm` sudah tersedia/diaktifkan oleh migration `001_init.sql`, tetapi GIN
trigram belum dibuat.

## Kesimpulan Baseline

Baseline menunjukkan seluruh query utama masih bergantung pada sequential
scan dan top-N sort. Index komposit untuk pola filter/sort, index `amount`,
GIN trigram untuk pencarian nama, dan unique index untuk `code` adalah
kandidat utama. Implementasi index belum dilakukan pada tahap ini.
