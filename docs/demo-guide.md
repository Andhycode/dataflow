# Panduan Demo DataFlow

Dokumen ini berisi langkah-langkah untuk mendemonstrasikan aplikasi DataFlow,
termasuk persiapan, urutan demo, endpoint utama, dan troubleshooting.

Tidak ada password, JWT, atau secret yang dicantumkan di dokumen ini.

## 1. Persiapan Sebelum Demo

### Prasyarat
- PostgreSQL 16 berjalan di `127.0.0.1:5432`
- Go 1.22.2
- Node v24.21.0 dan npm
- k6 v2.4.0 (opsional, untuk demo performa)

Pastikan PostgreSQL aktif (tanpa Docker):

```bash
sudo systemctl start postgresql
sudo systemctl status postgresql --no-pager
```

Jika cluster tidak memakai systemd, gunakan `pg_ctlcluster 16 main start`.

### Konfigurasi Environment
Dari repository root, salin contoh environment dan isi nilai yang sesuai
(jangan commit):

```bash
cd backend
cp .env.example .env
chmod 600 .env
```

Isi `.env` dengan:
- `DATABASE_URL` — koneksi ke PostgreSQL untuk backend/API/migrate
- `JWT_SECRET` — minimal 32 byte, acak, tidak boleh nilai placeholder
- `APP_ENV=development` (default) atau `APP_ENV=production` untuk menyajikan
  `frontend/dist` oleh backend
- `HTTP_ADDR=:8080`
- `BOOTSTRAP_ADMIN_EMAIL` (opsional) — email akun yang **sudah terdaftar** dan
  dipromosikan menjadi admin pertama saat API start hanya bila belum ada admin;
  tanpa akun atau password default. Registrasi publik selalu `viewer`.
  Kosongkan setelah bootstrap selesai lalu restart kembali.

`cmd/api` dan `cmd/migrate` memuat `.env` dari current working directory
(`backend/.env` bila dijalankan dari `backend/`); `cmd/seed` tidak memuat `.env`
dan hanya memakai `SEED_DATABASE_URL` eksplisit tanpa fallback ke
`DATABASE_URL`.
Export `SEED_DATABASE_URL` di shell saat menjalankan seed. Environment dari
shell diutamakan di atas isi `.env`. Jangan commit `.env` atau kredensial;
gunakan permission `600` dan secret manager bila diperlukan.

### Migration dan Database
Jalankan migrasi SQL pada database yang kosong/baru. Runner menerapkan
`001_init.sql`, `002_records_indexes.sql`,
`003_records_category_status_amount_index.sql`, lalu `004_users_rbac.sql`
secara berurutan; setiap migrasi dijalankan dalam transaksi dan file tercatat
di `schema_migrations`, sehingga run ulang tidak menerapkan ulang migrasi yang
sudah ada. Pada database yang sudah berisi user, migrasi `004` menambahkan role
default `viewer` untuk semua user lama.

Dari `backend/` (setelah langkah konfigurasi environment):

```bash
go run ./cmd/migrate
```

Jangan menjalankan migrasi terhadap database pengguna/shared produksi tanpa
izin. Untuk database baru, urutannya adalah migration → seed (bila perlu) →
jalankan backend.

### Seed Data (1,5 Juta Record)
Generator data tersedia sebagai command Go. Seed **memakai `SEED_DATABASE_URL`
eksplisit** dan tidak memakai fallback `DATABASE_URL`. Sebelum memasukkan data,
seed memeriksa tabel/kolom/constraint `records` dan isi tabel. Jika `records`
sudah berisi data dan `--truncate` tidak diberikan, seed **gagal dengan error**
dan meminta `--truncate --confirm-truncate`; seed tidak menambah baris duplikat
secara diam-diam. `--truncate` hanya boleh dipakai pada database
sementara/disposable karena menjalankan `TRUNCATE records RESTART IDENTITY`
dan menghapus data lama. Seed juga tidak membuat indeks atau menjalankan
`VACUUM`; jalankan migrasi terlebih dahulu.

