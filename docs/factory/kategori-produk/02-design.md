---
slug: kategori-produk
stage: 02-design
agent: architect
status: draft
iteration: 0
inputs: [01-prd.md]
ac_covered:
  [
    AC-01.1,
    AC-01.2,
    AC-01.3,
    AC-01.4,
    AC-01.5,
    AC-01.6,
    AC-01.7,
    AC-01.8,
    AC-01.9,
    AC-02.1,
    AC-02.2,
    AC-02.3,
    AC-02.4,
    AC-02.5,
    AC-02.6,
    AC-02.7,
    AC-02.8,
    AC-02.9,
    AC-02.10,
    AC-03.1,
    AC-03.2,
    AC-03.3,
    AC-03.4,
    AC-03.5,
    AC-03.6,
    AC-03.7,
    AC-03.8,
    AC-03.9,
    AC-03.10,
    AC-04.1,
    AC-04.2,
    AC-04.3,
    AC-04.4,
    AC-05.1,
    AC-05.2,
    AC-05.3,
    AC-05.4,
    AC-05.5,
    AC-05.6,
    AC-05.7,
    AC-05.8,
    AC-05.9,
    AC-05.10,
    AC-05.11,
  ]
---

# Desain Teknis: Kategori Produk

Kontrak: [`02-contract.yaml`](./02-contract.yaml). ADR: [0001 keunikan nama case-insensitive](../../adr/0001-case-insensitive-category-name-uniqueness.md), [0002 strategi cache publik](../../adr/0002-public-category-cache-strategy.md).

Fitur ini menambah satu paket API (`internal/categories`), satu migration, satu halaman SSR publik, dan tiga route admin. Tidak ada dependency, proses, atau konfigurasi env baru (NFR-01). Semua komponen UI yang dibutuhkan (`table`, `input`, `label`, `button`, `alert-dialog`, `sonner`) sudah ada di `packages/ui`.

## Arsitektur

```mermaid
flowchart LR
  subgraph Browser
    V[Pengunjung<br/>HTML tanpa JS]
    A[Admin SPA<br/>/admin/categories]
  end
  subgraph Caddy[Caddy :80/:443 same-origin]
  end
  subgraph Web[web: SvelteKit SSR]
    P["/categories<br/>+page.server.ts"]
    C[(TTL cache<br/>cache.ts 30s, max 200)]
  end
  subgraph API[api: Go net/http + huma]
    PUB["GET /api/categories<br/>(public, tanpa sesi)"]
    G["/api/admin group<br/>auth.Require (sesi)"]
    ADM["/api/admin/categories[/{id}]<br/>GET POST PUT DELETE"]
    R[categories/repository.go<br/>pgx]
    E[httpx.FromError<br/>23505 categories_name_lower_key -> 409]
  end
  DB[(PostgreSQL 18<br/>categories<br/>unique lower(name)<br/>idx lower(name), id)]

  V -->|GET /categories?page=N| Caddy --> P
  P --> C -->|miss: API_INTERNAL_URL| PUB
  A -->|fetch + cookie atlas_session| Caddy -->|/api/*| G --> ADM
  PUB --> R
  ADM --> R --> DB
  ADM -.-> E
  P -->|200 + Cache-Control s-maxage=30, swr=60<br/>error: 503 tanpa s-maxage| V
```

Alur utama:

- **Publik (SSR):** Caddy meneruskan ke web `/categories`. `+page.server.ts` menormalisasi `page`, lalu memanggil `categories.list(page)` (cache TTL 30 s). Saat miss, permintaan diteruskan ke `GET {API_INTERNAL_URL}/api/categories?page=N&limit=20`. Setelah sukses, web memanggil `setHeaders(CATEGORIES_CACHE_CONTROL)` lalu merender `<ol>`.
- **Admin:** SPA memanggil `/api/admin/categories...` (same-origin, cookie). Middleware grup `auth.Require` berjalan **sebelum** parsing input huma, jadi tanpa sesi selalu 401, apa pun isi body atau path. Handler memanggil repository. Setelah mutasi, SPA memanggil `invalidateAll()` atau `goto()`.

## Paket fitur dan file

### API (pemilik: backend-dev)

| File                                                   | Ringkasan                                                                                     |
| ------------------------------------------------------ | --------------------------------------------------------------------------------------------- |
| `apps/api/internal/categories/model.go`                | Tipe schema huma (nama persis kontrak), `normalizeName`                                       |
| `apps/api/internal/categories/repository.go`           | Query pgx hand-written lewat helper `db.Many/One/Scalar/Exec`                                 |
| `apps/api/internal/categories/handlers.go`             | `Service`, `NewService`, `Register(api, admin huma.API)`, input struct exported               |
| `apps/api/internal/httpx/errors.go`                    | Case baru di `FromError`: `categories_name_lower_key` -> 409 `"Category name already exists"` |
| `apps/api/internal/app/app.go`                         | Wiring service + tag `Categories`                                                             |
| `apps/api/internal/db/migrations/00002_categories.sql` | Tabel + index (detail final oleh db-designer, lihat Index plan), Down = `DROP TABLE`          |
| `apps/api/internal/app/categories_test.go`             | Integration test per AC                                                                       |

Detail `model.go`. Nama tipe menjadi nama schema dan tipe frontend:

