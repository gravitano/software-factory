# CLAUDE.md

Guidance for Claude Code in this repository: the **empty starter kit** of the
Go + SvelteKit high-performance variant of Atlas (branch
`starter/go-sveltekit`). It ships with auth and an empty web/admin shell only.
The full variant with a sample products feature lives on `variant/go-sveltekit`.

**Priority: speed and resource efficiency.** Minimum target is 1 vCPU / 1 GB
for the whole stack (Postgres + API + web SSR + Caddy). Every new dependency,
process or per-request cost must justify itself against that budget.

Read `docs/ARCHITECTURE.md` and `docs/API.md` before larger changes.

## Commands

```bash
pnpm install
docker compose up -d                 # dev Postgres on :5434
cp apps/api/.env.example apps/api/.env
pnpm --filter api seed               # migrations + admin user
pnpm dev                             # api :3002, web :3000, admin :3001/admin

pnpm check                           # svelte-check (all) + gofmt/go vet/staticcheck
pnpm test                            # API integration tests (needs DATABASE_URL)
pnpm gen:api                         # dump OpenAPI → apps/api/openapi.json → packages/api-client/src/schema.d.ts
pnpm format && (cd apps/api && gofmt -w .)

# Production-like stack + benchmark (simulated 1 vCPU / 1 GB)
docker compose -f docker-compose.prod.yml build
bench/stack.sh 1c1g && bench/run.sh 1c1g && bench/stack.sh down
```

Without a local Go toolchain, run it in Docker:
`docker run --rm -v "$PWD/apps/api":/src -w /src golang:1 go test ./...`.
Tests also need a Postgres on the same Docker network.

## Layout

```
apps/api          Go (net/http + huma v2, pgx, goose) — REST API
apps/web          SvelteKit SSR public site (adapter-node), csr = false by default
apps/admin        SvelteKit SPA (adapter-static, base /admin), served by Caddy
packages/ui       Shared Svelte 5 components (shadcn-style, Tailwind v4)
packages/api-client  Typed fetch client; types generated from the API's OpenAPI
docker/           api / web / caddy Dockerfiles + Caddyfile
bench/            k6 scenarios, simulated-VPS scripts, results
```

## API (Go) conventions

Each feature is a package in `apps/api/internal/<feature>/`:

| File | Contents |
|------|----------|
| `model.go` | Response structs (camelCase `json` tags, nullable fields as pointers), request bodies, domain validation |
| `repository.go` | Unexported functions taking `ctx` and `*db.DB`; hand-written pgx queries (`pgx.CollectRows` / `RowToStructByName`) |
| `handlers.go` | `Service` + `Register(api, admin huma.API, …)` with `huma.Register` operations |

Rules:

- **Flow is huma operation → repository.** Handlers are methods on the
  feature `Service`, with typed input and output structs (`Body`,
  `query:`/`path:` tags).
- **Name schema types exactly as the contract does** (`Product`,
  `CreateProduct`, …). The OpenAPI component names drive the frontend types.
- **Errors:** return `httpx.BadRequest/NotFound/…`, or wrap DB errors with
  `httpx.FromError`, which maps unique violations to 409. Every error must
  serialise to `{ error, statusCode }`; `huma.NewError` is overridden in
  `internal/httpx`.
- **Absent vs null in PATCH-like bodies:** use `httpx.Optional[T]`
  (`internal/httpx/optional.go`); optional query params use
  `httpx.OptionalParam[T]`. Collect field errors with `httpx.Problems`.
- **Exported input structs:** huma skips params in unexported embedded
  structs, so export any struct you embed (e.g. `ListQuery`, `IDPath`).
- **No ORM and no code generators.** Clamp every list (`limit` ≤ 100), keep
  queries index-backed, and add indexes in the same migration.
- **Migrations** go in `internal/db/migrations/NNNNN_name.sql` (goose
  `-- +goose Up/Down`). They are embedded and run on startup.
- **Admin routes** register on the `admin` group (`/api/admin`), which
  already enforces the session. It does not expose the user to handlers
  yet; when a handler needs the current user, add a context accessor in
  `internal/auth` instead of re-reading the cookie.
- **Feature wiring:** construct the service in both `New` and `OpenAPI` in
  `internal/app/app.go` and call its `Register(api, admin)` in `register`.
- **Tests** go in `internal/app/*_test.go`. Use the harness in
  `harness_test.go`: it gives a fresh database per test and uses `httptest`.
- **Keep it lean:**
  - Bound all caches and goroutines, and pass `ctx` everywhere.
  - No global state besides the error hook.
  - `GOMEMLIMIT` is set in compose; keep allocation-heavy work (argon2)
    behind the semaphore.

## Frontend conventions

- **Svelte 5 runes only** (`$state`, `$derived`, `$props`, `$effect`). No legacy `export let` or stores for local state.
- **Types come from `@workspace/api-client`.** Never hand-write API response types.
- **UI:** import from `@workspace/ui/components/<name>` and `@workspace/ui/utils`.
  New shared components go in `packages/ui/src/components/<name>/` with an `index.ts`.
- **Icons:** `@lucide/svelte` (per-icon imports).

### Web (`apps/web`) — public, SSR

- **No JavaScript is shipped by default** (`csr = false` in the root
  `+layout.ts`). Opt in per page with `export const csr = true` only when
  interactivity is needed.
- **Data loads only in `+page.server.ts`**, through `$lib/server/api.ts`. It
  calls `API_INTERNAL_URL` and goes through the TTL cache in
  `$lib/server/cache.ts`. Never call the public URL from the server.
- **Public pages set `Cache-Control`** with `setHeaders` (`s-maxage` +
  `stale-while-revalidate`).