Contoh berikut menargetkan database development `dataflow_dev` atau database
disposable; ganti kredensialnya. Jangan arahkan `SEED_DATABASE_URL` ke
`dataflow_benchmark`. Masih dari `backend/`:

```bash
export SEED_DATABASE_URL='postgres://user:CHANGE-ME@127.0.0.1:5432/dataflow_dev?sslmode=disable'
go run ./cmd/seed
```

Database `dataflow_benchmark` sudah diisi 1.500.000 record untuk benchmark.
Jangan jalankan ulang seed atau `--truncate` di database tersebut. Catat waktu
dan RAM yang terpakai proses seeding (sudah teruji dengan RAM terbatas).

### Build Frontend
Build frontend sebelum menjalankan backend mode produksi. Dari `backend/`,
pindah ke `frontend/`:

```bash
cd ../frontend
npm ci
npm run build
```

Hasil build tersimpan di `frontend/dist/` (index.html dan `assets/`). Backend
hanya menyajikan hasil ini saat `APP_ENV=production`; pada development, Vite
dev server yang menangani frontend.

### Jalankan Backend
#### Development
Dari `frontend/` setelah build, kembali ke direktori backend:

```bash
cd ../backend
go run ./cmd/api
```

Backend mendengarkan di `HTTP_ADDR` (default `:8080`). Untuk frontend pakai
Vite dev server (mis. `npm run dev` di `frontend/`) yang mem-proxy `/api` dan
`/healthz` ke backend. Dalam development, backend tidak menyajikan
`frontend/dist`; `/` di backend akan mengembalikan JSON 404 secara sadar.

#### Production (static same-origin)
Dari `backend/`, build ulang frontend lalu jalankan backend dari direktori
`backend/` karena path default dist adalah `../frontend/dist` relatif terhadap
working directory:

```bash
cd ../frontend
npm run build

cd ../backend
test -f ../frontend/dist/index.html && test -d ../frontend/dist/assets \
  && echo "frontend dist siap"

APP_ENV=production HTTP_ADDR=:8080 go run ./cmd/api
```

Saat pertama kali menjalankan production, backend memeriksa
`frontend/dist/index.html` dan `frontend/dist/assets`. Jika dist tidak ada atau
tidak lengkap, backend mencatat `DATAFLOW ERROR` dan menganggap static tidak
aktif: SPA/assets mengembalikan JSON 404 (bukan halaman kosong), sedangkan API
masih berjalan. Perbaiki build, lalu jalankan ulang backend.

Verifikasi singkat:

```bash
curl -i http://127.0.0.1:8080/              # 200 text/html (index.html)
curl -i http://127.0.0.1:8080/api/v1/nope   # 404 application/json
curl -i http://127.0.0.1:8080/assets/...    # 200 tipe MIME sesuai file
```

Health check tersedia di `http://127.0.0.1:8080/healthz`.

## 2. Urutan Demonstrasi Aplikasi

### A. Autentikasi
1. Jika akun belum ada, buat akun baru melalui `/register` (self-registration)
   atau endpoint `POST /api/v1/auth/register`. Jangan memakai password atau
   kredensial dari dokumen; isi nilai yang Anda miliki sendiri.
2. Buka browser ke `http://127.0.0.1:8080/login`
3. Isi email dan password akun tersebut
4. Klik "Masuk" — akan diarahkan ke `/app` (halaman Dashboard)
5. Coba refresh halaman — sesi tetap aktif (token dari `sessionStorage`)
6. Klik "Keluar" di panel akun sidebar — akan diarahkan kembali ke `/login`
7. Coba akses `http://127.0.0.1:8080/app` setelah logout — dialihkan ke `/login`

Login/register dibatasi 10 request per menit per IP. Bila menerima 429, tunggu
satu jendela menit sebelum mencoba lagi.

