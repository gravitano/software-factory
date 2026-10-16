---
slug: kategori-produk
stage: 00-intake
agent: orchestrator
status: done
iteration: 0
inputs: []
ac_covered: []
---

## Brief
Kategori produk: CRUD admin + listing publik

## Snapshot repo
- Branch dasar: `chore/factory-setup` (`8477d3c`), karena `main` belum berisi lapisan factory.
- `apps/api/internal/`: `app`, `auth`, `config`, `db`, `httpx`, `ratelimit`, `seed`. Belum ada paket fitur domain (starter kosong).
- Migration: `00001_init.sql` (auth/session).
- `apps/web/src/routes`: hanya halaman root (`+page.svelte`) dan layout.
- `apps/admin/src/routes/(app)`: hanya dashboard kosong (`+page.svelte`) dan layout; ada `login`.
- Tidak ada entitas produk sebelumnya. Sample fitur products hanya ada di `variant/go-sveltekit` (tidak diimpor).

## Batasan
- Dry run: dihentikan di Gate A (PRD). Tidak ada kode aplikasi yang ditulis.
- Stack dan konvensi sesuai CLAUDE.md; budget 1 vCPU / 1 GB.
- Brief hanya menyebut kategori; entitas produk belum ada, jadi hubungan kategori-produk perlu diputuskan sebagai Open Question (jangan ditebak).
