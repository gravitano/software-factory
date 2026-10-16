---
slug: kategori-produk
stage: 01-prd
agent: product-analyst
status: draft
iteration: 0
inputs: [00-intake.md]
ac_covered: []
---

# PRD: Kategori Produk

## Problem

Brief: "Kategori produk: CRUD admin + listing publik".

Repo masih starter kosong. Isinya hanya auth (`apps/api/internal/auth`) dan shell web/admin yang belum punya fitur domain. Saat ini admin tidak bisa mengelola kategori produk, dan pengunjung situs publik tidak bisa melihat kategori yang tersedia. Fitur ini menyediakan:

1. Pengelolaan kategori (buat, lihat, ubah, hapus) bagi admin di aplikasi admin (SPA).
2. Daftar kategori yang bisa dilihat siapa pun tanpa login, lewat API publik dan halaman SSR di situs publik.

Entitas produk **belum ada** di repo. PRD ini sengaja tidak menetapkan hubungan kategori-produk maupun atribut kategori selain nama. Keduanya masuk ke Open Questions.

## Persona

| Persona               | Deskripsi                                                                                              | Permukaan                          |
| --------------------- | ------------------------------------------------------------------------------------------------------ | ---------------------------------- |
| **Admin**             | Operator yang login lewat `/admin/login` (sesi `atlas_session`). Menyusun dan merawat daftar kategori. | `admin`, `api` (grup `/api/admin`) |
| **Pengunjung publik** | Siapa pun tanpa login, termasuk crawler mesin pencari. Melihat kategori yang tersedia.                 | `web` (SSR), `api` (publik)        |

## Goals

- G1. Admin bisa membuat, melihat (daftar dan detail), mengubah, dan menghapus kategori dari aplikasi admin.
- G2. Pengunjung bisa melihat daftar kategori di situs publik tanpa JavaScript dan tanpa login.
- G3. Daftar kategori juga tersedia lewat API publik (tanpa sesi) dengan format paginasi standar repo.
- G4. Fitur muat dalam budget 1 vCPU / 1 GB tanpa proses atau dependency baru, dan jalur publik bisa di-cache.

## Non-goals

- Entitas produk, CRUD produk, dan penautan produk ke kategori. Hubungannya masih Open Question OQ-01.
- Halaman detail kategori publik, misalnya halaman yang menampilkan produk di dalam satu kategori (OQ-08).
- Hierarki atau sub-kategori (OQ-03).
- Atribut tambahan seperti slug, deskripsi, gambar/ikon, urutan manual, status aktif/draft (OQ-02, OQ-05, OQ-06).
- Pencarian dan filter, baik di admin maupun publik (OQ-10).
- Peran/permission granular (mis. "editor" vs "admin"), audit log, dan riwayat perubahan (OQ-11).
- Bulk action (hapus massal, impor/ekspor CSV).
- Lokalisasi/multi-bahasa nama kategori.
- Invalidasi cache publik secara aktif saat admin mengubah data. Kesegaran data cukup ditangani TTL (lihat NFR-04).

## User Stories

- **US-01**: Sebagai admin, saya ingin melihat daftar kategori secara terpaginasi agar tahu kategori apa saja yang sudah ada.
- **US-02**: Sebagai admin, saya ingin membuat kategori baru agar kategori itu tersedia untuk ditampilkan.
- **US-03**: Sebagai admin, saya ingin melihat detail kategori dan mengubah namanya agar bisa memperbaiki kesalahan atau menyesuaikan penamaan.
- **US-04**: Sebagai admin, saya ingin menghapus kategori yang tidak dipakai lagi agar kategori itu tidak tampil di mana pun.
- **US-05**: Sebagai pengunjung publik, saya ingin melihat daftar kategori di situs agar tahu jenis produk yang ditawarkan.

## Acceptance Criteria

Konvensi yang berlaku di semua AC:

- "Kategori" punya minimal `id` (UUID), `name`, `createdAt`, `updatedAt` (lihat Asumsi A1–A3).
- "Respons list" berarti bentuk paginasi repo `{ data, total, page, limit }`.
- "Respons error" berarti body `{ error, statusCode }`.
- Bentuk endpoint dan route ditentukan architect. AC hanya menyebut "operasi list/detail/create/update/delete admin" dan "operasi list publik".