### B. Dashboard & Halaman Records
1. Setelah login, `/app` menampilkan Dashboard: kartu Total records, Aktif,
   Nonaktif, Menunggu; distribusi status (donut SVG); distribusi kategori
   (bar); dan 5 record terbaru yang diambil dari `GET /api/v1/dashboard`.
   Statistik agregat dihitung sekali dengan query `GROUP BY category, status`
   dan disimpan di cache in-memory per proses selama 5 menit; 5 record terbaru
   selalu dibaca langsung dari database. Saat API start, prewarm dashboard
   berjalan di background dengan timeout 20 detik dan tidak memblokir startup;
   shutdown menunggu goroutine prewarm selesai. Query agregat memakai
   single-flight, dan setelah TTL habis request bersamaan saat refresh dapat
   menerima statistik terakhir yang tersimpan (stale-while-revalidate).
   Request cold pertama tetap mahal: pada hardware uji agregasi dashboard cold
   dapat memakan sekitar 9–15 detik; handler memakai timeout 15 detik dan
   client dashboard 25 detik.
2. Buka menu **Records** di sidebar (atau menu mobile) untuk masuk ke
   `/records`.
3. Tabel menampilkan 6 kolom: Kode, Nama, Kategori, Status, Nominal, Tanggal dibuat.
   Di layar `<768px`, records dan users ditampilkan sebagai kartu; di `≥768px`
   sebagai tabel.
4. Nominal diformat sebagai Rupiah, tanggal dalam format Indonesia.
5. Info jumlah data per halaman ditampilkan di bawah tabel.
6. Dashboard adalah overview read-only; pengelolaan data tetap di halaman
   Records.

### C. Pencarian (Search)
1. Ketik kata kunci di kolom pencarian (minimal 3 karakter). Pencarian
   mencocokkan kode record secara exact atau substring nama secara
   case-insensitive.
2. Tunggu debounce 350 ms — hasil pencarian otomatis diperbarui
3. Coba mencari nama yang ada dan yang tidak ada (empty state dengan tombol
   reset), lalu coba kode exact misalnya `REC-0000001` atau `REC-0750000`.

### D. Filter
1. Pilih Kategori dari dropdown (8 opsi)
2. Pilih Status dari dropdown (active/inactive/pending)
3. Kombinasikan kategori dan status — tabel diperbarui sesuai filter

### E. Sorting
1. Pilih **Urutkan berdasarkan** → `Nominal` untuk mengurutkan berdasarkan jumlah
2. Pilih **Arah urutan** → `Naik`/`Turun` untuk membalik arah (asc/desc)
3. Coba juga sorting berdasarkan `Tanggal dibuat`

### F. Pagination (Cursor)
1. Saat `/records` dibuka, frontend otomatis memanggil
   `GET /api/v1/records/count` dengan filter/search aktif; total halaman
   ditampilkan sebagai `/ N` dan tombol "Terakhir" aktif selama total diketahui.
   Bila count gagal, total ditampilkan `/ ?` dan "Terakhir" nonaktif.
2. Klik "Berikutnya" untuk melihat halaman berikutnya; "Sebelumnya" atau
   "Pertama" kembali ke halaman sebelumnya/pertama. Tombol "Terakhir"
   langsung membuka halaman terakhir memakai `direction=reverse` tanpa cursor
   dan limit sisa (`count % limit`, atau `limit` bila habis dibagi).
3. Dari halaman terakhir, "Sebelumnya" memakai `page.prev_cursor` dengan mode
   reverse untuk membuka halaman sebelumnya tanpa iterasi; "Berikutnya"
   nonaktif di halaman terakhir.
4. Petakan nomor halaman di input `Halaman [n] / total` lalu tekan Enter untuk
   membuka halaman yang sudah pernah dikunjungi/diketahui atau halaman
   berikutnya dari halaman aktif; nomor di luar jangkauan ditolak dengan pesan
   validasi.
5. Pagination memakai keyset cursor: respons API memberi
   `page.has_more_forward`, `page.has_more_reverse`, `page.next_cursor`, dan
   `page.prev_cursor`; total halaman berasal dari endpoint count terpisah yang
   di-cache backend 5 menit per filter. Tidak ada OFFSET.
6. Ubah filter atau search/sort/order — pagination otomatis reset ke halaman
   pertama dan count diminta ulang untuk konteks filter baru; tombol
   "Terakhir" tetap mengikuti filter/search/sort/order yang baru.

