# ADR 0002: Strategi cache halaman kategori publik

- Status: proposed (fitur `kategori-produk`, menunggu Gate B)
- Tanggal: 2026-10-16
- Terkait: `docs/factory/kategori-produk/01-prd.md` (D-12, NFR-03, NFR-04, AC-05.6, AC-05.10), `docs/factory/kategori-produk/02-design.md`

## Konteks

Halaman `/categories` adalah jalur publik (hot path) di budget 1 vCPU / 1 GB. PRD meminta:

- TTL cache in-process yang sudah ada (`apps/web/src/lib/server/cache.ts`, terbatas 200 entri).
- `Cache-Control` dengan `s-maxage` + `stale-while-revalidate`, usulan `s-maxage=30, stale-while-revalidate=60`.
- Perubahan admin terlihat di publik paling lambat sekitar 60 detik, tanpa invalidasi aktif (D-12).
- Respons gagal tidak di-cache (AC-05.10).

Konstanta repo saat ini, `PUBLIC_CACHE_CONTROL` di `apps/web/src/lib/server/api.ts`, bernilai `public, max-age=0, s-maxage=60, stale-while-revalidate=300`. Nilai itu terlalu longgar untuk D-12.

## Keputusan

1. **Cache SSR in-process:** pakai instance `cache` yang sudah ada (TTL 30 s, max 200). Tambahkan wrapper fitur `categories.list(page)` di `$lib/server/api.ts` yang memanggil `cache.get` dengan kunci `categories:list:<page>:20` dan loader `api.categories.list({ page, limit: 20 })`. Kunci cache memuat semua parameter query. Web hanya mengirim `page` (sudah dinormalisasi) dengan `limit` tetap 20, jadi kardinalitas kunci terbatas pada jumlah halaman yang diminta dan dibatasi LRU 200.
2. **HTTP cache:** tambahkan konstanta baru `CATEGORIES_CACHE_CONTROL = "public, max-age=0, s-maxage=30, stale-while-revalidate=60"` di `$lib/server/api.ts`, di samping `PUBLIC_CACHE_CONTROL`. `PUBLIC_CACHE_CONTROL` **tidak diubah** karena itu default repo untuk halaman lain. `max-age=0` memastikan browser selalu revalidasi, sehingga hanya shared cache (CDN, bila ada) yang menyimpan.
3. **Error tidak di-cache:**
   - `cache.ts` sudah membuang promise yang gagal, jadi request berikutnya langsung mencoba API lagi.
   - `+page.server.ts` memanggil `setHeaders({ "cache-control": CATEGORIES_CACHE_CONTROL })` **hanya setelah** data berhasil dimuat. Pada kegagalan (`ApiError` status >= 500, termasuk 503 jaringan), load melempar `error(503, ...)` sebelum `setHeaders`, sehingga respons error tidak membawa `s-maxage`.
4. **API publik `GET /api/categories`** tidak menambahkan header cache dan tidak punya cache server sendiri. Cache cukup di lapisan SSR, dan query API sudah index-backed (ADR 0001).
5. **Tanpa invalidasi aktif** dari admin ke web (D-12). Admin SPA memanggil API langsung tanpa cache, jadi admin selalu melihat data segar.

## Konsekuensi

- (+) Tidak ada proses, dependency, atau mekanisme pub/sub baru. Memakai `cache.ts` dan pola `setHeaders` yang sudah ada.
- (+) Request SSR yang identik dalam 30 s tidak menyentuh API maupun Postgres, sehingga ringan untuk 1 vCPU.
- (-) Batas kesegaran: tanpa CDN (topologi saat ini, Caddy tidak meng-cache), keterlambatan maksimum sekitar 30 s (TTL SSR). Dengan CDN, rantainya TTL SSR 30 s + `s-maxage` 30 s = sekitar 60 s sesuai D-12, ditambah jendela `stale-while-revalidate` 60 s di mana CDN **boleh** menyajikan versi basi sambil revalidasi di background. Kasus terburuk dengan CDN bisa sekitar 120 s untuk satu request. Ini konsekuensi dari nilai yang diusulkan PRD dan dicatat sebagai risiko. Bila D-12 harus dibaca ketat termasuk SWR, turunkan `stale-while-revalidate` ke 0 (perubahan satu konstanta).
- (-) Cache in-process berlaku per instance web. Bila web di-scale ke beberapa replika, setiap replika punya TTL sendiri, tetapi batas keterlambatan tetap sama.
- (-) Cache dipakai bersama fitur lain (max 200 entri). Permintaan `?page=N` yang beragam bisa mengusir entri lain. Dampaknya hanya cache miss, bukan kesalahan.
