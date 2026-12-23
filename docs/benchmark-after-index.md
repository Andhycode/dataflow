# Benchmark Setelah Indexing (Post-Index)

Tanggal: 20 Desember 2026 — dijalankan **sebelum** migration
`003_records_category_status_amount_index.sql` ditambahkan.

## Tujuan

Mengukur performa tujuh query utama pada tabel `records` berisi 1.500.000
baris **setelah** tujuh secondary index dari migration
`002_records_indexes.sql` diterapkan, lalu membandingkannya dengan hasil
baseline di `docs/benchmark-before-index.md`.

Benchmark ini hanya mencakup query `SELECT` satuan dengan `EXPLAIN (ANALYZE,
BUFFERS)` pada kondisi cache yang tidak dikontrol ketat. Hasilnya bukan bukti
latensi end-to-end HTTP, bukan benchmark konkurensi, dan bukan pengukuran
cold-cache. Setelah benchmark ini, migration `003` menambahkan indeks
`records_category_status_amount_id_idx` untuk kombinasi filter `category` +
`status` + sort `amount`; indeks tersebut tidak termasuk angka di dokumen ini.

## Lingkungan dan Validasi

| Item | Nilai |
|------|-------|
| Database target | `dataflow_benchmark` |
| Validasi target | `SELECT current_database();` → `dataflow_benchmark` |
| `schema_migrations` | `001_init.sql`, `002_records_indexes.sql` tercatat (migration 003 belum ada saat benchmark) |
| PostgreSQL | 16.16 (Ubuntu 16.16-0ubuntu0.24.04.1) |
| Perkiraan jumlah baris | 1.500.000 |
| Index yang tersedia | `records_pkey` + 7 index dari migration 002 (belum termasuk index migration 003) |
| `shared_buffers` | 128 MB |
| `work_mem` | 4 MB |
| `effective_cache_size` | 4 GB |
| `max_parallel_workers_per_gather` | 2 |

Index secondary yang aktif: `records_code_uidx`,
`records_created_at_id_idx`, `records_amount_id_idx`,
`records_category_created_at_id_idx`, `records_status_created_at_id_idx`,
`records_category_status_created_at_id_idx`, dan `records_name_trgm_idx`.

Koneksi menggunakan `SEED_DATABASE_URL`; tidak ada fallback ke
`DATABASE_URL`. Connection string dan password tidak ditampilkan.

## Metode

- Validasi `current_database()` dan `schema_migrations` dilakukan sebelum
  benchmark.
- Semua query dijalankan **berurutan dalam satu sesi**, tidak paralel.
- Setiap query memakai `EXPLAIN (ANALYZE, BUFFERS)`.
- Query, parameter, filter, sorting, dan `LIMIT 21` sama persis dengan
  baseline:
  - kategori: `electronics`
  - status: `active`
  - pencarian nama: `%falcon%`
  - kode exact: `REC-0750000`
- Tidak ada perubahan data, schema, index, migration, konfigurasi, maupun
  backend.
- Tidak dilakukan `VACUUM FULL`, `REINDEX`, atau perubahan konfigurasi
  PostgreSQL.
- Hasil adalah satu kali eksekusi per query; waktu dapat dipengaruhi cache
  PostgreSQL/HDD. Cache tidak dikosongkan atau dipanaskan secara eksplisit
  sebelum pengukuran, sehingga angka di sini tidak boleh ditafsirkan sebagai
  jaminan cold-cache atau latensi API end-to-end.
- Tidak ada pengukuran HTTP terhadap backend Go, konkurensi, atau pembebanan
  k6 pada dokumen ini; pengukuran beban terpisah ada di
  `docs/benchmark-load.md`.

## Ringkasan Hasil Setelah Index

| ID | Query | Scan utama | Planning (ms) | Execution (ms) | Rows | Shared hit | Shared read |
|----|-------|------------|--------------:|---------------:|-----:|-----------:|------------:|
| Q1 | Data terbaru `created_at DESC, id DESC` | Index Scan `records_created_at_id_idx` | 63.166 | **17.872** | 21 | 10 | 14 |
| Q2 | Filter `category = 'electronics'` | Index Scan `records_category_created_at_id_idx` | 0.352 | **80.411** | 21 | 11 | 13 |
| Q3 | Filter `status = 'active'` | Index Scan `records_status_created_at_id_idx` | 0.227 | **11.404** | 21 | 19 | 5 |
| Q4 | Filter `category` + `status` | Index Scan `records_category_status_created_at_id_idx` | 0.347 | **0.467** | 21 | 15 | 9 |
| Q5 | Sort `amount DESC, id DESC` | Index Scan `records_amount_id_idx` | 0.232 | **20.594** | 21 | 6 | 18 |
| Q6 | Cari nama `ILIKE '%falcon%'` | Index Scan `records_created_at_id_idx` + Filter | 2.380 | **153.634** | 21 | 201 | 168 |
| Q7 | Cari `code = 'REC-0750000'` | Index Scan `records_code_uidx` | 0.203 | **27.634** | 1 | 1 | 3 |

