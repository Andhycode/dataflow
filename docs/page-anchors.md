# Direct Page Navigation (Dense Page Anchors)

Dokumen ini menjelaskan lapisan database, CLI builder (Tahap 1), integrasi
backend API (Tahap 2), dan integrasi frontend Records (Tahap 3) untuk Direct
Page Navigation. Backend menerima parameter `page` di `GET /api/v1/records`;
frontend menambahkan satu input nomor halaman di pagination Records yang hanya
aktif pada scope yang sama, sementara pagination cursor/keyset tetap menjadi
mekanisme default dan untuk konteks lain.

## Scope yang didukung

Scope anchor dan direct page hanya:

- dataset **unfiltered** (tanpa `category`, `status`, atau `q`),
- `limit = 20`,
- `sort = created_at`,
- `order = desc`,
- arah `forward` (bukan `direction=reverse`).

Kombinasi lain, termasuk `sort=amount`, filter, pencarian, limit lain, dan
`direction=reverse`, ditolak dengan HTTP `400` dan **tidak** fallback diam-diam
ke cursor atau `OFFSET`. Anchor halaman 1 tidak disimpan; anchor halaman `N`
(`N >= 2`) menyimpan cursor v2 dari record terakhir halaman `N - 1`.

## Migration

Dari direktori `backend/`:

```bash
go run ./cmd/migrate
```

Runner menerapkan `005_page_anchors.sql` setelah migrasi sebelumnya dan
mencatatnya di `schema_migrations`. Tabel baru:

- `page_anchor_generations` — metadata konteks, state generation, jumlah record,
  jumlah anchor, dan timestamp build.
- `page_anchors` — pasangan `(generation_id, page_number)` dengan cursor
  boundary. Primary key `(generation_id, page_number)` menjadi indeks lookup.

`records` dan indeksnya tidak diubah.

### Rollback manual

Runner migrasi hanya menerapkan arah up. Down SQL tersedia di
`migrations/down/005_page_anchors.sql`; jalankan hanya bila memang ingin
menghapus tabel anchor, lalu hapus catatan migrasi agar bisa diterapkan ulang:

```bash
psql "$DATABASE_URL" -f migrations/down/005_page_anchors.sql
psql "$DATABASE_URL" -c "DELETE FROM schema_migrations WHERE version = '005_page_anchors.sql';"
```

## Menjalankan anchor builder

Builder memakai `ANCHOR_DATABASE_URL` secara eksplisit, tidak membaca `.env`,
dan tidak punya fallback ke `DATABASE_URL`. Flag `--database` wajib dan
sekaligus menjadi pengaman target:

- `--database benchmark` mewajibkan `current_database()` = `dataflow_benchmark`.
- `--database test` mewajibkan `current_database()` = `dataflow_test`.
- Database lain, termasuk `dataflow_dev`, ditolak. Koneksi yang tidak cocok
  dengan flag akan gagal sebelum builder membuat generation.

Dari `backend/`:

```bash
ANCHOR_DATABASE_URL='postgres://dataflow:change-me@127.0.0.1:5432/dataflow_benchmark?sslmode=disable' \
  go run ./cmd/anchor-builder --database benchmark --limit 20 --sort created_at --order desc
```

Builder hanya membaca records per batch dengan keyset predicate yang sama
dengan list query, tanpa `OFFSET`, lalu membagikan anchor setiap 20 record.
Batch anchor ditulis dengan `CopyFrom`; hanya satu koneksi database yang
dipegang (pool maksimum 1) dan proses berjalan serial dengan advisory lock per
konteks. Log progres dicetak setiap 100.000 record; hasil akhir menampilkan
generation, jumlah record/halaman/anchor, durasi, dan ukuran storage.

## Generation aktif dan rebuild

Generation baru dibuat dengan state `building`. Penulisan anchor bertahap
memakai generation tersebut, sedangkan generation `active` lama tetap utuh.
Pada transaksi publikasi terakhir, generation lama diubah menjadi `retired`,
generation baru menjadi `active`, lalu generation retired untuk konteks yang
sama dihapus. Build yang gagal atau dibatalkan akan menghapus generation
`building` beserta anchor staging-nya; sisa `building` akibat proses mati
dibersihkan pada build berikutnya untuk konteks yang sama.

Cek generation aktif:

```sql
SELECT id, sort, "order", filter_category, filter_status, filter_query,
       page_limit, record_count, anchor_count, started_at, activated_at
FROM page_anchor_generations
WHERE state = 'active';

SELECT count(*)
FROM page_anchors
WHERE generation_id = (
    SELECT id FROM page_anchor_generations WHERE state = 'active' LIMIT 1
);
```

