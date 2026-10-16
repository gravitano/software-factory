# Performance

The starter ships with no domain data, so the bundled scenarios measure the
fixed costs (SSR floor, session lookup, argon2id). Add a scenario for every
hot path you build. Reference numbers for a product-catalog app on the same
stack are in `docs/PERFORMANCE.md` on the `variant/go-sveltekit` branch.

## Method

The production images (`docker-compose.prod.yml`) run as a **simulated VPS**:
- **CPU:** every container is pinned to the same core(s) with `cpuset`
  (`bench/docker-compose.bench.yml`), so Postgres, API, web and Caddy compete
  for CPU exactly as on a real 1- or 2-vCPU box.
- **Memory:** limits are the production `mem_limit` values from the profile
  env (`bench/profiles/*.env`).
- **Data:** only the seeded admin user. Seed your own tables in `bench/stack.sh`.

k6 runs in a separate container pinned to other cores (capped at 2 CPUs) and
talks to Caddy over the Docker network.

```bash
docker compose -f docker-compose.prod.yml build
bench/stack.sh 1c1g            # or 2c2g
bench/run.sh 1c1g              # results → bench/results/1c1g/REPORT.md
bench/stack.sh down
```

| Scenario | What it measures |
|----------|------------------|
| `api-session` | `GET /api/auth/session` with a session cookie (the auth cost of every admin request) |
| `web-ssr` | `/` through SvelteKit SSR (no API call) |
| `login` | `POST /api/auth/sign-in` (argon2id, deliberately expensive) |
| `journey-R` | Open model: R new visitors/s, each loading the pages listed in `PAGES` (`bench/k6/journey.js`) |

Throughput scenarios use 32 VUs with no think time for 20 s. Visitor capacity
steps up the arrival rate until the SLO breaks (**p95 < 300 ms, < 1% errors,
no dropped iterations**).

### Adding a scenario

1. Add `bench/k6/<name>.js` (copy `api-session.js`; use `signIn()` from
   `lib.js` for admin routes).
2. Add a label for it in `bench/report.mjs`, and add it to `SCENARIOS` in
   `bench/run.sh`.
3. For public pages, append them to `PAGES` in `journey.js` and update
   `PAGE_VIEWS` in `report.mjs`.

**Caveats:** a shared VPS vCPU is often a single hyperthread and is usually
slower than a laptop core. Budget roughly **50–70% of laptop numbers** on a
budget VPS. At 2 vCPU, k6 (capped at 2 CPUs) may itself limit the fastest API
scenarios.

## Findings fixed by benchmarking

1. **API OOM under login bursts.**
   - Symptom: argon2id allocates about 19 MiB per hash. glibc raised its
     dynamic mmap threshold and kept those buffers in per-thread arenas
     across the blocking pool, so RSS grew past the 128 MiB limit and the
     container was OOM-killed.
   - Fix: `MALLOC_MMAP_THRESHOLD_=1048576` and `MALLOC_ARENA_MAX=2` in
     `docker/api.Dockerfile`. Idle RSS went back to about 3 MiB.
2. **Caddy stalls at 64 MiB.**
   - Symptom: at about 1,000 open connections, latency through Caddy reached
     2–6 s while web and API answered directly in under 5 ms.
   - Fix: raising the limit to 128 MiB and setting `GOMEMLIMIT=100MiB` brought
     p95 back to about 10 ms at the same load.

## Tuning rules

- **Keep `DB_MAX_CONNECTIONS` small.** Use 10 at 1 vCPU and 20 at 2 vCPU.
  More connections than cores × 2–4 only adds contention.
- **Argon2 concurrency is capped at 2** (`internal/auth/password.go`). Login
  throughput scales with cores, not with that cap.
- **Web SSR stays JS-free and cached.** Pages that need client JS should opt
  in individually (`export const csr = true`).
- **Go services need a `GOMEMLIMIT`** about 80% of their container limit.
- **Re-run `bench/run.sh`** after changing a hot path and compare with the
  previous `bench/results/<profile>/REPORT.md`.
