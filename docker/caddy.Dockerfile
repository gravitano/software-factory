# syntax=docker/dockerfile:1
# =============================================================================
# Caddy edge: reverse proxy for api/web + serves the static admin SPA
# =============================================================================
FROM node:22-alpine AS base
ENV PNPM_HOME=/pnpm PATH=/pnpm:$PATH
RUN corepack enable && corepack prepare pnpm@10.4.1 --activate

FROM base AS admin
WORKDIR /app
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/admin/package.json apps/admin/
COPY packages/ui/package.json packages/ui/
COPY packages/api-client/package.json packages/api-client/
RUN --mount=type=cache,id=pnpm,target=/pnpm/store \
    pnpm install --frozen-lockfile --filter admin...
COPY packages packages
COPY apps/admin apps/admin
RUN pnpm --filter admin build

FROM caddy:2-alpine AS runner
COPY docker/Caddyfile /etc/caddy/Caddyfile
COPY --from=admin /app/apps/admin/build /srv/admin