- `Category`: `ID uuid.UUID` (`json:"id" db:"id" format:"uuid"`), `Name string`, `CreatedAt time.Time`, `UpdatedAt time.Time` (tag `json` camelCase, `db` snake_case).
- `PublicCategory`: `ID`, `Name` saja.
- `CategoryList`: `Data []Category`, `Total int64`, `Page uint32`, `Limit uint32`.
- `PublicCategoryList`: `Data []PublicCategory`, `Total`, `Page`, `Limit`.
- `CreateCategory` dan `UpdateCategory`: dua tipe terpisah dengan bentuk sama, `_ struct{}` dengan tag `additionalProperties:"true"` (pola repo) dan `Name string` dengan tag `json:"name"` (required).
- `normalizeName(s string) (string, error)`: `strings.TrimSpace`, lalu `httpx.Problems` dengan cek `httpx.Runes` 1..100 -> `"name: must be 1-100 characters"`.
- **Tanpa** tag `minLength`/`maxLength` pada `name`, karena batas berlaku setelah trim (2 spasi + 100 karakter + 2 spasi tetap valid).

Detail `repository.go`:

- `const columns = "id, name, created_at, updated_at"`.
- `list(ctx, d, limit uint32, offset int64) ([]Category, error)`, dan `listPublic(...) ([]PublicCategory, error)` yang hanya `SELECT id, name`. Keduanya `ORDER BY lower(name), id LIMIT $1 OFFSET $2`.
- `count(ctx, d) (int64, error)` dan `get(ctx, d, id) (*Category, error)`.
- `insert(ctx, d, name) (*Category, error)` dengan id `uuid.NewV7()`.
- `update(ctx, d, id, name) (*Category, error)`: `UPDATE ... SET name = $2, updated_at = now() WHERE id = $1 RETURNING ...`. Hasil `nil` berarti 404.
- `remove(ctx, d, id) (int64, error)`: 0 baris berarti 404.

Detail `handlers.go`:

- `ListQuery` (exported): `Page uint32` dengan tag `query:"page" default:"1" minimum:"1"`, `Limit uint32` dengan tag `query:"limit" default:"20" minimum:"1" doc:"Clamped to 100"`.
- `IDPath` (exported): `ID string` dengan tag `path:"id" format:"uuid"`.
- Operasi publik didaftarkan pada `api` (tag `Categories`, tanpa `Security`). Operasi admin didaftarkan pada `admin` (tag `Admin`, `Security: auth.SessionSecurity`). Operation ID, method, path, dan status code persis seperti kontrak.

Detail `app.go`: bangun `categories.NewService(d)` di `New` dan `categories.NewService(nil)` di `OpenAPI`. Ubah signature menjadi `register(mux, authSvc, categorySvc)` dan panggil `categorySvc.Register(api, admin)`. Tambah tag `{Name: "Categories", Description: "Public category listing"}`.

Detail test: satu subtest per AC dengan nama AC-ID persis, mis. `t.Run("AC-01.1", ...)` yang terlapor sebagai `TestAdminCategoryList/AC-01.1`. Setiap subtest memanggil `newHarness` sendiri agar mendapat DB segar. Seed data uji lewat `h.db` (`INSERT ... SELECT generate_series`) agar cepat.

Aturan handler (wajib, karena AC bergantung padanya):

- **Paginasi:** `limit := min(in.Limit, 100)`. Tag `minimum:"1"` membuat `0` menjadi 400 (AC-01.4). `offset := int64(in.Page-1) * int64(limit)`. **Jangan** menghitung offset dengan `uint32`: contoh di `ADDING-A-FEATURE.md` bisa overflow untuk `page` besar sehingga mengembalikan data halaman awal, bukan halaman kosong. Respons `page` = `in.Page`, `limit` = limit efektif.
- **Tanpa clamp diam-diam di batas bawah:** jangan meniru `max(in.Limit, 1)` dari contoh widgets. AC-01.4/AC-05.4 menuntut 400 untuk `limit=0`/`page=0`, dan itu dipenuhi oleh tag `minimum:"1"` (huma 422 dipetakan ke 400 oleh `httpx`). `page=abc` atau `limit=abc` gagal di-parse sebagai `uint32`, juga 400.
- **id path:** `format:"uuid"` membuat huma menolak non-UUID dengan 400 (AC-03.2). Handler lalu memanggil `uuid.Parse`.
- **Create/update:** `normalizeName` dijalankan dulu (400, tanpa query; AC-02.2/02.3/03.4). Setelah itu langsung `INSERT`/`UPDATE`; **tidak ada** pre-check `SELECT` (ADR 0001). Error dibungkus `httpx.FromError` sehingga 23505 menjadi 409 (AC-02.9/03.8).
- **List:** `count` dan `list` dijalankan sebagai dua query terpisah lewat helper yang sudah ada. Pada 10k baris, `count(*)` di bawah 2 ms. `db.Many` mengembalikan `[]` (bukan `null`) untuk halaman kosong.
- **Delete:** `DELETE ... WHERE id = $1`. `RowsAffected() == 0` menjadi 404 (AC-04.2). Output tanpa body, `DefaultStatus: 204`.
- **Content-Type/JSON rusak (AC-02.4):** sudah ditangani infrastruktur. `rejectNonJSONMutations` mengembalikan 415, sedangkan JSON rusak dengan `application/json` ditolak huma dengan 400. Tidak perlu kode tambahan, cukup test.

### API client: `packages/api-client/src/` (pemilik: lihat Risiko R-07)

- `schema.d.ts`: dihasilkan `pnpm gen:api` (orchestrator).
- `types.ts`: `export type Category / PublicCategory / CategoryList / PublicCategoryList / CreateCategory / UpdateCategory = Schemas["..."]`.
- `client.ts`:
  - `categories.list(params: { page?: number; limit?: number })` memanggil `GET /api/categories`.
  - `admin.categories.list(params)`, `get(id)`, `create(body)`, `update(id, body)`, `delete(id)` memanggil `/api/admin/categories[/{id}]`.