### US-01: Daftar kategori (admin)

- **AC-01.1** `api`: **Given** sesi admin valid dan ada 25 kategori, **When** operasi list admin dipanggil tanpa parameter, **Then** status 200 dan respons list berisi `data` 20 item, `total` 25, `page` 1, `limit` 20.
- **AC-01.2** `api`: **Given** sesi admin valid dan ada 25 kategori, **When** operasi list admin dipanggil dengan `page=2&limit=20`, **Then** status 200, `data` berisi 5 item, dan tidak ada `id` yang juga muncul di halaman 1.
- **AC-01.3** `api`: **Given** sesi admin valid dan ada 150 kategori, **When** operasi list admin dipanggil dengan `limit=500`, **Then** status 200, `limit` di respons bernilai 100, dan `data` berisi tepat 100 item.
- **AC-01.4** `api`: **Given** sesi admin valid, **When** operasi list admin dipanggil dengan `page=0`, `limit=0`, atau `page=abc`, **Then** status 400 dengan respons error `statusCode` 400.
- **AC-01.5** `api`: **Given** tidak ada cookie sesi atau sesinya kedaluwarsa, **When** operasi list admin dipanggil, **Then** status 401 dengan respons error `statusCode` 401 dan tanpa data kategori.
- **AC-01.6** `admin`: **Given** admin sudah login dan ada 25 kategori, **When** admin membuka halaman kategori, **Then** tampil tabel berisi nama 20 kategori pertama sesuai urutan yang disepakati (A5) beserta kontrol paginasi. Setelah kontrol halaman berikutnya diklik, URL memuat `?page=2` dan tabel menampilkan 5 kategori sisanya.
- **AC-01.7** `admin`: **Given** admin sudah login dan belum ada kategori, **When** admin membuka halaman kategori, **Then** tampil pesan kosong (empty state) dan tombol/tautan untuk membuat kategori.
- **AC-01.8** `admin`: **Given** pengguna belum login, **When** ia membuka halaman kategori admin secara langsung, **Then** ia diarahkan ke `{base}/login?redirectTo=…` yang menunjuk balik ke halaman kategori.
- **AC-01.9** `admin`: **Given** admin sudah login, **When** admin membuka aplikasi admin, **Then** ada tautan navigasi ke halaman kategori yang dibangun dengan `base` (`/admin/...`).

### US-02: Membuat kategori

- **AC-02.1** `api`: **Given** sesi admin valid, **When** operasi create dipanggil dengan nama `"  Elektronik  "`, **Then** status 201, body berisi kategori dengan `id` UUID, `name` `"Elektronik"` (sudah di-trim), serta `createdAt` dan `updatedAt` berformat RFC 3339. Kategori tersebut juga muncul di operasi list admin.
- **AC-02.2** `api`: **Given** sesi admin valid, **When** operasi create dipanggil dengan nama tidak ada, string kosong, atau hanya spasi, **Then** status 400 dengan respons error, dan `total` di list admin tidak berubah.
- **AC-02.3** `api`: **Given** sesi admin valid, **When** operasi create dipanggil dengan nama 101 karakter (setelah trim), **Then** status 400. Dengan nama tepat 100 karakter, status 201.
- **AC-02.4** `api`: **Given** sesi admin valid, **When** operasi create dipanggil dengan body bukan JSON atau `Content-Type` bukan `application/json`, **Then** status 400 atau 415 (sesuai konvensi repo) dengan respons error, dan tidak ada kategori yang dibuat.
- **AC-02.5** `api`: **Given** tidak ada sesi, **When** operasi create dipanggil dengan nama valid, **Then** status 401 dan `total` kategori tidak berubah.
- **AC-02.6** `admin`: **Given** admin sudah login dan berada di form buat kategori, **When** admin mengisi nama valid lalu menyimpan, **Then** admin kembali ke halaman daftar kategori dan nama baru tampil di tabel.
- **AC-02.7** `admin`: **Given** admin berada di form buat kategori, **When** admin menyimpan dengan nama kosong atau hanya spasi, **Then** pesan validasi tampil di dekat field nama, admin tetap di form, dan tidak ada kategori baru di daftar.
- **AC-02.8** `admin`: **Given** admin berada di form buat kategori, **When** API mengembalikan error (4xx/5xx), **Then** pesan `error` dari respons ditampilkan dan input yang sudah diketik tidak hilang.

