# Deployment

Target: a single VPS with Docker. Sized by default for **1 vCPU / 1 GB**;
**2 vCPU / 2 GB** is recommended.

```
docker-compose.prod.yml
├── caddy     :80/:443  (only exposed service; also serves the admin SPA)
├── web       :3000     (SvelteKit SSR, internal)
├── api       :3002     (Go, internal; runs DB migrations on start)
└── postgres  :5432     (internal, tuned for small boxes)
```

## Images

| Image | Dockerfile | Contents | Approx. size |
|-------|------------|----------|--------------|
| `api` | `docker/api.Dockerfile` | distroless + one static-ish binary | ~35 MB |
| `web` | `docker/web.Dockerfile` | node:22-alpine + `build/` (deps bundled) | ~60 MB |
| `caddy` | `docker/caddy.Dockerfile` | caddy:2-alpine + admin static files | ~50 MB |

CI builds and pushes them to your registry:
- GitHub: `.github/workflows/deploy.yml` pushes to GHCR.
- GitLab: `.gitlab-ci.yml` pushes to the GitLab registry.

**Build in CI, not on the VPS.** Vite builds need more RAM than a 1 GB box has.

## First-time server setup

```bash
# 1. Docker + compose plugin (Ubuntu/Debian)
curl -fsSL https://get.docker.com | sh

# 2. Swap as a safety net on 1 GB boxes (not a substitute for sizing)
sudo fallocate -l 1G /swapfile && sudo chmod 600 /swapfile
sudo mkswap /swapfile && sudo swapon /swapfile
echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab
echo 'vm.swappiness=10' | sudo tee /etc/sysctl.d/99-swappiness.conf && sudo sysctl --system

# 3. App directory + env
sudo mkdir -p /opt/atlas && sudo chown $USER /opt/atlas
cd /opt/atlas
# copy docker-compose.prod.yml and .env.server (renamed to .env), then edit .env
```

Point your domain's A/AAAA record at the server and set
`SITE_ADDRESS=your-domain.com`. Caddy then obtains and renews HTTPS
certificates automatically; ports 80 and 443 must be open.

## Deploy / update

```bash
cd /opt/atlas
export DOCKER_REGISTRY=ghcr.io/your-org/atlas IMAGE_TAG=main-abc1234
docker compose -f docker-compose.prod.yml pull
docker compose -f docker-compose.prod.yml up -d --no-build --remove-orphans
```

- Migrations run automatically when `api` starts (`RUN_MIGRATIONS=true`).
- Create or reset the admin user (reads `SEED_ADMIN_EMAIL` and
  `SEED_ADMIN_PASSWORD` from `.env`):

```bash
docker compose -f docker-compose.prod.yml exec api /app/api seed
```

The CI deploy jobs run exactly these steps over SSH.

## Environment variables

| Variable | Service | Default | Notes |
|----------|---------|---------|-------|
| `SITE_ADDRESS` | caddy | `:80` | Domain for automatic HTTPS |
| `POSTGRES_USER` / `POSTGRES_DB` | postgres, api | `atlas` | |
| `POSTGRES_PASSWORD` | postgres, api | **required** | |
| `COOKIE_SECURE` | api | `true` | Set `false` only for plain-HTTP testing |
| `AUTH_ALLOW_SIGNUP` | api | `false` | Public sign-up |
| `AUTH_RATE_LIMIT_PER_MINUTE` | api | `30` | Per IP on `/api/auth/*`; `0` disables it |
| `ENABLE_DOCS` | api | `false` | `/api/docs` + `/api/openapi.json` |
| `DB_MAX_CONNECTIONS` | api | `10` | Pool size |
| `LOG_LEVEL` | api | `info` | `debug`, `info`, `warn` or `error` (JSON logs) |
| `API_GOMEMLIMIT` | api | `100MiB` | Go GC target, ~80% of `API_MEM` |
| `SEED_ADMIN_EMAIL` / `SEED_ADMIN_PASSWORD` | api | – | Used by `api seed` |
| `DOCKER_REGISTRY` / `IMAGE_TAG` | all | `atlas` / `latest` | Image source |

## Sizing

| Setting | 1 vCPU / 1 GB (default) | 2 vCPU / 2 GB |
|---------|-------------------------|---------------|
| `PG_MEM` | 384m | 900m |
| `PG_SHARED_BUFFERS` | 128MB | 512MB |
| `PG_EFFECTIVE_CACHE_SIZE` | 384MB | 1GB |
| `PG_WORK_MEM` | 4MB | 8MB |
| `PG_MAX_CONNECTIONS` | 30 | 30 |
| `DB_MAX_CONNECTIONS` | 10 | 20 |
| `API_MEM` | 128m | 256m |
| `WEB_MEM` / `WEB_HEAP_MB` | 192m / 128 | 384m / 256 |
| `CADDY_MEM` | 128m | 128m |

The 2 GB values are in `.env.server`; uncomment them there.

## Operations

```bash
# Logs (rotated: 3 × 10 MB per container)
docker compose -f docker-compose.prod.yml logs -f api

# Resource usage
docker stats

# Backup
docker compose -f docker-compose.prod.yml exec -T postgres \
  pg_dump -U atlas -Fc atlas > backup-$(date +%F).dump

# Restore
docker compose -f docker-compose.prod.yml exec -T postgres \
  pg_restore -U atlas -d atlas --clean < backup.dump
```

## Security checklist

- [ ] Strong `POSTGRES_PASSWORD` and `SEED_ADMIN_PASSWORD`; `.env` has mode 600
- [ ] Only ports 22/80/443 open (`ufw allow OpenSSH && ufw allow 80,443/tcp && ufw enable`)
- [ ] `COOKIE_SECURE=true` and a real domain in `SITE_ADDRESS`
- [ ] `ENABLE_DOCS=false` in production (or protect it)
- [ ] Automated `pg_dump` backups copied off the box
- [ ] The API is never exposed directly: its rate limiter trusts `X-Forwarded-For` from Caddy