### Web publik: `apps/web` (pemilik: frontend-dev)

| File                                    | Ringkasan                                                              |
| --------------------------------------- | ---------------------------------------------------------------------- |
| `src/lib/server/api.ts`                 | Konstanta `CATEGORIES_CACHE_CONTROL` + wrapper `categories.list(page)` |
| `src/routes/categories/+page.server.ts` | Load, normalisasi `page`, pemetaan error, `setHeaders` setelah sukses  |
| `src/routes/categories/+page.svelte`    | Heading, `<ol>`, empty state, paginasi `<a href>`                      |
| `src/lib/components/site-header.svelte` | Tautan `{ href: "/categories", label: "Kategori" }`                    |

- **`api.ts`:** `CATEGORIES_CACHE_CONTROL = "public, max-age=0, s-maxage=30, stale-while-revalidate=60"`. Wrapper `categories.list(page)` memanggil `cache.get` dengan kunci `categories:list:<page>:20` dan loader `api.categories.list({ page, limit: 20 })`. `PUBLIC_CACHE_CONTROL` tidak diubah (ADR 0002).
- **`+page.server.ts`:**
  - Normalisasi `page` dari `url.searchParams`: bilangan bulat >= 1, selain itu dianggap 1 (K-09).
  - Pada `ApiError` dengan status >= 500 (termasuk 503 jaringan dari client), lempar `error(503, "Categories are temporarily unavailable")`. Status lain: `error(502, ...)`.
  - **Setelah** sukses, panggil `setHeaders({ "cache-control": CATEGORIES_CACHE_CONTROL })`, lalu kembalikan `{ categories, total, page, limit, totalPages }`.
  - **Tidak** men-set `csr`, sehingga mewarisi `csr = false` dari root (AC-05.11).
- **`+page.svelte`:**
  - `<h1>` lalu `<ol>` berisi `<li>{name}</li>` untuk setiap item.
  - Kalau kosong dan `page === 1`: empty state "Belum ada kategori" (AC-05.8).
  - Kalau kosong dan `page > 1`: empty state plus `<a href="?page=1">` (AC-05.9).
  - `<nav aria-label="Pagination">` dengan `<a href="?page=N">` sebelum/berikutnya, hanya ditampilkan bila halamannya ada (AC-05.7).

### Admin SPA: `apps/admin` (pemilik: frontend-dev)

| File                                            | Ringkasan                                                      |
| ----------------------------------------------- | -------------------------------------------------------------- |
| `src/routes/(app)/categories/+page.ts`          | Load list admin                                                |
| `src/routes/(app)/categories/+page.svelte`      | Tabel, paginasi, empty state, hapus dengan konfirmasi          |
| `src/routes/(app)/categories/new/+page.svelte`  | Form buat                                                      |
| `src/routes/(app)/categories/[id]/+page.ts`     | Load detail; 404/400 -> `category: null`                       |
| `src/routes/(app)/categories/[id]/+page.svelte` | Form ubah atau state "tidak ditemukan"                         |
| `src/lib/components/category-form.svelte`       | Form bersama (label, validasi, pesan error terhubung ke field) |
| `src/lib/components/app-shell.svelte`           | Item nav `Categories`                                          |

- **List `+page.ts`:** `page` dari URL (bilangan bulat >= 1, selain itu 1), lalu `api(fetch).admin.categories.list({ page, limit: 20 })`. Error diteruskan ke `handleLoadError`.
- **List `+page.svelte`:**
  - Tabel (`@workspace/ui/components/table`) berisi nama dan aksi Ubah/Hapus.
  - Paginasi mengubah `?page=` lewat `goto(url, { replaceState: true, keepFocus: true, noScroll: true })` (AC-01.6).
  - Empty state berisi tautan ke `{base}/categories/new` (AC-01.7).
  - Hapus memakai `alert-dialog` yang menyebut nama. Konfirmasi menjalankan `delete(id)`, toast, lalu `invalidateAll()`. Batal tidak mengirim request (AC-04.4).
- **`new/+page.svelte`:** memakai `CategoryForm`; simpan memanggil `create`, lalu `goto` ke `{base}/categories`.
- **`[id]/+page.ts`:** memanggil `admin.categories.get(params.id)`. `ApiError` 404 **atau 400** (id bukan UUID) mengembalikan `{ category: null }`. Error lain diteruskan ke `handleLoadError`.
- **`[id]/+page.svelte`:** bila `category === null`, tampilkan "Kategori tidak ditemukan" dan tautan ke `{base}/categories` (AC-03.7). Bila ada, tampilkan `CategoryForm` terisi; simpan memanggil `update`, lalu `goto` ke daftar.
- **`category-form.svelte`:**
  - `<Label for="name">` + `<Input id="name">` dengan `aria-invalid` dan `aria-describedby="name-error"` (NFR-09).
  - Validasi klien: trim kosong menampilkan "Nama wajib diisi" tanpa request (AC-02.7).
  - 409 menampilkan "Nama sudah dipakai" di `#name-error` (AC-02.10/03.10). 400 menampilkan `err.message` di `#name-error`. Error lain menampilkan `err.message` sebagai alert form (AC-02.8).
  - Nilai input **tidak** di-reset saat error. Tombol disabled selama submit.