### US-03: Melihat detail dan mengubah kategori

- **AC-03.1** `api`: **Given** sesi admin valid dan kategori X ada, **When** operasi detail dipanggil dengan `id` X, **Then** status 200 dan body berisi `id`, `name`, `createdAt`, `updatedAt` milik X.
- **AC-03.2** `api`: **Given** sesi admin valid, **When** operasi detail, update, atau delete dipanggil dengan UUID yang tidak ada, **Then** status 404 dengan respons error. Bila dipanggil dengan id yang bukan UUID, status 400.
- **AC-03.3** `api`: **Given** sesi admin valid dan kategori X dengan nama "Elektronik", **When** operasi update dipanggil dengan nama "Elektronik & Gadget", **Then** status 200, `name` berubah, `updatedAt` lebih baru dari nilai sebelumnya, dan `createdAt` tidak berubah. Operasi detail berikutnya mengembalikan nama baru.
- **AC-03.4** `api`: **Given** sesi admin valid dan kategori X, **When** operasi update dipanggil dengan nama kosong, hanya spasi, atau lebih dari 100 karakter, **Then** status 400 dan data X (nama, `updatedAt`) tidak berubah.
- **AC-03.5** `api`: **Given** tidak ada sesi, **When** operasi detail atau update dipanggil untuk kategori X, **Then** status 401 dan X tidak berubah.
- **AC-03.6** `admin`: **Given** admin sudah login dan kategori X ada, **When** admin membuka halaman ubah X, **Then** form terisi nama X saat ini. Setelah nama diubah dan disimpan, admin kembali ke daftar dan nama baru tampil.
- **AC-03.7** `admin`: **Given** admin membuka halaman ubah dengan id yang tidak ada, **When** halaman dimuat, **Then** tampil pesan "tidak ditemukan" beserta tautan kembali ke daftar kategori.

### US-04: Menghapus kategori

- **AC-04.1** `api`: **Given** sesi admin valid dan kategori X ada, **When** operasi delete dipanggil untuk X, **Then** status 204. Setelah itu operasi detail X mengembalikan 404, X tidak ada di list admin, dan X tidak ada di list publik.
- **AC-04.2** `api`: **Given** sesi admin valid dan X sudah dihapus, **When** operasi delete dipanggil lagi untuk X, **Then** status 404.
- **AC-04.3** `api`: **Given** tidak ada sesi, **When** operasi delete dipanggil untuk X, **Then** status 401 dan X masih ada.
- **AC-04.4** `admin`: **Given** admin berada di daftar kategori, **When** admin menekan hapus pada X, **Then** muncul konfirmasi yang menyebut nama X. Jika dikonfirmasi, X hilang dari tabel tanpa reload manual. Jika dibatalkan, tidak ada request delete yang terkirim dan X tetap ada.

### US-05: Daftar kategori publik

