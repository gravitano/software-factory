#!/usr/bin/env bash
# Start the production stack as a simulated VPS: all services pinned to the
# profile's CPU core(s), production memory limits, seeded admin user.
#
#   bench/stack.sh 1c1g     # 1 vCPU / 1 GB  (or 2c2g)
#   bench/stack.sh down
set -euo pipefail
cd "$(dirname "$0")/.."

PROFILE=${1:-1c1g}
compose() {
  docker compose -p atlas-bench -f docker-compose.prod.yml -f bench/docker-compose.bench.yml \
    --env-file "bench/profiles/${PROFILE}.env" "$@"
}

if [[ $PROFILE == down ]]; then
  PROFILE=1c1g compose down -v --remove-orphans
  exit 0
fi
[[ -f bench/profiles/$PROFILE.env ]] || { echo "unknown profile: $PROFILE" >&2; exit 1; }

echo "▶ starting stack ($PROFILE)"
compose up -d --no-build --force-recreate
until [[ $(curl -s -o /dev/null -w '%{http_code}' http://localhost:${BENCH_HTTP_PORT:-8080}/api/auth/session) == 401 ]]; do sleep 1; done

echo "▶ seeding admin"
compose exec -T api /app/api seed >/dev/null

echo "▶ ready on http://localhost:${BENCH_HTTP_PORT:-8080}"
docker stats --no-stream --format 'table {{.Name}}\t{{.MemUsage}}\t{{.CPUPerc}}' $(compose ps -q)