- **Forms and search are progressive:** plain `GET`/`POST` forms that work without JS.

### Admin (`apps/admin`) — SPA

- **SPA settings:** `ssr = false`, `prerender = false`, base path `/admin`.
  Always build links with `base` from `$app/paths`, e.g. `href="{base}/products"`.
- **Data loading:** use universal `+page.ts` load functions with the
  api-client and SvelteKit `fetch`. After a mutation call `invalidateAll()` or
  `goto()`. Do not add TanStack Query.
- **Auth guard:** in the root `+layout.ts`, a 401 redirects to
  `{base}/login?redirectTo=…`.
- **Search state:** keep it in the URL (`?search=`, `?page=`) and update it with
  `goto(url, { replaceState: true, keepFocus: true, noScroll: true })`.

## Adding a feature (checklist)

Full walkthrough with code skeletons: `docs/features/ADDING-A-FEATURE.md`.

1. **Migration:** `apps/api/internal/db/migrations/NNNNN_<feature>.sql` (with indexes).
2. **API:** `apps/api/internal/<feature>/` (model, repository, handlers),
   with its `Register` called from `internal/app/app.go`.
3. **Tests:** `apps/api/internal/app/<feature>_test.go`.
4. **Types:** `pnpm gen:api`.
5. **Pages:** web in `apps/web/src/routes/…` (`+page.server.ts`), admin in
   `apps/admin/src/routes/(app)/…` (`+page.ts`).
6. **Docs:** update `docs/API.md` and add `docs/features/<FEATURE>.md`.
7. **Verify:** `pnpm check`, API tests, and for hot paths add a k6 scenario,
   re-run `bench/run.sh` and compare with the previous report.

## Production topology

Caddy is the only exposed service. It routes `/api/*` to the API, `/admin/*`
to static files and everything else to web. Everything is same-origin, so
there is no CORS. Memory limits and Postgres tuning live in
`docker-compose.prod.yml`, sized through `.env` (see `DEPLOYMENT.md`).

---

# Software Factory

Tim subagent yang mengubah satu brief fitur menjadi kode yang teruji, direview, dan terdokumentasi di atas stack di atas. **Orchestrator = sesi utama**; subagent tidak memanggil subagent lain.

## Pipeline

```
Intake → product-analyst → [Gate A: PRD] → architect → [Gate B: desain + kontrak] → db-designer
  → backend-dev ‖ frontend-dev → qa-engineer → code-reviewer ‖ security-auditor
  → (loop perbaikan ≤ 3x) → devops → tech-writer
```

- Jalankan: `/factory-run <brief>` (lanjutkan: `/factory-run --resume <slug>`). Progres: `/factory-status`, atau papan kanban lokal: `make board` lalu buka http://localhost:4747 (snapshot HTML tanpa server: `make board-html`, menulis `docs/factory/board.html`; skrip: `node .claude/factory/board.mjs [--serve]`). Hanya review diff saat ini: `/factory-review`.
- Agent ada di `.claude/agents/`; format artefak di `.claude/factory/ARTIFACTS.md`.
- Setiap stage menulis `docs/factory/<slug>/NN-<stage>.md`; stage berikutnya membaca artefak itu, bukan chat. Status ada di `STATE.md`.
- Kontrak API (`02-contract.yaml`) terkunci setelah Gate B. Perubahan = *Contract change request* dan eskalasi ke user.
- Temuan `critical`/`high` dari QA/review/security kembali ke dev agent, maksimal 3 iterasi, lalu eskalasi ke user.

## Aturan kerja
- Branch `feature/<slug>`. Commit per stage oleh orchestrator, Conventional Commits: `<type>(<slug>): stage NN <stage>`. **Jangan merge, dan jangan push/edit/commit langsung ke `main`/`master`.** Hook mengizinkan `git push` biasa ke branch kerja (tanpa `--force`, `--all`, `--mirror`, `--delete`); pipeline `/factory-run` tetap TIDAK boleh push sendiri, push hanya atas permintaan user.
- Jangan membaca/mengedit `.env` (template `.env.example` dan `.env.server` boleh). Hook di `.claude/hooks/` menegakkan ini.
- Subagent tidak memperluas scope di luar acceptance criteria; ide tambahan masuk "Out-of-scope notes".
- Konvensi teknis memakai section di atas ("API (Go) conventions", "Frontend conventions", "Adding a feature"). Jangan membuat konvensi paralel.
- Dependency baru wajib dijustifikasi terhadap budget 1 vCPU / 1 GB.
- Pembagian tulis saat paralel: backend hanya `apps/api/**`; frontend hanya `apps/web/**`, `apps/admin/**`, `packages/ui/**`; infra hanya devops. `pnpm gen:api` final dijalankan orchestrator.

## Definition of Done
- [ ] Setiap AC punya test yang lulus (nama test memuat AC-ID).
- [ ] `go test ./...` hijau; `pnpm check` bersih (gofmt, go vet, staticcheck, svelte-check).
- [ ] `pnpm gen:api` tidak menghasilkan diff, dan OpenAPI hasil huma sesuai `02-contract.yaml`.
- [ ] Tidak ada temuan `critical`/`high` terbuka di `06-qa.md`, `07-review.md`, `08-security.md`.
- [ ] `docs/API.md`, `docs/features/<FEATURE>.md`, dan `CHANGELOG.md` ter-update.
- [ ] Artefak 00–10 lengkap, `STATE.md` mutakhir, migration reversible.
- [ ] Tidak ada dependency baru tanpa justifikasi tertulis.

## Catatan
- `docs/STACK-DECISION.md` memilih Rust untuk backend; repo ini memakai varian Go (starter `go-sveltekit`). Lihat ADR bila berubah.