### G. RBAC & Manajemen Pengguna (Admin)
1. Menyiapkan admin pertama tanpa akun default:
   - Pastikan `BOOTSTRAP_ADMIN_EMAIL` di `.env` masih kosong, lalu daftar akun
     lewat `/register` (role awal selalu `viewer`).
   - Isi `BOOTSTRAP_ADMIN_EMAIL` dengan email akun yang sudah terdaftar
     tersebut, lalu restart backend.
   - Saat start, akun terdaftar itu dipromosikan menjadi `admin` hanya bila
     belum ada admin lain. Jika email belum terdaftar, bootstrap tidak membuat
     akun dan tidak mengubah role siapa pun.
   - Verifikasi role `Admin`, lalu kosongkan `BOOTSTRAP_ADMIN_EMAIL` dan
     restart backend kembali.
2. Login sebagai admin — panel akun menampilkan badge `Admin`, dan navigasi
   menampilkan menu **Manajemen Pengguna** (`/users`). Role dibaca ulang dari
   database saat halaman difokuskan/dimuat ulang sehingga perubahan role dari
   admin lain langsung tercermin di navigasi dan `RoleRoute`.
3. Di `/users`, lihat daftar user dengan pagination cursor, lalu ubah role
   seorang user (mis. `viewer` → `operator`) dan klik **Simpan**. Perubahan
   langsung berlaku pada token user tersebut karena role dibaca ulang dari
   database per request. Jika admin mengubah role akunnya sendiri menjadi
   non-admin, dialog konfirmasi menjelaskan bahwa akses Admin akan dicabut
   segera setelah perubahan disimpan.
4. Logout dan login sebagai `operator`/`viewer`: menu Manajemen Pengguna tidak
   tampil; akses langsung `/users` dialihkan ke `/app`; request
   `GET /api/v1/users` atau `PATCH /api/v1/users/:id/role` dengan token
   non-admin ditolak `403 FORBIDDEN`.
5. Coba turunkan admin terakhir menjadi `viewer` — API menolak dengan
   `409 LAST_ADMIN` dan UI menampilkan pesan error; akun tetap admin.
6. Semua role (`admin`, `operator`, `viewer`) tetap dapat membuka `/app`
   (Dashboard) dan `/records` (Records).

## 3. Endpoint Utama

| Endpoint | Method | Deskripsi | Auth |
|----------|--------|-----------|------|
| `/healthz` | GET | Health check (database) | Tidak |
| `/api/v1/auth/register` | POST | Daftar akun baru | Tidak |
| `/api/v1/auth/login` | POST | Masuk, terima JWT | Tidak |
| `/api/v1/auth/me` | GET | Profil sesi saat ini (termasuk role) | Bearer token |
| `/api/v1/records` | GET | Daftar record (pagination cursor) | Bearer token (semua role) |
| `/api/v1/records/count` | GET | Jumlah record sesuai filter/search (cache 5 menit) | Bearer token (semua role) |
| `/api/v1/dashboard` | GET | Ringkasan dashboard (summary, distribusi, 5 record terbaru) | Bearer token (semua role) |
| `/api/v1/users` | GET | Daftar user (cursor pagination, limit 1–100) | Bearer token admin |
| `/api/v1/users/:id/role` | PATCH | Ubah role user (`admin`/`operator`/`viewer`) | Bearer token admin |

Parameter `/api/v1/records`:
- `limit` (1–100, default 20)
- `cursor` — untuk halaman berikutnya
- `category` — filter kategori
- `status` — filter status
- `q` — kode exact atau substring nama, case-insensitive (3–100 karakter)
- `sort` — `created_at` atau `amount`
- `order` — `asc` atau `desc`
- `direction` — `forward` (default) atau `reverse`; `reverse` tanpa cursor
  untuk halaman terakhir, dengan `cursor` dari `prev_cursor` untuk halaman
  sebelumnya

Respons berupa `{ data, page: { limit, has_more_forward, has_more_reverse, next_cursor, prev_cursor }}`.
Parameter `/api/v1/records/count`: `category`, `status`, `q` (tanpa
`limit`/`cursor`/`sort`/`order`); respons `{ count }`.

## 4. Menunjukkan Pagination pada 1,5 Juta Data

