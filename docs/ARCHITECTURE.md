# Architecture — Atlas (Go + SvelteKit variant)

High-performance variant of the Atlas starter kit. The goal is **speed and
resource efficiency first**:

| Target      | vCPU | RAM  |
|-------------|------|------|
| Minimum     | 1    | 1 GB |
| Recommended | 2    | 2 GB |

The whole stack (Postgres, API, web SSR, reverse proxy) runs on one box inside
that budget, with most of the RAM left for Postgres' page cache.

## Stack

| Layer          | Technology                                   | Why |
|----------------|----------------------------------------------|-----|
| API            | Go 1.27, net/http + huma v2                  | Single static binary, ~5–15 MB idle RSS, uses every core |
| DB access      | pgx v5 (pgxpool) + goose (embedded)          | Plain SQL, pooled; migrations run at startup |
| API docs       | huma (OpenAPI 3.1) + Scalar UI               | Spec generated from code; drives frontend types |
| Auth           | Own session auth (argon2id + hashed tokens)  | No framework runtime; ~400 lines, fully auditable |
| Web (public)   | SvelteKit 2 + Svelte 5, `adapter-node`       | SSR for SEO, no virtual DOM, ~20 KB JS baseline |
| Admin          | SvelteKit 2 + Svelte 5, `adapter-static` SPA | Zero server process — static files served by Caddy |
| UI             | Tailwind CSS v4 + shared `@workspace/ui`     | Shared Svelte components, shadcn-style tokens |
| API client     | `@workspace/api-client` (types from OpenAPI) | One source of truth for request/response shapes |
| Reverse proxy  | Caddy 2                                      | HTTPS, compression, static files, single origin |
| Database       | PostgreSQL 18                                | Tuned for small boxes (see `docker-compose.prod.yml`) |
| Monorepo       | pnpm workspaces + Turborepo                  | Go API is wrapped as a workspace package |

The reasoning behind these choices (vs Next.js, Nuxt, TanStack Start,
SolidStart, Go, Python, PHP/Laravel, NestJS) is in
[STACK-DECISION.md](./STACK-DECISION.md).

## Topology

```
                  ┌──────────────── Caddy :80/:443 ─────────────────┐
  Internet ────►  │  /api/*     → api:3002   (Go binary)            │
                  │  /admin/*   → /srv/admin (static SPA files)     │
                  │  /*         → web:3000   (SvelteKit SSR)        │
                  └──────────────────────────────────────────────────┘
                        api ──► postgres:5432 (internal network only)
                        web ──► api:3002       (internal URL for SSR)
```

- **Single origin.** Browser traffic for web, admin and API shares one
  origin, so there is **no CORS** and no preflight requests. Session cookies are
  first-party (`SameSite=Lax`).
- **Only Caddy is exposed.** API, web and Postgres are reachable only on the
  internal Docker network.
- **SSR talks to the API over the internal network** (`API_INTERNAL_URL`),
  never through the public URL.
- **Admin has no server.** It is built once to static files; auth is enforced
  by the API, the SPA only redirects to the login page on `401`.

## Memory budget (1 GB box)

| Process            | Limit (`mem_limit`) | Typical RSS |
|--------------------|---------------------|-------------|
| Postgres           | 384 MB              | 100–250 MB (grows with cache) |
| API (Go)           | 128 MB (`GOMEMLIMIT` 100 MiB) | 5–50 MB |
| Web (SvelteKit)    | 192 MB              | 50–90 MB |
| Caddy              | 128 MB (`GOMEMLIMIT` 100 MiB) | 30–60 MB |
| OS + Docker        | —                   | ~150 MB |

How to measure: [PERFORMANCE.md](./PERFORMANCE.md).

## Repository layout

```
atlas/
├── apps/
│   ├── api/                 # Go (net/http + huma) — REST API, port 3002
│   │   ├── cmd/api/main.go  # CLI entry: serve | migrate | seed | openapi | healthcheck
│   │   └── internal/
│   │       ├── app/         # Router, middleware wiring, OpenAPI; integration tests (*_test.go)
│   │       ├── config/      # Env configuration
│   │       ├── db/          # pgx pool, goose migrations (db/migrations/*.sql)
│   │       ├── httpx/       # ErrorResponse { error, statusCode }, middleware, Optional[T], Problems
│   │       ├── auth/        # sign-up/in/out, session cache, argon2id
│   │       ├── ratelimit/   # per-IP fixed window
│   │       └── seed/        # admin user
│   ├── web/                 # SvelteKit SSR public site, port 3000
│   └── admin/               # SvelteKit SPA (base path /admin), port 3001 in dev
├── packages/
│   ├── ui/                  # Shared Svelte components + Tailwind theme
│   └── api-client/          # OpenAPI-generated types + typed fetch client
├── docker/                  # Dockerfiles + Caddyfile
└── docs/
```

## Request flow

### Public page (e.g. `/widgets`)

1. Caddy → web (`+page.server.ts` load).
2. Load calls `GET {API_INTERNAL_URL}/api/widgets?...` through a small
   in-process TTL cache (identical queries within the TTL skip the API).
3. SvelteKit renders HTML and sets `Cache-Control` so a CDN in front (if any)
   can cache it too.

### Admin action (e.g. update a widget)

1. Browser SPA → `PUT /api/admin/widgets/:id` (same origin, cookie attached).
2. The `/api/admin` group middleware resolves the session: in-memory cache first
   (TTL 60 s), database on miss.
3. Handler → repository (pgx) → JSON response.
4. SPA calls `invalidateAll()` to reload page data.

## API internals

```
huma operation (typed input struct: query / path / body)
  → repository (pgx queries, returns models)
  → typed output struct → JSON (camelCase tags)
```

There is intentionally no separate "service" layer: for most endpoints it
would be a pass-through. Add one per feature when real business logic appears.

- **Errors:** every error (including huma validation and unknown routes) serialises to
  `{ "error": "...", "statusCode": 404 }`.
- **Validation:** huma checks types and required fields; handlers apply the
  domain rules. Failures return 400.
- **Pagination:** `limit` is clamped to 100 on every list endpoint.
- **Timeouts:** every request has a 10 s context deadline; DB pool acquire
  times out after 3 s (503).
- **Graceful shutdown:** SIGTERM drains in-flight requests before exit.

## Environments

| Concern        | Development                          | Production |
|----------------|--------------------------------------|------------|
| Entry          | web :3000, admin :3001/admin, api :3002 | Caddy :80/:443 |
| Same origin    | Vite proxies `/api` → :3002          | Caddy routes `/api` |
| API docs       | `ENABLE_DOCS=true` → `/api/docs`     | disabled by default |
| Cookies        | `COOKIE_SECURE=false`                | `COOKIE_SECURE=true` |
| Migrations     | on API start (`RUN_MIGRATIONS=true`) | on API start |