- **AC-05.1** `api`: **Given** tidak ada cookie sesi dan ada 25 kategori, **When** operasi list publik dipanggil tanpa parameter, **Then** status 200 dengan respons list (`data` 20 item, `total` 25, `page` 1, `limit` 20). Setiap item hanya memuat field yang disepakati untuk publik (minimal `id` dan `name`).
- **AC-05.2** `api`: **Given** ada 150 kategori, **When** operasi list publik dipanggil dengan `limit=500`, **Then** `limit` di respons bernilai 100 dan `data` berisi tepat 100 item.
- **AC-05.3** `api`: **Given** ada 25 kategori dengan nama acak, **When** halaman 1 dan 2 diambil dengan `limit=20`, **Then** gabungan keduanya berisi 25 `id` unik (tanpa duplikat atau yang terlewat), dan urutannya sesuai A5 (nama naik, tidak peka huruf besar/kecil, dengan `id` sebagai pemecah seri).
- **AC-05.4** `api`: **Given** tidak ada sesi, **When** operasi list publik dipanggil dengan `page=0` atau `limit=abc`, **Then** status 400 dengan respons error.
- **AC-05.5** `web`: **Given** ada 3 kategori, **When** halaman daftar kategori publik diminta lewat HTTP GET biasa (tanpa eksekusi JavaScript), **Then** status 200 dan HTML awal sudah memuat ketiga nama kategori dalam elemen daftar semantik (`ul`/`ol`).
- **AC-05.6** `web`: **Given** halaman daftar kategori publik berhasil dirender, **When** header respons diperiksa, **Then** `Cache-Control` memuat `s-maxage` dan `stale-while-revalidate` dengan nilai yang sesuai NFR-04.
- **AC-05.7** `web`: **Given** ada 25 kategori, **When** halaman publik diminta tanpa query lalu dengan `?page=2`, **Then** halaman pertama menampilkan 20 nama beserta tautan `<a href>` ke `?page=2` (berfungsi tanpa JS), dan halaman kedua menampilkan 5 nama sisanya.
- **AC-05.8** `web`: **Given** belum ada kategori, **When** halaman publik diminta, **Then** status 200 dan tampil pesan kosong yang informatif.
- **AC-05.9** `web`: **Given** ada 25 kategori, **When** halaman publik diminta dengan `?page=99`, **Then** status 200, tampil pesan kosong, dan ada tautan ke halaman 1 (lihat A7).
- **AC-05.10** `web`: **Given** API tidak bisa dijangkau atau mengembalikan 5xx, **When** halaman publik diminta, **Then** respons berstatus 5xx dengan halaman error, tanpa `Cache-Control` publik (`s-maxage`). Request berikutnya setelah API pulih langsung menampilkan data (kegagalan tidak di-cache).
- **AC-05.11** `web`: **Given** halaman daftar kategori publik, **When** HTML respons diperiksa, **Then** tidak ada bundle JavaScript halaman yang dimuat (halaman mengikuti default `csr = false`).

## NFR

| ID     | Kategori            | Kebutuhan                                                                                                                                                                                                                                                                                                                                                                                     |
| ------ | ------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| NFR-01 | Budget resource     | Seluruh stack tetap di budget 1 vCPU / 1 GB (`docker-compose.prod.yml`). Tidak ada proses, service, atau dependency runtime baru. Kalau architect tetap butuh dependency, wajib ada justifikasi tertulis terhadap budget. RSS API tetap di bawah limit 128 MB saat benchmark.                                                                                                                 |
| NFR-02 | Clamp list          | Setiap list (admin dan publik) memakai `limit` default 20 dan maksimum 100 (nilai lebih besar di-clamp). Tidak ada operasi yang mengembalikan seluruh tabel tanpa batas.                                                                                                                                                                                                                      |
| NFR-03 | Latensi             | Pada profil `bench/run.sh 1c1g` dengan data uji 1.000 kategori: p95 operasi list publik ≤ 50 ms dan p95 halaman SSR publik ≤ 150 ms (saat cache SSR miss), tanpa error. Skenario k6 untuk halaman/list publik ditambahkan karena ini jalur publik (hot path). Skenario yang sudah ada tidak boleh regresi lebih dari 10% dibanding laporan sebelumnya.                                        |
| NFR-04 | Cache publik        | Halaman SSR publik memakai TTL cache in-process yang sudah ada (`$lib/server/cache.ts`, terbatas) dan mengirim `Cache-Control` dengan `s-maxage` + `stale-while-revalidate`. Usulan: `s-maxage=30, stale-while-revalidate=60`. Perubahan dari admin harus terlihat di halaman publik paling lambat **±60 detik** (TTL SSR 30 s + `s-maxage` 30 s), lihat OQ-12. Respons gagal tidak di-cache. |
| NFR-05 | Efisiensi query     | Query list (admin dan publik), termasuk urutan A5, harus didukung index sehingga tidak ada sequential scan penuh pada 10.000 kategori. Hitungan `total` tidak boleh menjadi bottleneck pada skala itu.                                                                                                                                                                                        |
| NFR-06 | Keamanan / authz    | Semua operasi tulis dan operasi admin mewajibkan sesi valid (grup `/api/admin`). Operasi list publik tidak membaca sesi dan tidak membocorkan field internal. Semua error memakai bentuk `{ error, statusCode }`. Error 500 tidak menyertakan detail internal.                                                                                                                                |
| NFR-07 | Batas input         | Nama kategori di-trim, panjang 1–100 karakter. Body request ditolak bila bukan JSON. Batas ukuran body mengikuti konfigurasi repo.                                                                                                                                                                                                                                                            |
| NFR-08 | Web tanpa JS        | Halaman publik berfungsi penuh tanpa JavaScript, termasuk paginasi via tautan GET.                                                                                                                                                                                                                                                                                                            |
| NFR-09 | Aksesibilitas dasar | Form admin punya label yang terhubung ke input, pesan error terbaca screen reader (terhubung ke field), dan konfirmasi hapus bisa dioperasikan dengan keyboard. Halaman publik memakai heading dan list semantik.                                                                                                                                                                             |
| NFR-10 | Testability         | Setiap AC `api` punya integration test di `apps/api/internal/app/*_test.go` yang namanya memuat AC-ID. Migration harus reversible.                                                                                                                                                                                                                                                            |

