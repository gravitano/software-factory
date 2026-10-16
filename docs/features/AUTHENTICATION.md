# Authentication

Session-based auth, implemented in the Go API (`apps/api/internal/auth/`).

## Model

| Table | Key columns |
|-------|-------------|
| `users` | `id uuid` (v7), `email` (unique, lowercase), `password_hash` (argon2id PHC string), `name`, `email_verified`, `image` |
| `sessions` | `id uuid`, `token_hash bytea` (unique), `user_id` (indexed, cascade), `expires_at` (indexed), `ip_address`, `user_agent` |

## Flow

1. **Sign in:** `POST /api/auth/sign-in` verifies the password with argon2id.
   Hashing runs on a blocking thread and is capped by a semaphore, so a burst
   of logins cannot exhaust RAM or CPU on a small box.
2. The API generates 32 random bytes and sends them base64url-encoded in the
   `atlas_session` cookie. **Only the SHA-256 hash** of that token is stored, so
   a database leak does not leak usable sessions.
3. **Each authenticated request:** the `AuthUser` extractor reads the cookie,
   hashes it and looks it up:
   - in-memory cache first (`golang-lru/v2` expirable, TTL 60 s, 10k entries)
   - then Postgres (`sessions JOIN users`, expired sessions rejected)
4. **Sliding expiry:** when less than half of the session lifetime is left,
   `expires_at` is extended and the cookie refreshed.
5. **Sign out:** the session row is deleted, the cache entry is evicted and the
   cookie is cleared.

Password hashes use argon2id (m=19456 KiB, t=2, p=1) in PHC format, the same
parameters as the Rust variant, so a database can move between the two
variants without resetting passwords.

## Security notes

- **CSRF:** cookies use `SameSite=Lax`, and everything is served from a
  single origin. A mutation that carries a body must use
  `Content-Type: application/json`; any other content type (such as a
  cross-site HTML form post) is rejected with 415. Bodyless mutations
  (sign-out, DELETE) need no content type.
- **Rate limiting:** sign-in and sign-up are limited per client IP
  (`AUTH_RATE_LIMIT_PER_MINUTE`, default 30, `0` disables it). The limiter is
  an in-memory fixed window in `apps/api/internal/ratelimit/`. The client IP is
  the rightmost `X-Forwarded-For` entry, which Caddy sets, so **the API must
  never be exposed directly**. `GET /session` is not limited because the admin
  SPA calls it on every data reload.
- **Timing:** unknown emails still run a dummy argon2 verify, so response time
  does not reveal whether an account exists.
- **Sign-up** is disabled by default (`AUTH_ALLOW_SIGNUP=false`). Create admin
  users with `api seed` or enable sign-up explicitly.
- **Cleanup:** expired sessions are deleted by a background task every hour.

## Frontend usage

**Admin (SPA):**
- The root `+layout.ts` calls `GET /api/auth/session`; a `401` redirects to `/admin/login`.
- The login page posts to `/api/auth/sign-in` and then navigates to `/admin`.

**Web (SSR):** no auth today. When needed, forward the `cookie` header from
`event.request` to the API in `+page.server.ts` loads.

## Seeding an admin

```bash
# dev
pnpm --filter api seed        # uses SEED_ADMIN_EMAIL / SEED_ADMIN_PASSWORD
# production container
docker compose -f docker-compose.prod.yml exec api /app/api seed
```

Defaults (dev only): `admin@example.com` / `password123`.