Rebuild cukup dengan menjalankan ulang command builder yang sama. Setiap run
sukses menghasilkan generation baru dan hanya satu generation `active` per
konteks (dijaga unique partial index). Rebuild bersifat manual; anchor adalah
snapshot data saat build. Belum ada invalidasi otomatis untuk perubahan
records karena endpoint CRUD/import record memang belum tersedia.

## API Direct Page (Tahap 2)

Endpoint `GET /api/v1/records` menerima parameter opsional `page` (integer
positif) bersama parameter list yang sudah ada. Format respons tidak berubah:
`{ data, page: { limit, has_more_forward, has_more_reverse, next_cursor,
prev_cursor } }`. `next_cursor`/`prev_cursor` tetap cursor keyset v2, bukan nomor
halaman.

Contoh request:

```http
GET /api/v1/records?page=500&limit=20&sort=created_at&order=desc
Authorization: Bearer <token>
```

Perilaku:

- `page=1` memakai keyset normal (`List` tanpa anchor). Parameter konteks
  tetap wajib memenuhi scope direct page.
- `page>=2` me-resolve cursor anchor halaman tersebut dari generation `active`,
  lalu meneruskan cursor hasil `DecodeCursor` ke `Service.List`/query keyset
  yang sama persis dengan pagination cursor biasa. Tidak ada query pagination
  kedua dan tidak ada `OFFSET`, `ROW_NUMBER`, atau materialisasi seluruh
  records.
- `page` harus integer positif dalam format digit desimal murni. Nilai kosong
  eksplisit (`?page=`), `0`, negatif, desimal (`2.5`), non-numerik, tanda `+`,
  spasi, nilai duplikat (`page=2&page=3`), dan overflow ditolak `400`.
- `page` dan `cursor` saling eksklusif; `?page=2&cursor=...` atau
  `?page=1&cursor=` ditolak `400`.
- `page` dengan `limit` selain 20, `sort` selain `created_at`, `order` selain
  `desc`, `direction` selain `forward`, atau `category`/`status`/`q` terisi
  ditolak `400`. `page=75001` pada 1.500.000 record (75.000 halaman) ditolak
  `400` karena melewati total halaman dari metadata generation `active`.
- `page` juga tervalidasi di `ListParams.Validate` sehingga service yang
  dipanggil langsung tetap menolak kombinasi tidak valid.

Pemetaan error (format tetap `{"error":{"code","message"}}`, tanpa detail
internal/SQL/connection string):

| Kondisi | HTTP | `code` |
|---|---:|---|
| Parameter `page`/kombinasi `page`+`cursor`/konteks tidak didukung | 400 | `VALIDATION_ERROR` |
| `page` melewati total halaman generation aktif | 400 | `VALIDATION_ERROR` |
| Generation `active` untuk konteks tidak tersedia | 503 | `PAGE_GENERATION_UNAVAILABLE` |
| Anchor halaman tujuan tidak ditemukan | 503 | `PAGE_ANCHOR_NOT_FOUND` |
| Cursor anchor rusak/tidak cocok konteks | 503 | `PAGE_ANCHOR_INVALID` |
| Metadata generation tidak konsisten (`record_count`/`anchor_count`) | 503 | `PAGE_GENERATION_INVALID` |
| Kegagalan database internal lain | 500 | `INTERNAL_ERROR` |

### Konsistensi generation dan anchor

Resolver mengambil generation `active` dan anchor tujuan dalam **satu
statement** `SELECT` dengan `LEFT JOIN page_anchors ... AND a.page_number = $7`
dan filter konteks (`sort`, `order`, filter, `page_limit`). Satu snapshot
statement menjamin keduanya berasal dari generation yang sama: transaksi
publikasi rebuild mengganti generation lama (`retired` + dihapus) dan generation
baru (`active`) secara atomik, sehingga pembaca melihat kondisi lama utuh atau
kondisi baru utuh, bukan campuran.

Sebelum cursor anchor dipakai, resolver memvalidasi:

- `state = 'active'`, `generation_id > 0`, dan seluruh kolom konteks sama
  dengan request;
- `record_count >= 0` dan `anchor_count` sesuai rumus
  `total_pages = ceil(record_count / 20)` serta
  `anchor_count = max(total_pages - 1, 0)`;
- `page <= total_pages` (bila lebih besar → error validasi 400 sebelum lookup
  anchor dianggap hilang);
- cursor ada dan lolos `DecodeCursor` dengan versi v2, sort/order, dan hash
  konteks `category`/`status`/`q` yang cocok.

Anchor menyimpan cursor record terakhir halaman `N - 1`; query keyset
berikutnya memakai predikat `(created_at, id) < (cursor_value, cursor_id)`,
sehingga halaman `N` dimulai tepat setelah record terakhir halaman `N - 1`
tanpa bergeser atau melewatkan record. Rebuild bersifat manual dan snapshot;
tidak ada invalidasi otomatis karena records belum memiliki CRUD.