### Pemilihan database
- `dataflow_benchmark`: berisi 1.500.000 record dan sudah di-seed untuk
  benchmark/demo data. Gunakan database ini bila tujuannya menunjukkan 1,5 juta
  record. Jangan jalankan ulang seed atau `--truncate` di database ini.
- `dataflow_dev`: database development; audit terakhir menunjukkan 0 record
  (beserta user yang ada). Cocok untuk mengecek state empty/loading, tetapi
  bukan untuk demonstrasi 1,5 juta record.
- Set `DATABASE_URL` backend ke database yang akan dipakai. Seed memakai
  `SEED_DATABASE_URL` terpisah; jangan mengasumsikan keduanya sama.

Pastikan backend dan k6 menunjuk ke database benchmark yang sama saat
demonstrasi performa. Jangan menambah/duplikat data di database shared
tanpa izin.

1. Pastikan 1,5 juta record ada di database target (biasanya
   `dataflow_benchmark` yang sudah di-seed)
2. Buka halaman `/records` setelah login
3. Klik "Berikutnya" berulang kali — setiap halaman memakai `cursor` dari
   `page.next_cursor` dan memuat cepat (keyset pagination)
4. Perhatikan `page.has_more_forward` tetap `true` hingga halaman terakhir,
   sementara total halaman berasal dari endpoint count ter-cache (bukan
   `COUNT(*)` per request list)
5. Klik "Terakhir" untuk melompat langsung ke halaman terakhir (mis. halaman
   75.000) tanpa iterasi; halaman terakhir memakai mode reverse keyset tanpa
   cursor, lalu "Sebelumnya" memakai `prev_cursor`
6. Coba kombinasi filter + sorting — respons tetap cepat berkat indeks komposit,
   dan "Terakhir" mempertahankan filter/search/sort/order aktif
7. Perhatikan bahwa tidak ada `OFFSET`/`COUNT(*)` pada request list; perubahan
   filter/search/sort/order memakai descriptor halaman baru dan reset pagination

## 5. Menunjukkan Hasil Performa

Hasil benchmark k6 sudah terdokumentasi di `docs/benchmark-load.md`:

- **Smoke (1 VU):** records p95 6,21 ms, 0 error
- **Load 5 VU:** records p95 18,75 ms, 0 error, ~204 req/s
- **Load 10 VU:** records p95 48,78 ms, endpoint list tetap memenuhi target <3 detik, tetapi login p95 2,06 s karena saturasi CPU 2 core

Untuk menjalankan ulang benchmark (jangan pada beban produksi), jalankan dari
repository root (kembali dengan `cd ..` bila sedang berada di subdirektori):

```bash
export BASE_URL=http://127.0.0.1:8080
export EMAIL="<email-akun-pengujian>"
export PASSWORD="<password-akun-pengujian>"
./testing/k6/run.sh smoke
./testing/k6/run.sh load5
```

Pastikan backend sedang menunjuk ke database benchmark (1,5 juta record) via
`DATABASE_URL`, dan jangan jalankan ulang seed di database tersebut. Email/
password k6 diambil dari environment; jangan mencantumkan kredensial asli di
dokumen atau commit.

`docs/benchmark-load.md` menjelaskan detail dan analisis load10: smoke dan
load5 lulus threshold, sedangkan load10 tidak dinyatakan lulus penuh karena
saturasi CPU 2 core (login p95 2,06 s dan 5 error transient), meski p95 list
48,78 ms. Jangan menjalankan load10 pada mesin 2 core; hentikan bila load
average/menurun drastis. 5 VU adalah beban valid pada lingkungan ini.

Catatan limitasi cold-cache: pengukuran lanjutan pada hardware uji mencatat
search records saat warm sekitar 116 ms, tetapi search dengan cache disk
dingin sekitar 6,2 detik (belum memenuhi target 3 detik). Agregasi dashboard
cold sekitar 9–15 detik;
prewarm startup, cache 5 menit, single-flight, dan stale-while-revalidate
membantu request berikutnya. Target p95 < 3 detik hanya berlaku untuk hasil
pengujian list yang tercatat, bukan jaminan untuk semua kondisi cache.