- **`app-shell.svelte`:** tambah `{ href: base + "/categories", label: "Categories", icon: TagsIcon, exact: false }`. Ikon dari `@lucide/svelte/icons/tags`, yang sudah menjadi dependency (AC-01.9).

Guard login (AC-01.8) sudah ditangani root `+layout.ts` admin yang ada. Tidak ada perubahan di sana.

### Lainnya

- **Bench:** `bench/k6/categories-api.js` (`GET /api/categories?page=N`) dan `bench/k6/web-categories.js` (`GET /categories?page=N`, N acak 1..50). `setup()` men-seed 1.000 kategori lewat API admin (`signIn()` dari `lib.js`) dan menganggap 409 sebagai sukses supaya idempoten. Tambahkan keduanya ke `SCENARIOS` di `bench/run.sh` (pemilik: devops, NFR-03).
- **Docs:** `docs/API.md` (bagian Categories + Admin), `docs/features/CATEGORIES.md`, `CHANGELOG.md` (tech-writer).
- **Deploy checklist:** `AUTH_ALLOW_SIGNUP=false` di produksi (NFR-11, devops).

## Authz matrix

| Operasi / route                       | Method | Path                         | Grup                     | Sesi                  | Catatan                                                 |
| ------------------------------------- | ------ | ---------------------------- | ------------------------ | --------------------- | ------------------------------------------------------- |
| `list-categories`                     | GET    | `/api/categories`            | **public** (`api`)       | tidak dibaca          | Hanya `id`, `name`. Tidak memakai `requestMeta`/cookie. |
| `admin-list-categories`               | GET    | `/api/admin/categories`      | **admin** (`/api/admin`) | wajib, 401 tanpa sesi |                                                         |
| `admin-create-category`               | POST   | `/api/admin/categories`      | admin                    | wajib                 | 415 non-JSON (middleware, sebelum auth)                 |
| `admin-get-category`                  | GET    | `/api/admin/categories/{id}` | admin                    | wajib                 |                                                         |
| `admin-update-category`               | PUT    | `/api/admin/categories/{id}` | admin                    | wajib                 | 415 non-JSON                                            |
| `admin-delete-category`               | DELETE | `/api/admin/categories/{id}` | admin                    | wajib                 | Tanpa body, tanpa Content-Type                          |
| Web `/categories`                     | GET    | `/categories`                | public SSR               | tidak ada             | Tidak meneruskan cookie ke API                          |
| Admin `/admin/categories[/new,/[id]]` | GET    | SPA                          | admin SPA                | 401 dari API -> login | Guard di root `+layout.ts`                              |

"Admin" = semua pengguna bersesi (D-11). Mitigasinya `AUTH_ALLOW_SIGNUP=false` di produksi (NFR-11). Urutan middleware: `rejectNonJSONMutations` (global) berjalan sebelum auth grup, jadi request tanpa sesi dengan `Content-Type: text/plain` mendapat 415, bukan 401. Ini tidak bertentangan dengan AC-02.5 karena AC itu memakai body valid.

## Cache dan SSR

Rincian ada di [ADR 0002](../../adr/0002-public-category-cache-strategy.md).

| Lapisan                 | Mekanisme                                                                       | TTL / nilai                                                 | Saat gagal                                                               |
| ----------------------- | ------------------------------------------------------------------------------- | ----------------------------------------------------------- | ------------------------------------------------------------------------ |
| Web in-process          | `cache.get("categories:list:<page>:20", ...)` di `$lib/server/api.ts` (LRU 200) | 30 s (instance `cache` yang sudah ada)                      | Promise gagal dibuang dari cache (`cache.ts`), request berikutnya ke API |
| HTTP (CDN/shared cache) | `setHeaders({ "cache-control": CATEGORIES_CACHE_CONTROL })` setelah load sukses | `public, max-age=0, s-maxage=30, stale-while-revalidate=60` | `error(503)` dilempar sebelum `setHeaders`, jadi tanpa `s-maxage`        |
| API `/api/categories`   | Tidak ada                                                                       | -                                                           | -                                                                        |
| Admin SPA               | Tidak ada (selalu fetch ke API, `invalidateAll()` setelah mutasi)               | -                                                           | Pesan error atau redirect login                                          |

- **Kesegaran (D-12):** tanpa CDN, keterlambatan maksimum sekitar 30 s. Dengan CDN, TTL SSR 30 + `s-maxage` 30 = sekitar 60 s, ditambah SWR (lihat R-03).
- **SSR tanpa JS:** halaman tidak men-set `csr`, jadi tidak ada `<script type="module">` halaman di HTML (AC-05.11). Paginasi berupa tautan `<a href="?page=N">` biasa (NFR-08).
- **Out-of-range:** API mengembalikan `data: []` untuk `?page=99`. Web merender empty state 200 dengan tautan ke halaman 1. Respons ini tetap boleh di-cache karena bukan error.

## Index plan

Tabel (final oleh db-designer di `03-db.md`):

```sql
CREATE TABLE categories (
    id          uuid PRIMARY KEY,                         -- UUID v7 dari API
    name        text COLLATE "pg_c_utf8" NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT categories_name_length CHECK (char_length(name) BETWEEN 1 AND 100)
);
CREATE UNIQUE INDEX categories_name_lower_key ON categories (lower(name));
CREATE INDEX categories_name_order_idx ON categories (lower(name), id) INCLUDE (name);
```