Semua query menggunakan **Index Scan**, bukan `Parallel Seq Scan`. Tidak ada
query yang memilih `Parallel Seq Scan` meskipun ketujuh index tersedia.

## Perbandingan Sebelum dan Sesudah Index

| ID | Execution sebelum (ms) | Execution sesudah (ms) | Penurunan waktu | Percepatan | Target < 3000 ms |
|----|-----------------------:|-----------------------:|----------------:|-----------:|------------------|
| Q1 | 5782.643 | 17.872 | **99.69%** | 323.56x | Tercapai |
| Q2 | 731.641 | 80.411 | **89.01%** | 9.10x | Tercapai |
| Q3 | 2585.454 | 11.404 | **99.56%** | 226.71x | Tercapai |
| Q4 | 580.515 | 0.467 | **99.92%** | 1243.07x | Tercapai |
| Q5 | 3684.017 | 20.594 | **99.44%** | 178.89x | Tercapai |
| Q6 | 1890.669 | 153.634 | **91.87%** | 12.31x | Tercapai |
| Q7 | 257.719 | 27.634 | **89.28%** | 9.33x | Tercapai |

Perbandingan planning time:

| ID | Planning sebelum (ms) | Planning sesudah (ms) |
|----|----------------------:|----------------------:|
| Q1 | 2.687 | 63.166 |
| Q2 | 0.174 | 0.352 |
| Q3 | 0.123 | 0.227 |
| Q4 | 0.151 | 0.347 |
| Q5 | 30.153 | 0.232 |
| Q6 | 1.935 | 2.380 |
| Q7 | 0.117 | 0.203 |

Planning Q1 pada run ini lebih tinggi (63.166 ms), tetapi execution time
tetap 17.872 ms dan jauh di bawah target. Secara keseluruhan execution time
turun drastis karena akses data beralih dari pemindaian seluruh tabel dan
sorting top-N menjadi index scan terurut.

### Perubahan Akses Data

- Baseline: seluruh query menggunakan `Parallel Seq Scan` pada 1.500.000
  baris, dengan sekitar 6.957–7.533 shared read per query.
- Setelah indexing: seluruh query menggunakan index dan shared read turun
  menjadi 3–168 blok (Q6 tertinggi).
- Q1 dan Q5 yang sebelumnya melewati target 3 detik kini masing-masing
  17.872 ms dan 20.594 ms.
- Q6 tetap menjadi query dengan execution time tertinggi (153.634 ms), tetapi
  sudah turun 91.87% dan berada jauh di bawah 3 detik.

## Detail Plan Penting

### Q1 — Pagination data terbaru

- `Index Scan using records_created_at_id_idx`
- Tidak ada node `Sort`; urutan index langsung memenuhi
  `ORDER BY created_at DESC, id DESC`.
- `LIMIT 21` berhenti setelah 21 baris dari index.
- Buffers: `shared hit=10 read=14`.
- Execution time: **17.872 ms**.

### Q2 — Filter kategori

- `Index Scan using records_category_created_at_id_idx`
- `Index Cond: ((category)::text = 'electronics'::text)`
- Urutan index memenuhi sorting default tanpa `Sort` terpisah.
- Buffers: `shared hit=11 read=13`.
- Execution time: **80.411 ms**.

### Q3 — Filter status

- `Index Scan using records_status_created_at_id_idx`
- `Index Cond: ((status)::text = 'active'::text)`
- Status `active` mencakup sekitar 60% data, tetapi index tetap memberikan
  akses terurut dan `LIMIT 21` terpenuhi lebih cepat.
- Buffers: `shared hit=19 read=5`.
- Execution time: **11.404 ms**.

### Q4 — Filter kategori dan status

- `Index Scan using records_category_status_created_at_id_idx`
- `Index Cond: (((category)::text = 'electronics'::text) AND ((status)::text = 'active'::text))`
- Kombinasi filter lebih selektif dan urutan index sesuai sorting.
- Buffers: `shared hit=15 read=9`.
- Execution time: **0.467 ms**.