## 6. Troubleshooting Sederhana

| Masalah | Kemungkinan Penyebab | Solusi |
|---------|---------------------|--------|
| Backend tidak bisa start | DATABASE_URL salah atau DB tidak hidup | Periksa `.env` dan `systemctl status postgresql` |
| Health check 503 | Database tidak tersedia | Nyalakan PostgreSQL, periksa koneksi |
| Login gagal 401 | Kredensial salah | Gunakan email/password yang benar |
| Halaman kosong setelah login | Token tidak valid atau expired | Login ulang, periksa `sessionStorage` |
| Records kosong | Database target belum di-seed atau `DATABASE_URL` salah | Set `DATABASE_URL` untuk migrate/backend dan `SEED_DATABASE_URL` untuk seed sesuai database sasaran, jalankan migrasi, lalu seed; jangan re-seed benchmark yang sudah penuh |
| SPA/frontend 404 JSON di production | `frontend/dist` tidak ada/tidak lengkap atau `APP_ENV` bukan production | Cek log `DATAFLOW ERROR`, jalankan `npm run build`, pastikan `index.html`+`assets`, `APP_ENV=production`, jalankan dari `backend/` |
| `/` 404 JSON di development | Static memang hanya production | Gunakan Vite dev server, atau jalankan production dengan dist lengkap |
| Seed gagal "SEED_DATABASE_URL wajib" | Seed tidak memakai fallback `DATABASE_URL` | Set/export `SEED_DATABASE_URL` untuk command seed |
| Seed gagal karena `records` sudah berisi data | Default tidak truncate dan seed menolak data existing | Jangan re-run di benchmark; gunakan DB fresh atau `--truncate --confirm-truncate` pada DB disposable |
| Migration gagal `gin_trgm_ops` | `001_init.sql`/`pg_trgm` belum terpasang atau DB tidak bersih | Jalankan migrasi dari 001 pada DB baru; 003 bergantung 002, 004 bergantung 001 |
| Frontend tidak muncul (produksi) | `frontend/dist` tidak ada | Jalankan `npm run build` di `frontend/`, lalu periksa log dan jalankan ulang backend |
| Rate limit 429 | Terlalu banyak request login/register dari IP yang sama | Tunggu hingga jendela 1 menit habis; `GET /api/v1/auth/me` tidak terkena limiter ini |
| 403 FORBIDDEN di `/users` atau endpoint users | Role akun bukan admin | Login sebagai admin atau promosikan lewat admin lain; role dari DB dicek ulang tiap request |
| 409 LAST_ADMIN saat ubah role | Mencoba menurunkan admin terakhir | Buat/promosikan admin lain lebih dulu |
| Tidak ada admin setelah migrasi 004 | User lama otomatis `viewer` | Daftar akun (role `viewer`), set `BOOTSTRAP_ADMIN_EMAIL` ke email terdaftar itu, restart backend, verifikasi admin, lalu kosongkan env dan restart lagi |

## 7. Catatan Keamanan

- Token JWT disimpan di `sessionStorage` (tidak di `localStorage`)
- Password tidak pernah disimpan di storage browser
- RBAC: role `admin`/`operator`/`viewer` dibaca dari database pada tiap
  request; endpoint manajemen user hanya admin; admin terakhir tidak dapat
  diturunkan; bootstrap admin tanpa akun/password default
- Rate limiting: 10 request per menit per IP pada login/register (`/me` tidak dibatasi)
- `Cache-Control: no-store` pada `/api/v1/auth/*` dan `/api/v1/users*`
- Security headers: CSP, X-Frame-Options DENY, X-Content-Type-Options, Referrer-Policy
- Body size limit: 1 MiB pada semua endpoint, dengan batas 4 KiB pada handler JSON auth
- Static frontend hanya aktif di production dengan `dist/index.html` dan
  `dist/assets` lengkap; development memakai Vite dev server. Dist tidak
  lengkap membuat backend log error dan mengembalikan JSON 404 untuk SPA/assets
- Tidak ada secret yang dicommit ke repository
- Jangan menuliskan password, token, atau `DATABASE_URL` asli di dokumen; gunakan
  environment variable/secret manager