## Frontend Direct Page (Tahap 3)

Frontend hanya mengubah halaman Records dan helper/service terkait; backend,
migration, dan kontrak API tidak berubah. Integrasi memakai satu input ringkas
di footer pagination (`Halaman [ input ] dari total`) tanpa tombol Go/Apply.
Enter mengirim form, Escape mengembalikan input ke halaman aktif, dan input
dinonaktifkan saat request berjalan atau saat konteks tidak didukung. Validasi
klien menolak input kosong, nol, negatif, desimal, non-numerik, total belum
tersedia, dan nomor di atas total halaman dengan feedback inline `role="alert"`.

Direct page hanya aktif untuk konteks `limit=20`, `sort=created_at`,
`order=desc`, tanpa `category`/`status`/`q`, dan search field kosong. Untuk
`N >= 2`, request mengirim `page=N` tanpa `cursor`; halaman 1 tetap memakai
mekanisme keyset normal. Di luar scope tersebut input disabled dan tidak ada
request `page` yang dikirim. Query key membedakan descriptor direct page dari
descriptor cursor (`page` vs `cursor`).

State pagination tetap memakai satu struktur `{ filterKey, pages, pageNumber,
totalPages }`; descriptor direct page menyimpan `page`, lalu `Berikutnya` dan
`Sebelumnya` memakai `next_cursor`/`prev_cursor` dari respons halaman tersebut,
`Pertama` kembali ke halaman 1 normal, dan `Terakhir` tetap reverse keyset.
Perubahan filter/search/sort mereset pagination dan draft; request direct page
yang masih berjalan dibatalkan dan hasil basi diabaikan. Jika request gagal,
halaman aktif terakhir dipertahankan, input kembali ke halaman tersebut, dan
pesan error API tampil inline.

Test frontend (`npm test`) di `frontend/tests/records.test.mjs` mencakup
parameter `page` tanpa `cursor`, pemisahan query key, transisi state
direct/Next/Previous/First/Last dan regresi cursor, reset konteks, seluruh
validasi input, sinkronisasi input saat loading/sukses/gagal, Escape, race dan
pembatalan loader, markup tanpa tombol Go, serta status disabled di luar scope.

## Pengujian

Unit test (`go test ./...`, `go test -race ./...`) mencakup:

- `internal/records/page_access_test.go`: parsing `page` (absen, 1, 2, 500,
  10000, 75000, 0, negatif, desimal, non-numerik, kosong eksplisit, duplikat),
  penolakan `page`+`cursor`, validasi konteks (`limit`/sort/order/filter/q/
  direction), bentuk query anchor satu statement, dan validasi metadata
  `record_count`/`anchor_count`/halaman.
- `internal/httpapi/records_page_test.go`, `records_test.go`: handler
  meneruskan `page`, menolak parameter tidak valid sebelum service, serta
  pemetaan semua kode error aman di atas.

Integration test hanya berjalan bila `TEST_DATABASE_URL` diatur dan database
bernama `dataflow_test`; test memakai schema sementara dan tidak menyentuh
database lain:

- `internal/records/page_access_integration_test.go`: direct page cocok dengan
  referensi keyset sequential halaman 1..N (termasuk tie `created_at`), batas
  halaman terakhir dan `page` melewati total, error generation tidak
  tersedia/tidak aktif, anchor hilang, cursor rusak, metadata tidak konsisten,
  rebuild bersamaan (pembaca paralel + 8 rebuild), serta dataset 1.500.000
  record untuk halaman 2/500/10000/75000 (20 record, urutan, batas 500/501,
  halaman terakhir, `page=75001` ditolak).
- `internal/httpapi/records_direct_page_integration_test.go`: endpoint HTTP
  direct page dengan teks respons/data records, perbandingan identik dengan
  halaman 2 lewat `next_cursor`, halaman terakhir, semua error validasi, dan
  error snapshot tanpa kebocoran detail internal.
- Regresi existing: keyset forward/reverse, `direction=reverse`/First/Next/
  Previous/Last, search/filter/sort, dan `/api/v1/records/count` tetap lulus.
- Frontend `npm test`: lihat bagian Frontend Direct Page (Tahap 3) di atas
  untuk cakupan test Node/Vite pada `frontend/tests/records.test.mjs`.

Contoh menjalankan integration test (dari `backend/`, database test saja):

```bash
TEST_DATABASE_URL='postgres://user:password@127.0.0.1:5432/dataflow_test?sslmode=disable' \
  go test ./internal/records ./internal/httpapi -run Integration -v
```

