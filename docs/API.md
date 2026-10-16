# API Contract

Base path: `/api`. All bodies are JSON with **camelCase** keys. The OpenAPI
spec is generated from the Go code (huma operations registered in
`apps/api/internal/*/handlers.go`) and is the
source of truth; this page is the human-readable summary.

- Spec (when `ENABLE_DOCS=true`): `GET /api/openapi.json`
- Interactive docs (when `ENABLE_DOCS=true`): `GET /api/docs`
- Offline dump: `go run ./cmd/api openapi > openapi.json`

## Conventions

### Errors

Every non-2xx response has this shape:

```json
{ "error": "Not found", "statusCode": 404 }
```

| Status | When |
|--------|------|
| 400 | Validation failed, malformed JSON, bad query params, non-UUID path id |
| 401 | Missing, invalid or expired session |
| 403 | Action disabled (e.g. sign-up turned off) |
| 404 | Resource or route not found |
| 409 | Unique conflict (e.g. email) |
| 415 | Mutation with a body whose `Content-Type` is not `application/json` |
| 429 | Rate limited (auth endpoints) |
| 500 | Unexpected error (details only in server logs) |

### Pagination

List endpoints you add should follow this shape. Query: `page` (≥ 1, default `1`), `limit` (1–100, default `20`; larger values are clamped).

```json
{ "data": [/* items */], "total": 42, "page": 1, "limit": 20 }
```

### Types

```ts
type User = {
  id: string            // UUID v7
  name: string
  email: string
  emailVerified: boolean
  image: string | null
  createdAt: string     // RFC 3339
  updatedAt: string
}

type Session = { user: User; expiresAt: string }
```

## Health

| Method | Path | Auth | Response |
|--------|------|------|----------|
| GET | `/health` | – | `200 {"status":"ok"}` — process is up (not routed by Caddy) |
| GET | `/health/ready` | – | `200 {"status":"ok"}` or `503` — DB reachable |

## Auth — `/api/auth`

Session cookie: `atlas_session` (HttpOnly, `SameSite=Lax`, `Path=/`,
`Secure` when `COOKIE_SECURE=true`). Sign-in and sign-up are rate limited per IP.

| Method | Path | Body | Response |
|--------|------|------|----------|
| POST | `/api/auth/sign-up` | `{ name, email, password }` | `201 Session` + cookie · `403` if `AUTH_ALLOW_SIGNUP=false` · `409` email taken |
| POST | `/api/auth/sign-in` | `{ email, password }` | `200 Session` + cookie · `401` invalid credentials |
| POST | `/api/auth/sign-out` | – | `204`, cookie cleared, session deleted |
| GET  | `/api/auth/session` | – | `200 Session` · `401` |

Password rules: 8–128 chars. Email is normalised to lowercase.

## Admin — `/api/admin`

Admin operations register on the `/api/admin` group, which requires a valid
session (`401` otherwise). The starter ships with no admin endpoints; add them
per feature.
