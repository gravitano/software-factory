# Stack Decision Record

**Date:** 2026-09-29 · **Status:** Accepted

**Branches:**
- `variant/rust-sveltekit`: Rust API.
- `variant/go-sveltekit`: Go API. Same frontend, contract and schema; see the Go addendum below.

## Context

The original Atlas starter (NestJS + two Next.js apps + Postgres) runs four
heavy processes on one box. Estimated RSS is 350–650 MB for the apps alone,
before Postgres, which leaves no headroom on a 1 vCPU / 1 GB VPS.

Requirements for this variant:

1. Prioritise speed and resource efficiency: at least 1 vCPU / 1 GB, 2 vCPU / 2 GB recommended.
2. Keep the app surface: a public SSR site, an authenticated admin SPA and a REST API.
3. Development is done mostly by Claude Code. Learning curve and typing speed
   carry little weight. Runtime characteristics, ecosystem maturity and
   human readability during incidents still matter.

## Frontend options

Numbers are rough estimates, not measurements (see [PERFORMANCE.md](./PERFORMANCE.md)).

| Criterion | Next.js 16 | Nuxt 4 | TanStack Start | **SvelteKit** | SolidStart 2 |
|---|---|---|---|---|---|
| Virtual DOM | yes | yes (Vapor RC) | yes | **no** | no |
| Baseline client JS (gzip) | ~90–110 KB | ~50–60 KB | ~70–80 KB | **~15–25 KB** | ~15–20 KB |
| SSR server RSS | 120–250 MB | 80–150 MB | 70–130 MB | **50–80 MB** | 50–80 MB |
| Maturity (Sep 2026) | mature | mature | v1 RC | **mature** | 2.0 just released; Solid 2.0 core in beta |
| shadcn-style UI | shadcn/ui | shadcn-vue | shadcn/ui | shadcn-svelte | solid-ui (thin) |

**Vue Vapor Mode** was evaluated separately. As of Sep 2026:
- Vue 3.6 (the release with Vapor) is still a release candidate.
- Nuxt does not fully support Vapor yet.
- VDOM-based UI libraries such as Reka UI and shadcn-vue need `vaporInteropPlugin`, which brings the VDOM runtime back.
- Vapor's gains are mostly client-side, so they do not reduce VPS CPU or RAM.

**Decision: SvelteKit.** It matches Solid's efficiency with a stable, mature
framework and component ecosystem. SolidStart is worth revisiting once Solid
2.0 is stable.

## Backend options

| Criterion | **Rust (axum)** | Go | Python (FastAPI) | PHP (FrankenPHP) | Laravel (+Octane) | NestJS |
|---|---|---|---|---|---|---|
| Idle RSS | **5–15 MB** | 10–25 MB | 60–120 MB | 30–60 MB | 80–150 MB | 90–150 MB |
| Throughput / core | **highest** | very high | low–medium | medium | low–medium | medium |
| p99 stability | **best (no GC)** | very good | medium | good | medium | medium |
| Batteries (auth/ORM) | assemble | assemble | medium | minimal | most complete | complete |
| Deploy artefact | **1 binary ~10 MB** | 1 binary | image 150 MB+ | image ~100 MB | image 150 MB+ | image 200 MB+ |
| Build time | slow (minutes, cached in CI) | fast | none | none | none | medium |

**Decision: Rust.** With development cost equalised, Rust wins on the primary
criteria: memory, latency stability and throughput. Go is the fallback if the
team cannot read Rust during incidents.

Laravel and Python were rejected because they work against the efficiency
goal. Laravel + Filament remains the right pick when time-to-feature matters
more than resources.

## Consequences

- **No auth framework.** better-auth is TypeScript-only, so sessions are
  implemented in the API (argon2id password hashes, SHA-256-hashed opaque
  tokens, in-memory session cache).
- **Admin becomes a static SPA.** Admin runs no Node process; Caddy serves the files.
- **Single origin behind Caddy.** CORS is removed entirely.
- **Frontend types are generated from the API's OpenAPI spec**
  (`@workspace/api-client`), replacing the hand-maintained `packages/features`.
- **Contributors need Rust installed** (`rustup`) in addition to Node/pnpm.
- **Rust CI builds are slower.** Dockerfiles use `cargo-chef` layer caching to compensate.

## Addendum: Go variant (`variant/go-sveltekit`)

A Go API was built as a drop-in replacement for the Rust one:
- **Same:** routes, JSON shapes, error format, cookie and env vars, CLI,
  database schema and argon2id parameters.
- **Stack:** `net/http` + huma v2 (OpenAPI 3.1), pgx v5, goose, and
  golang-lru for the session cache.

**Why keep both**

| | Rust | Go |
|---|---|---|
| Runtime efficiency | Highest; no GC | Very high; the GC is bounded by `GOMEMLIMIT` |
| Build time (CI, cold) | Minutes | Seconds |
| Readability for a typical team | Harder during incidents | Easier; large hiring pool |
| Binary / image | ~7 MB / ~35 MB | ~12 MB / ~23 MB (static, distroless) |

Measured throughput and memory for both (with a sample product catalog) are in `docs/PERFORMANCE.md` on the `variant/go-sveltekit` branch.
Choose Go when team familiarity and fast builds matter more than the last
few percent of throughput. Otherwise choose Rust.