### Q5 — Sorting nominal

- `Index Scan using records_amount_id_idx`
- Urutan index `(amount DESC, id DESC)` langsung memenuhi `ORDER BY`.
- Tidak ada `Sort`; `LIMIT 21` berhenti setelah 21 baris.
- Buffers: `shared hit=6 read=18`.
- Execution time: **20.594 ms**.

### Q6 — Pencarian nama `ILIKE '%falcon%'`

- Plan aktual: `Index Scan using records_created_at_id_idx` dengan
  `Filter: ((name)::text ~~* '%falcon%'::text)`.
- `Rows Removed by Filter: 344`, menghasilkan 21 baris.
- Planner **tidak** memilih `records_name_trgm_idx` untuk query ini.
- Pilihan planner wajar untuk bentuk query ini: `ORDER BY created_at DESC, id DESC`
  dengan `LIMIT 21` dapat dipenuhi dengan menelusuri index `created_at` dari
  data terbaru sambil memfilter nama, dan hanya melewati 344 baris sebelum
  menemukan 21 kecocokan. GIN trigram akan menemukan kecocokan lebih dulu,
  tetapi tetap memerlukan pengurutan untuk `ORDER BY` dan `LIMIT`.
- Buffers: `shared hit=201 read=168`.
- Execution time: **153.634 ms**.
- Catatan: untuk kata kunci yang sangat jarang atau page yang lebih dalam,
  planner dapat memilih jalur berbeda; benchmark ini hanya mewakili
  `%falcon%` pada page pertama.

### Q7 — Pencarian kode exact

- `Index Scan using records_code_uidx`
- `Index Cond: ((code)::text = 'REC-0750000'::text)`
- Index unique langsung menemukan satu baris tanpa scan tabel.
- Buffers: `shared hit=1 read=3`.
- Execution time: **27.634 ms**.

## Target Execution Time < 3 Detik

Pada run tunggal ini, seluruh tujuh query **mencapai target**:

| Query | Execution (ms) | Status |
|-------|---------------:|--------|
| Q1 | 17.872 | Tercapai |
| Q2 | 80.411 | Tercapai |
| Q3 | 11.404 | Tercapai |
| Q4 | 0.467 | Tercapai |
| Q5 | 20.594 | Tercapai |
| Q6 | 153.634 | Tercapai |
| Q7 | 27.634 | Tercapai |

Execution time tertinggi pada run ini adalah Q6 sebesar **153.634 ms**, masih
jauh di bawah batas 3.000 ms. Status "tercapai" di atas berlaku untuk angka
`EXPLAIN` run tunggal ini, bukan untuk semua kondisi cache atau beban.

## Keterbatasan dan Pengukuran Cold-Cache

- Single execution per query tidak mengukur variasi cache, disk dingin,
  konkurensi, koneksi HTTP, parsing JSON, atau overhead middleware/auth.
- Q6 (pencarian nama) pada run ini memakai index `created_at` + filter, bukan
  GIN trigram; hasilnya hanya mewakili pola `%falcon%` di halaman pertama.
- **Search warm** pada pengukuran lanjutan di dataset dan hardware uji sekitar
  **116 ms**, sedangkan **search dengan cache disk dingin sekitar 6,2 detik**.
  Angka cold-cache tersebut **tidak memenuhi target 3 detik** dan tidak dapat
  disimpulkan dari tabel `EXPLAIN` di atas.
- Benchmark ini tidak mengukur endpoint dashboard. Agregasi dashboard cold
  diukur terpisah pada `docs/architecture.md` dan dapat memakan sekitar 9–15
  detik pada hardware uji.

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

## Kesimpulan

- Ketujuh query utama beralih dari `Parallel Seq Scan` ke `Index Scan` pada
  run benchmark sebelum migration 003 ini.
- Execution time seluruh query turun antara **89.01%** dan **99.92%**.
- Pada run tunggal ini seluruh query berada di bawah target 3 detik;
  execution time tertinggi adalah 153.634 ms pada Q6.
- Q6 tidak memakai index GIN trigram karena planner memilih index
  `created_at` yang mendukung urutan dan `LIMIT 21`; pilihan ini tetap
  mencapai target pada run ini.
- Untuk kondisi cold-cache, pengukuran lanjutan mencatat search sekitar 6,2
  detik (warm sekitar 116 ms); klaim target 3 detik tidak berlaku untuk
  cold-cache search.
- Tidak ada perubahan database, data, schema, index, migration, backend,
  atau konfigurasi pada tahap benchmark ini.