| Index                                                        | Query yang dilayani                                                                                                                                                                                                                                                                             | AC / NFR                                             |
| ------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------- |
| `categories_pkey (id)`                                       | `SELECT ... WHERE id = $1` (detail), `UPDATE ... WHERE id = $1 RETURNING ...`, `DELETE ... WHERE id = $1`                                                                                                                                                                                       | AC-03.1–03.3, AC-04.1–04.2                           |
| `categories_name_lower_key` UNIQUE `(lower(name))`           | Jaminan keunikan case-insensitive yang atomik pada `INSERT`/`UPDATE` (23505 -> 409). Tanpa `SELECT` pre-check; pengecekan lewat B-tree.                                                                                                                                                         | AC-02.9, AC-03.8, AC-03.9, NFR-05, NFR-07            |
| `categories_name_order_idx (lower(name), id) INCLUDE (name)` | Admin: `SELECT id, name, created_at, updated_at FROM categories ORDER BY lower(name), id LIMIT $1 OFFSET $2` (Index Scan). Publik: `SELECT id, name ... ORDER BY lower(name), id LIMIT $1 OFFSET $2` (Index Only Scan berkat `INCLUDE (name)`). Urutan stabil dengan `id` sebagai pemecah seri. | AC-01.1–01.3, AC-01.6, AC-05.1–05.3, AC-05.7, NFR-05 |
| (pk atau index terkecil)                                     | `SELECT count(*) FROM categories` tanpa `WHERE`. Pada 10k baris berupa (index-only) scan sekitar 1-2 ms, bukan bottleneck.                                                                                                                                                                      | NFR-05 (total)                                       |

Catatan:

- **Ekspresi ORDER BY harus persis `lower(name), id`** (tanpa `COLLATE` tambahan, tanpa cast) agar cocok dengan ekspresi index.
- **Collation `pg_c_utf8`** (ADR 0001) membuat urutan dan `lower()` identik di dev (Alpine), CI, dan prod. Test AC-05.3 bisa memverifikasi urutan dengan `sort.Slice` di Go memakai `strings.ToLower(name)` lalu `id`, asalkan nama uji ASCII.
- **OFFSET dalam:** biaya OFFSET linear terhadap offset, tetapi dibatasi jumlah baris (10k). Halaman di luar jangkauan berhenti di ujung index. Keyset pagination tidak diperlukan pada skala A10.
- **Verifikasi NFR-05:** `TestCategoriesIndexPlanNFR05` men-seed 10.000 baris via `generate_series`, menjalankan `ANALYZE`, lalu `EXPLAIN (FORMAT JSON)` untuk kedua query list (offset 0 dan offset 9.980). Test memastikan tidak ada node `Seq Scan` pada `categories`.

## Pemetaan AC -> operasi / route / test

Konvensi nama test API: file `apps/api/internal/app/categories_test.go`, subtest dengan nama AC-ID persis. Untuk AC `web`/`admin`, repo **belum punya** framework test frontend (tidak ada Playwright/Vitest), dan menambahkannya berarti dependency baru di luar AC. Karena itu verifikasinya:

- **Web:** cek HTTP tanpa JS oleh QA (`curl` atau skrip `node` + `fetch` terhadap stack dev/prod: status, header, isi HTML). Skrip dan hasilnya dicatat di `06-qa.md`.
- **Admin:** walkthrough browser terdokumentasi di `06-qa.md`, ditambah `svelte-check`.

