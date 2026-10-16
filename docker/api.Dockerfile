# syntax=docker/dockerfile:1
# =============================================================================
# Atlas API (Go) — static binary, module/build caches mounted between builds
# =============================================================================
FROM golang:1 AS builder
WORKDIR /src
COPY apps/api/go.mod apps/api/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY apps/api/ .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# -----------------------------------------------------------------------------
# Runtime: distroless static (CA certs, no shell, no libc) as non-root
# -----------------------------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot AS runner
WORKDIR /app
COPY --from=builder /out/api /app/api

ENV HOST=0.0.0.0 \
    PORT=3002 \
    LOG_LEVEL=info \
    RUN_MIGRATIONS=true \
    COOKIE_SECURE=true

EXPOSE 3002
ENTRYPOINT ["/app/api"]
CMD ["serve"]
