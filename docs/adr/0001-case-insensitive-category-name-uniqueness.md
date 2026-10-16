# ADR 0001: Keunikan nama kategori case-insensitive lewat unique expression index

- Status: proposed (fitur `kategori-produk`, menunggu Gate B)
- Tanggal: 2026-10-16
- Terkait: `docs/factory/kategori-produk/01-prd.md` (D-04, D-06, NFR-05, NFR-07), `docs/factory/kategori-produk/02-design.md`

## Konteks

PRD mewajibkan nama kategori unik tanpa membedakan huruf besar/kecil setelah trim (D-04). Keunikan harus tetap benar saat ada request create/update bersamaan, dan pelanggaran selalu 409, bukan 500 (NFR-07). Pengecekan keunikan tidak boleh scan penuh (NFR-05). Urutan list adalah nama naik case-insensitive dengan `id` sebagai pemecah seri (A5/D-06), dan harus sama di semua lingkungan (dev, CI, prod) agar test paginasi deterministik.

Opsi yang dipertimbangkan:

1. **Cek `SELECT` lalu `INSERT` di aplikasi.** Ada race antara cek dan tulis, jadi request bersamaan bisa lolos. Ditolak.
2. **Ekstensi `citext`.** Butuh `CREATE EXTENSION`, yang berarti hak superuser di beberapa hosting. Perilaku perbandingannya juga tetap bergantung pada collation. Ditolak.
3. **Kolom tambahan `name_key` (lowercase) ditambah UNIQUE.** Data jadi redundan dan harus disinkronkan di setiap tulis. Ditolak.
4. **Unique expression index `lower(name)`, dengan kolom `name` memakai collation builtin `pg_c_utf8`.** Dipilih.

## Keputusan

- Kolom `categories.name text COLLATE "pg_c_utf8" NOT NULL`. Collation builtin ini ada sejak PostgreSQL 17 (repo memakai 18). `lower()` memakai pemetaan huruf Unicode sederhana (`É` dan `é` dianggap sama), dan urutannya mengikuti code point. Hasilnya **identik di semua OS/libc** (Alpine/musl di compose, glibc di CI), dan index tidak rusak saat libc di-upgrade.
- `CREATE UNIQUE INDEX categories_name_lower_key ON categories (lower(name));` menjamin keunikan secara atomik di level DB, termasuk untuk request bersamaan.
- `CREATE INDEX categories_name_order_idx ON categories (lower(name), id) INCLUDE (name);` melayani `ORDER BY lower(name), id LIMIT/OFFSET` (admin dan publik). Karena `name` ikut di-INCLUDE, list publik (`id, name`) bisa memakai index-only scan.
- API men-trim nama (`strings.TrimSpace`) dan memvalidasi panjang 1-100 rune **sebelum** query. API **tidak** melakukan pre-check `SELECT`. Pelanggaran ditangkap dari SQLSTATE `23505`. Untuk index unik, Postgres melaporkan `ConstraintName` = nama index. `httpx.FromError` mendapat case baru: `categories_name_lower_key` -> `409 "Category name already exists"`.
- Update ke nama milik sendiri dengan kapitalisasi lain tidak melanggar index karena barisnya sama (AC-03.9).

## Konsekuensi

- (+) Benar di bawah konkurensi tanpa lock aplikasi. Pengecekan memakai index (O(log n)). Tidak ada dependency atau ekstensi baru.
- (+) Urutan deterministik lintas lingkungan, sehingga test AC-05.3 bisa membandingkan dengan `strings.ToLower` + perbandingan byte di Go (untuk nama ASCII).
- (-) Urutan berdasarkan code point, bukan aturan bahasa. Nama berawalan huruf beraksen (mis. `Ápel`) muncul setelah `z`. Untuk nama kategori berbahasa Indonesia ini jarang terjadi dan diterima.
- (-) Ada dua index pada tabel kecil, jadi biaya tulis sedikit naik. Dampaknya bisa diabaikan pada skala ribuan baris.
- (-) Butuh PostgreSQL >= 17 dengan encoding database UTF8. Kalau tidak terpenuhi, migration gagal di awal (fail-fast), bukan diam-diam salah.
- (-) Nama yang berbeda normalisasi Unicode (NFC vs NFD) tidak terdeteksi sebagai duplikat. Ini dicatat sebagai risiko di desain dan berada di luar scope.
