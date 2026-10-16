# Atlas Starter — Go + SvelteKit

Empty full-stack starter kit tuned for **speed and resource efficiency**. It
runs comfortably on a **1 vCPU / 1 GB** VPS; **2 vCPU / 2 GB** is recommended.

What's included: session auth (admin sign-in, optional sign-up), an empty
SSR public site, an empty admin SPA behind the login, shared UI components,
a typed API client generated from OpenAPI, the production Docker/Caddy stack
and the benchmark harness. No domain features — start with
[docs/features/ADDING-A-FEATURE.md](docs/features/ADDING-A-FEATURE.md).

| Part | Stack |
|------|-------|
| API | Go · net/http + huma (OpenAPI 3.1) · pgx · goose · PostgreSQL 18 |
| Web | SvelteKit (Svelte 5) SSR, `adapter-node` |
| Admin | SvelteKit SPA, static files served by Caddy |
| Edge | Caddy (HTTPS, compression, single origin) |
| Monorepo | pnpm workspaces + Turborepo |

> This is `starter/go-sveltekit`. The same stack with a full sample products
> feature (public catalog + admin CRUD) lives on `variant/go-sveltekit`.
> Rationale: [docs/STACK-DECISION.md](docs/STACK-DECISION.md).

## Requirements

- Node.js ≥ 22 and pnpm 10 (`corepack enable`)
- Go 1.27+ (`brew install go`)
- Docker (for Postgres)

## Quick start

```bash
pnpm install
docker compose up -d                  # Postgres on :5434
cp apps/api/.env.example apps/api/.env
pnpm --filter api seed                # migrations + admin user
pnpm dev                              # api :3002, web :3000, admin :3001/admin
```

| URL | What |
|-----|------|
| http://localhost:3000 | Public web (SSR) |
| http://localhost:3001/admin | Admin (sign in with `admin@example.com` / `password123`) |
| http://localhost:3002/api/docs | API reference (Scalar) |

## Commands

`make` lists shortcuts for everything below (`make setup`, `make dev`,
`make test`, `make gen-api`, `make bench PROFILE=1c1g`, …). Go targets fall
back to the `golang` Docker image when Go is not installed locally.

```bash
pnpm dev          # all apps in watch mode
pnpm build        # build everything
pnpm check        # svelte-check + gofmt/go vet/staticcheck
pnpm test         # API integration tests (needs Postgres)
pnpm gen:api      # regenerate OpenAPI spec + frontend types after API changes
pnpm format       # prettier (run `gofmt -w .` in apps/api for Go)
```

## Production

```bash
docker compose -f docker-compose.prod.yml up -d --build   # caddy :80, everything else internal
```

See [DEPLOYMENT.md](DEPLOYMENT.md) for VPS setup, sizing and CI.

## Performance

Benchmarks run the production stack as a simulated VPS: every container is
pinned to the same CPU core(s), with production memory limits.

```bash
docker compose -f docker-compose.prod.yml build
bench/stack.sh 1c1g && bench/run.sh 1c1g   # or 2c2g; bench/stack.sh down
```

Methodology and how to add scenarios: [docs/PERFORMANCE.md](docs/PERFORMANCE.md).

## Documentation

- [Architecture](docs/ARCHITECTURE.md)
- [API contract](docs/API.md)
- [Stack decision record](docs/STACK-DECISION.md)
- [Performance & benchmarks](docs/PERFORMANCE.md)
- Features: [Authentication](docs/features/AUTHENTICATION.md) · [Adding a feature](docs/features/ADDING-A-FEATURE.md)