| AC       | Tag   | Operasi / route                                                                           | Test / verifikasi                                                                                              |
| -------- | ----- | ----------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| AC-01.1  | api   | `admin-list-categories`                                                                   | `TestAdminCategoryList/AC-01.1` (25 baris, default 20/25/1/20)                                                 |
| AC-01.2  | api   | `admin-list-categories`                                                                   | `TestAdminCategoryList/AC-01.2` (page 2 = 5 item, id disjoint dengan page 1)                                   |
| AC-01.3  | api   | `admin-list-categories` (clamp)                                                           | `TestAdminCategoryList/AC-01.3` (150 baris, `limit=500` -> limit 100, 100 item)                                |
| AC-01.4  | api   | `admin-list-categories` (`minimum:"1"`, parse uint32)                                     | `TestAdminCategoryList/AC-01.4` (`page=0`, `limit=0`, `page=abc` -> 400 `{error, statusCode: 400}`)            |
| AC-01.5  | api   | grup `/api/admin` (`auth.Require`)                                                        | `TestAdminCategoryList/AC-01.5` (tanpa cookie, dan cookie tidak valid -> 401, tanpa `data`)                    |
| AC-01.6  | admin | `/admin/categories` (`+page.ts`, `+page.svelte`)                                          | Walkthrough QA: 25 kategori, 20 baris urut A5, klik berikutnya -> URL `?page=2`, 5 baris                       |
| AC-01.7  | admin | `/admin/categories` (empty state)                                                         | Walkthrough QA: 0 kategori -> empty state + tautan ke `/admin/categories/new`                                  |
| AC-01.8  | admin | root `apps/admin/src/routes/+layout.ts` (sudah ada) + `/admin/categories`                 | Walkthrough QA: buka langsung tanpa login -> `/admin/login?redirectTo=%2Fadmin%2Fcategories`                   |
| AC-01.9  | admin | `app-shell.svelte` nav `{base}/categories`                                                | Walkthrough QA + review kode (`href` memakai `base`)                                                           |
| AC-02.1  | api   | `admin-create-category`, `admin-list-categories`                                          | `TestAdminCategoryCreate/AC-02.1` (trim, UUID, RFC 3339, muncul di list)                                       |
| AC-02.2  | api   | `admin-create-category` (huma required + `normalizeName`)                                 | `TestAdminCategoryCreate/AC-02.2` (tanpa `name`, `""`, `"   "` -> 400; total tetap)                            |
| AC-02.3  | api   | `admin-create-category` (`normalizeName`)                                                 | `TestAdminCategoryCreate/AC-02.3` (101 -> 400, 100 -> 201; tambahan: 100 + spasi di pinggir -> 201)            |
| AC-02.4  | api   | `admin-create-category` + `httpx.rejectNonJSONMutations`                                  | `TestAdminCategoryCreate/AC-02.4` (JSON rusak -> 400; `text/plain` -> 415; total tetap)                        |
| AC-02.5  | api   | grup `/api/admin`                                                                         | `TestAdminCategoryCreate/AC-02.5` (tanpa sesi -> 401; total tetap)                                             |
| AC-02.6  | admin | `/admin/categories/new` + `CategoryForm`                                                  | Walkthrough QA                                                                                                 |
| AC-02.7  | admin | `CategoryForm` (validasi klien)                                                           | Walkthrough QA (tidak ada request di tab Network)                                                              |
| AC-02.8  | admin | `CategoryForm` (tampilkan `err.message`, input dipertahankan)                             | Walkthrough QA (mis. matikan API untuk 503)                                                                    |
| AC-02.9  | api   | `admin-create-category` + `categories_name_lower_key` -> 409                              | `TestAdminCategoryCreate/AC-02.9` (`Elektronik`, `elektronik`, `  ELEKTRONIK  ` -> 409; total dan X tetap)     |
| AC-02.10 | admin | `CategoryForm` (409 -> pesan di `#name-error`)                                            | Walkthrough QA                                                                                                 |
| AC-03.1  | api   | `admin-get-category`                                                                      | `TestAdminCategoryDetail/AC-03.1`                                                                              |
| AC-03.2  | api   | `admin-get-category`, `admin-update-category`, `admin-delete-category` (`format:"uuid"`)  | `TestAdminCategoryDetail/AC-03.2` (UUID acak -> 404 untuk GET/PUT/DELETE; `not-a-uuid` -> 400 untuk ketiganya) |
| AC-03.3  | api   | `admin-update-category`                                                                   | `TestAdminCategoryUpdate/AC-03.3` (`updatedAt` > sebelumnya, `createdAt` sama, detail berikutnya nama baru)    |
| AC-03.4  | api   | `admin-update-category` (`normalizeName`)                                                 | `TestAdminCategoryUpdate/AC-03.4` (`""`, `"  "`, 101 karakter -> 400; nama dan `updatedAt` tetap)              |
| AC-03.5  | api   | grup `/api/admin`                                                                         | `TestAdminCategoryUpdate/AC-03.5` (GET dan PUT tanpa sesi -> 401; X tetap)                                     |
| AC-03.6  | admin | `/admin/categories/[id]` (`+page.ts` get, form terisi)                                    | Walkthrough QA                                                                                                 |
| AC-03.7  | admin | `/admin/categories/[id]` (`category: null` untuk 404/400)                                 | Walkthrough QA (UUID acak dan id sembarang)                                                                    |
| AC-03.8  | api   | `admin-update-category` + `categories_name_lower_key` -> 409                              | `TestAdminCategoryUpdate/AC-03.8`                                                                              |
| AC-03.9  | api   | `admin-update-category` (baris yang sama tidak melanggar unique index)                    | `TestAdminCategoryUpdate/AC-03.9`                                                                              |
| AC-03.10 | admin | `CategoryForm` di `/admin/categories/[id]` (409)                                          | Walkthrough QA                                                                                                 |
| AC-04.1  | api   | `admin-delete-category`, `admin-get-category`, `admin-list-categories`, `list-categories` | `TestAdminCategoryDelete/AC-04.1` (204, lalu detail 404, tidak ada di list admin maupun publik)                |
| AC-04.2  | api   | `admin-delete-category` (`RowsAffected == 0`)                                             | `TestAdminCategoryDelete/AC-04.2`                                                                              |
| AC-04.3  | api   | grup `/api/admin`                                                                         | `TestAdminCategoryDelete/AC-04.3` (401, lalu dengan sesi detail X -> 200)                                      |
| AC-04.4  | admin | `/admin/categories` (`alert-dialog`, `invalidateAll()`)                                   | Walkthrough QA (keyboard; batal = tidak ada request DELETE di tab Network)                                     |
| AC-05.1  | api   | `list-categories`                                                                         | `TestPublicCategoryList/AC-05.1` (tanpa cookie; key item **persis** `{id, name}`)                              |
| AC-05.2  | api   | `list-categories` (clamp)                                                                 | `TestPublicCategoryList/AC-05.2`                                                                               |
| AC-05.3  | api   | `list-categories` (`ORDER BY lower(name), id`)                                            | `TestPublicCategoryList/AC-05.3` (25 nama ASCII acak campuran huruf; gabungan 25 id unik, urutan = sort Go)    |
| AC-05.4  | api   | `list-categories` (`minimum:"1"`, parse uint32)                                           | `TestPublicCategoryList/AC-05.4` (`page=0`, `limit=abc` -> 400)                                                |
| AC-05.5  | web   | `/categories` (`+page.server.ts`, `<ol>`)                                                 | Cek HTTP QA: GET `/categories` -> 200, HTML memuat 3 nama di dalam `<ol>`/`<ul>`                               |
| AC-05.6  | web   | `/categories` (`setHeaders(CATEGORIES_CACHE_CONTROL)`)                                    | Cek HTTP QA: header `Cache-Control` memuat `s-maxage=30` dan `stale-while-revalidate=60`                       |
| AC-05.7  | web   | `/categories` (`<a href="?page=2">`)                                                      | Cek HTTP QA: 25 kategori; page 1 = 20 nama + `href="?page=2"`; page 2 = 5 nama                                 |
| AC-05.8  | web   | `/categories` (empty state)                                                               | Cek HTTP QA: 0 kategori -> 200 + pesan kosong                                                                  |
| AC-05.9  | web   | `/categories?page=99` (empty state + `href="?page=1"`)                                    | Cek HTTP QA                                                                                                    |
| AC-05.10 | web   | `/categories` (`error(503)` sebelum `setHeaders`, `cache.ts` membuang kegagalan)          | Cek HTTP QA: hentikan API -> 5xx tanpa `s-maxage`; nyalakan API -> request berikutnya 200 berisi data          |
| AC-05.11 | web   | `/categories` (mewarisi `csr = false`)                                                    | Cek HTTP QA: HTML tanpa `<script type="module">` bundle halaman; review kode: tidak ada `export const csr`     |