## Asumsi

- **A1**: Kategori adalah entitas mandiri. Fitur ini tidak memuat relasi apa pun ke produk (produk belum ada). Relasi diputuskan lewat OQ-01 dan bisa ditambahkan di fitur produk.
- **A2**: Satu-satunya atribut bisnis kategori yang pasti adalah **nama** (wajib). Field lain menunggu OQ-02. Metadata `id` (UUID v7, sesuai `User`), `createdAt`, dan `updatedAt` mengikuti pola tipe yang sudah ada di repo.
- **A3**: Nama di-trim, panjangnya 1–100 karakter setelah trim. Batas 100 adalah asumsi dan bisa diubah tanpa mengubah struktur story.
- **A4**: Selama OQ-04 belum diputuskan, **tidak ada AC tentang keunikan nama**. Begitu diputuskan, AC tambahan ditulis di US-02/US-03 (mis. 409 untuk duplikat).
- **A5**: Urutan default list (admin dan publik) adalah nama naik tanpa membedakan huruf besar/kecil, dengan `id` sebagai pemecah seri supaya paginasi deterministik (OQ-06).
- **A6**: Semua kategori yang ada bersifat publik. Tidak ada status aktif/draft/tersembunyi (OQ-05).
- **A7**: Halaman publik dengan `page` di luar jangkauan merender empty state berstatus 200 (bukan 404).
- **A8**: Delete bersifat permanen dari sudut pandang pengguna: data tidak terlihat lagi di mana pun dan tidak ada fitur restore. Hard atau soft delete diputuskan architect/db-designer bersama OQ-07.
- **A9**: "Admin" berarti setiap pengguna dengan sesi valid. Repo belum punya peran (lihat OQ-11).
- **A10**: Ukuran data yang diharapkan kecil hingga menengah (puluhan sampai ribuan kategori). Benchmark memakai 1.000 baris dan uji index memakai 10.000 baris (OQ-09).
- **A11**: Admin tidak memerlukan pencarian. Paginasi saja dianggap cukup (OQ-10).
- **A12**: Tidak ada penguncian konkuren (optimistic locking). Kalau dua admin mengedit bersamaan, yang terakhir menyimpan yang berlaku.

## Open Questions