## Hasil validasi Tahap 1 pada `dataflow_benchmark`

Diukur sekali pada 28 Desember 2026 dengan PostgreSQL 16.16, 1.500.000 record,
`shared_buffers=128MB`, `work_mem=4MB`, CPU 2 core, RAM sekitar 3,2 GiB.
Binary hasil `go build ./cmd/anchor-builder` dijalankan dengan argumen
`--database benchmark --limit 20 --sort created_at --order desc` di bawah
`/usr/bin/time -v` untuk mengukur RSS; builder internal mencatat durasinya.

| Metrik | Hasil aktual |
|---|---:|
| Record diproses | 1.500.000 |
| Total halaman (`limit=20`) | 75.000 |
| Anchor | 74.999 (halaman 2–75.000) |
| Duplikat anchor | 0 |
| Durasi builder | 12,172 detik (wall termasuk startup 12,22 detik) |
| Peak RSS proses | 15.660 KiB (~15,3 MiB) |
| Koneksi database aktif saat sampling | 1 koneksi builder |
| Storage `page_anchors` | 19 MB (heap 17 MB, index 2.320 kB) |
| Storage `page_anchor_generations` | 40 kB |
| Ukuran database | 665 MB → 684 MB |

Lookup generation aktif dan anchor tidak tumbuh mengikuti nomor halaman:

- Lookup generation aktif: sebelum `ANALYZE` memakai `Index Scan` pada unique
  partial index, sekitar 0,06 ms, 2 buffer. Setelah `ANALYZE`, tabel generation
  yang hanya berisi satu baris dapat dipilih planner sebagai `Seq Scan` (tetap
  1 buffer, sekitar 0,03 ms).
- Lookup anchor halaman 500/10.000/75.000: sekitar 0,12–0,17 ms, 4–5 buffer,
  selalu memakai indeks primary key `page_anchors_pkey` (setelah `ANALYZE`
  berupa `Index Scan`; sebelum `ANALYZE` planner sempat memakai `Bitmap Heap
  Scan` pada primary key yang sama).

Tidak ada `OFFSET` pada query builder maupun query lookup, dan tidak ada
materialisasi seluruh dataset di memori aplikasi.

## Hasil validasi Tahap 2 pada `dataflow_benchmark`

Diverifikasi pada 28 Desember 2026 terhadap API hasil `go build ./cmd/api`
yang berjalan di `127.0.0.1:18080` menunjuk database `dataflow_benchmark`
(generation `active` id=1, 1.500.000 record, 74.999 anchor), tanpa load test
penuh. Setiap halaman diukur 5 kali setelah 1 warmup.

| Halaman | HTTP | Jumlah records | Waktu min / median / max |
|---:|---:|---:|---|
| `page=2` | 200 (5/5) | 20 | 3,87 / 4,15 / 26,83 ms |
| `page=500` | 200 (5/5) | 20 | 2,98 / 4,33 / 4,59 ms |
| `page=10000` | 200 (5/5) | 20 | 3,00 / 3,21 / 4,22 ms |
| `page=75000` | 200 (5/5) | 20 | 2,87 / 2,87 / 3,46 ms |

Konsistensi yang diverifikasi:

- Setiap halaman berisi 20 record unik terurut `(created_at DESC, id DESC)`;
  record pertama setiap halaman adalah record tepat setelah boundary halaman
  sebelumnya (dicek dengan query SQL berbasis `(created_at, id) <`).
- `page=2` identik dengan halaman 2 yang diambil lewat `next_cursor` halaman 1
  (data dan metadata pagination sama).
- `page=75000` adalah halaman terakhir yang benar (record terakhir adalah
  record tertua; `has_more_forward=false`, `next_cursor=""`,
  `has_more_reverse=true`, `prev_cursor` terisi).
- `page=75001` mengembalikan HTTP `400` `VALIDATION_ERROR` dengan pesan
  `page melebihi total halaman` (tidak memanggil query records).

Query plan (`EXPLAIN (ANALYZE, BUFFERS)`) setelah `ANALYZE`:

- Lookup generation + anchor halaman 500: `Execution Time: 0.180 ms`,
  `shared hit=4`. Tabel generation (1 baris) `Seq Scan` 1 buffer; anchor
  memakai `Index Scan using page_anchors_pkey` dengan
  `Index Cond: ((generation_id = g.id) AND (page_number = 500))`.
- Query keyset records setelah cursor anchor halaman 500: `Execution Time:
  0.287 ms`, `shared hit=24`, memakai `Index Scan using records_created_at_id_idx`
  dengan `Index Cond: (ROW(created_at, id) < ROW(...))` dan `Limit` 21 baris.
- Tidak ada `OFFSET` di kedua query.