**AC tanpa pemetaan: tidak ada.** Ke-44 AC terpetakan ke operasi atau route: 25 AC `api` punya integration test Go, sedangkan 19 AC lainnya (12 `admin`, 7 `web`) **tidak punya test otomatis yang bisa diulang di CI** dan diverifikasi lewat cek HTTP atau walkthrough QA (lihat R-06). Ini temuan desain, bukan celah pemetaan.

Test non-AC yang disarankan (NFR):

- `TestCategoriesIndexPlanNFR05` (NFR-05, lihat Index plan).
- `TestCategoryNameUniqueConcurrentNFR07`: 10 goroutine membuat nama yang sama dengan kapitalisasi berbeda; hasilnya tepat 1 kali 201 dan 9 kali 409, tanpa 500.
- Migration down/up (NFR-10, oleh db-designer/QA).

## Keputusan

| ID   | Keputusan                                                                                                                                                                            | Alasan / ADR                                                                                                                                                                                                                                                                                     |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| K-01 | Keunikan case-insensitive lewat `UNIQUE INDEX (lower(name))`, kolom `COLLATE "pg_c_utf8"`, tanpa pre-check, 23505 -> 409 via `httpx.FromError`.                                      | [ADR 0001](../../adr/0001-case-insensitive-category-name-uniqueness.md)                                                                                                                                                                                                                          |
| K-02 | Cache publik: TTL SSR 30 s (cache yang ada) + konstanta baru `CATEGORIES_CACHE_CONTROL` (`s-maxage=30, stale-while-revalidate=60`). Error tidak di-cache. API publik tidak di-cache. | [ADR 0002](../../adr/0002-public-category-cache-strategy.md)                                                                                                                                                                                                                                     |
| K-03 | Update memakai **PUT** dengan body penuh `UpdateCategory { name }` (wajib), bukan PATCH.                                                                                             | Satu-satunya field yang bisa diubah adalah `name` dan tidak nullable, jadi semantik absent/null tidak ada gunanya. `documentValidationAs400` di `app.go` hanya memproses GET/POST/PUT/DELETE, sehingga PATCH akan meninggalkan 422 di spec. PUT juga sejalan dengan contoh di `ARCHITECTURE.md`. |
| K-04 | Respons list berupa envelope `{ data, total, page, limit }` dengan schema konkret `CategoryList` / `PublicCategoryList` (bukan generic).                                             | Mengikuti `docs/API.md`. Contoh `widgets` di `ADDING-A-FEATURE.md` mengembalikan array polos dan **tidak** diikuti. Tipe konkret menjaga nama schema huma tetap stabil.                                                                                                                          |
| K-05 | Schema publik terpisah `PublicCategory { id, name }`.                                                                                                                                | AC-05.1 / NFR-06: field publik eksplisit. Payload lebih kecil, dan list publik bisa memakai index-only scan.                                                                                                                                                                                     |
| K-06 | `page`/`limit` < 1 menghasilkan 400 (validasi huma `minimum:"1"`). `limit` > 100 di-clamp (tidak ada `maximum` pada parameter). Offset dihitung dalam `int64`.                       | AC-01.3/01.4/05.2/05.4. Mencegah overflow `uint32`.                                                                                                                                                                                                                                              |
| K-07 | `name` tanpa `minLength`/`maxLength` di schema. Batas 1-100 rune divalidasi setelah trim di `model.go`, ditambah CHECK `char_length` 1..100 di DB sebagai pertahanan berlapis.       | AC-02.3 ("setelah trim").                                                                                                                                                                                                                                                                        |
| K-08 | Route: web `/categories`; admin `/admin/categories`, `/admin/categories/new`, `/admin/categories/[id]`. Path dan identifier berbahasa Inggris, teks UI berbahasa Indonesia.          | `ARTIFACTS.md` (kode berbahasa Inggris).                                                                                                                                                                                                                                                         |
| K-09 | Web dan admin menormalisasi `?page` tidak valid menjadi 1 dan tidak meneruskan 400 API ke pengguna.                                                                                  | Bukan AC. Mencegah halaman error 400 dari URL rusak. Kalau ditolak di Gate B, ganti dengan 404.                                                                                                                                                                                                  |
| K-10 | Tanpa dependency baru. Komponen UI, ikon, `cache.ts`, `httpx`, dan helper `db` memakai yang sudah ada.                                                                               | NFR-01.                                                                                                                                                                                                                                                                                          |

## Risiko