| ID    | Pertanyaan                                                                                                                                            | Opsi                                                                                                                                                                                          | Rekomendasi                                                                                                                                                                   |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| OQ-01 | Bagaimana hubungan kategori dengan produk (yang belum ada)?                                                                                           | (a) Tunda: kategori berdiri sendiri, relasi diputuskan saat fitur produk dibuat. (b) 1-N: satu produk punya tepat satu kategori (opsional/wajib). (c) N-M: produk bisa punya banyak kategori. | **(a) untuk fitur ini**, dengan (b) sebagai default yang diusulkan untuk fitur produk karena paling sederhana dan murah di-query. Jangan membuat tabel/kolom relasi sekarang. |
| OQ-02 | Atribut apa saja yang dimiliki kategori selain nama?                                                                                                  | slug (URL publik), deskripsi, gambar/ikon, urutan manual, status aktif.                                                                                                                       | **Nama saja** untuk fitur ini. Slug baru perlu kalau ada halaman detail publik (OQ-08). Deskripsi atau gambar ditambahkan bila memang dibutuhkan.                             |
| OQ-03 | Apakah kategori bertingkat (parent/sub-kategori)?                                                                                                     | (a) Datar. (b) Dua level. (c) Pohon bebas.                                                                                                                                                    | **(a) Datar.** Hierarki menambah kompleksitas query, validasi siklus, dan UI.                                                                                                 |
| OQ-04 | Apakah nama kategori harus unik?                                                                                                                      | (a) Unik tanpa membedakan huruf besar/kecil, duplikat menghasilkan 409. (b) Unik persis (case-sensitive). (c) Boleh duplikat.                                                                 | **(a)**, karena duplikat "Elektronik"/"elektronik" membingungkan pengunjung dan repo sudah memetakan unique violation ke 409.                                                 |
| OQ-05 | Apakah perlu status visibilitas (aktif/draft/tersembunyi) sehingga tidak semua kategori tampil di publik?                                             | (a) Tidak, semua publik. (b) Flag aktif boolean.                                                                                                                                              | **(a)** untuk fitur ini. Tambahkan (b) kalau admin perlu menyiapkan kategori sebelum dipublikasikan.                                                                          |
| OQ-06 | Bagaimana urutan tampilan kategori di publik?                                                                                                         | (a) Alfabetis. (b) Urutan manual oleh admin. (c) Terbaru dulu.                                                                                                                                | **(a) Alfabetis** (A5). Urutan manual membutuhkan field dan UI tambahan.                                                                                                      |
| OQ-07 | Apa yang terjadi saat kategori dihapus kalau nanti sudah dipakai produk? Hard atau soft delete?                                                       | (a) Tolak hapus (409) selama masih dipakai. (b) Lepaskan relasi (produk jadi tanpa kategori). (c) Cascade. Lalu: hard vs soft delete.                                                         | Sekarang **hard delete** (belum ada produk). Saat relasi dibuat, pakai **(a) tolak 409** agar data produk tidak berubah diam-diam.                                            |
| OQ-08 | Apakah situs publik juga butuh halaman detail per kategori (mis. menampilkan produk di dalamnya)?                                                     | (a) Hanya daftar. (b) Daftar + detail.                                                                                                                                                        | **(a)**. Halaman detail baru bermakna setelah produk ada dan ikut menentukan kebutuhan slug (OQ-02).                                                                          |
| OQ-09 | Berapa perkiraan jumlah kategori, dan apakah halaman publik sebaiknya menampilkan semuanya sekaligus?                                                 | (a) Paginasi default 20 per halaman. (b) Satu halaman hingga 100 (batas clamp).                                                                                                               | **(a)** mengikuti konvensi repo. Kalau jumlah kategori dipastikan ≤ 100, (b) lebih nyaman bagi pengunjung dan tetap aman.                                                     |
| OQ-10 | Apakah admin butuh pencarian kategori berdasarkan nama?                                                                                               | (a) Tidak. (b) Ya, `?search=` di URL.                                                                                                                                                         | **(a)** untuk fitur ini (tidak disebut brief). Bila jumlah kategori ternyata ratusan atau lebih, tambahkan (b) di iterasi berikutnya.                                         |
| OQ-11 | Admin saat ini = semua pengguna yang punya sesi. Jika `AUTH_ALLOW_SIGNUP=true`, siapa pun yang mendaftar bisa mengubah kategori. Apakah ini diterima? | (a) Diterima, dengan syarat `AUTH_ALLOW_SIGNUP=false` di produksi (didokumentasikan di deploy checklist). (b) Tambah peran/role sebelum fitur ini rilis.                                      | **(a)**. Sistem peran adalah fitur tersendiri di luar brief. Devops/security perlu memverifikasi konfigurasi produksi.                                                        |
| OQ-12 | Berapa keterlambatan maksimum yang bisa diterima antara perubahan di admin dan tampilan publik?                                                       | (a) ±60 detik (TTL saja, NFR-04). (b) Seketika, sehingga perlu invalidasi cache aktif.                                                                                                        | **(a)**. Invalidasi aktif menambah kompleksitas dan coupling antar proses, sementara kategori jarang berubah.                                                                 |