| ID   | Risiko                                                                                                                                                                                                                                                                  | Dampak                                                                | Mitigasi                                                                                                                                                                                                                                          |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| R-01 | `pg_c_utf8` mensyaratkan PG >= 17 dan DB berencoding UTF8. Urutan berdasarkan code point, jadi huruf beraksen diurutkan setelah `z`.                                                                                                                                    | Migration gagal di DB lama; urutan "tidak alami" untuk huruf beraksen | Repo memakai `postgres:18-alpine` di dev, CI, dan prod. Gagal cepat lebih baik daripada salah diam-diam. Urutan code point diterima (ADR 0001).                                                                                                   |
| R-02 | Nama dengan normalisasi Unicode berbeda (NFC vs NFD, mis. `é` vs `e` + combining) lolos sebagai nama berbeda.                                                                                                                                                           | Duplikat yang terlihat identik                                        | Out-of-scope. Bisa ditambah `norm.NFC` (`golang.org/x/text` sudah ada sebagai dependency indirect) di iterasi berikut.                                                                                                                            |
| R-03 | Dengan CDN, `stale-while-revalidate=60` memungkinkan versi basi hingga sekitar 120 s, melebihi bacaan ketat D-12 (sekitar 60 s). Tanpa CDN (topologi sekarang) maksimum sekitar 30 s.                                                                                   | Kesegaran publik                                                      | Nilai sesuai usulan NFR-04. Bila perlu ketat, ubah SWR ke 0 (satu konstanta). Dicatat di ADR 0002.                                                                                                                                                |
| R-04 | NFR-03 meminta p95 SSR "saat cache SSR miss". Dengan TTL 30 s dan 50 halaman, k6 sebagian besar akan mengenai cache.                                                                                                                                                    | Angka benchmark kurang mewakili kondisi miss                          | Ukur dua skenario: `categories-api` (API langsung, setara miss tanpa render) dan `web-categories` (page acak). Devops mencatat rasio hit. Alternatif: jalankan web bench dengan durasi pendek setelah restart.                                    |
| R-05 | `count(*)` tanpa `WHERE` tetap memindai seluruh tabel/index (sekitar 1-2 ms pada 10k baris).                                                                                                                                                                            | Bisa menjadi bottleneck bila > 100k baris (di luar A10)               | Dalam batas A10. Bila skala naik: estimasi `reltuples` atau cache total. Dicatat, tidak dikerjakan.                                                                                                                                               |
| R-06 | Tidak ada framework test frontend. 19 AC (12 `admin`, 7 `web`) hanya diverifikasi lewat cek HTTP atau walkthrough QA, tanpa regresi otomatis di CI. DoD "Setiap AC punya test yang lulus" berisiko diperdebatkan untuk AC ini.                                          | Regresi UI tidak tertangkap CI                                        | QA menyimpan skrip cek HTTP web (tanpa dependency, `node` + `fetch`) yang bisa dijalankan ulang. Usulan Playwright butuh ADR tersendiri (dev-dependency + browser di CI) dan berada di luar scope fitur ini. **Perlu konfirmasi user di Gate B.** |
| R-07 | Pembagian tulis paralel di `CLAUDE.md` tidak menyebut `packages/api-client/**` (backend: `apps/api/**`; frontend: `apps/web`, `apps/admin`, `packages/ui`). Selain itu `schema.d.ts` baru bisa digenerate setelah backend selesai, sementara frontend berjalan paralel. | Konflik kepemilikan; `svelte-check` frontend gagal sementara          | Usulan: frontend-dev menulis `types.ts` dan `client.ts` berdasarkan nama schema di kontrak. Orchestrator menjalankan `pnpm gen:api` setelah backend selesai, lalu frontend menjalankan `pnpm check` final. **Perlu keputusan orchestrator.**      |
| R-08 | "Admin" = semua pengguna bersesi (D-11). Bila `AUTH_ALLOW_SIGNUP=true` di produksi, siapa pun bisa mengubah atau menghapus kategori.                                                                                                                                    | Integritas data                                                       | NFR-11: deploy checklist devops dan temuan security-auditor.                                                                                                                                                                                      |
| R-09 | Cache-busting `?page=N` di web publik: setiap N unik menghasilkan satu panggilan API dan bisa mengusir entri cache lain (LRU 200 dipakai bersama). Tidak ada rate limit di endpoint publik.                                                                             | Beban API/DB naik saat diserang                                       | Query murah (index, bounded). Rate limit publik di luar AC dan dicatat sebagai out-of-scope.                                                                                                                                                      |
| R-10 | `updated_at = now()` memakai waktu awal transaksi. Dua operasi dalam mikrodetik yang sama secara teori bisa menghasilkan `updatedAt` yang sama, padahal AC-03.3 meminta "lebih baru".                                                                                   | Test AC-03.3 flaky (kemungkinan sangat kecil)                         | Create dan update berjalan di transaksi terpisah lewat HTTP, dan resolusi `timestamptz` adalah mikrodetik. Bila tetap flaky, pakai `clock_timestamp()`.                                                                                           |
| R-11 | Tidak ada optimistic locking (A12): edit bersamaan berlaku last-write-wins.                                                                                                                                                                                             | Perubahan admin lain tertimpa                                         | Diterima PRD.                                                                                                                                                                                                                                     |

## Out-of-scope notes

- Rate limit untuk endpoint publik, header cache di API publik, dan normalisasi Unicode NFC.
- Penolakan karakter kontrol atau baris baru di `name` (tidak ada di AC; hanya trim yang diterapkan).
- Relasi produk dan 409 saat menghapus kategori yang dipakai produk (D-07), untuk fitur produk.
- Framework test E2E frontend (butuh ADR terpisah).
