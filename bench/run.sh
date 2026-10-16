#!/usr/bin/env bash
# Run the benchmark suite against the stack started by bench/stack.sh.
# Deliberately gentle on the host: short runs, pauses, k6 capped to 2 cores.
#
#   bench/run.sh 1c1g
#   DURATION=30s VUS=64 bench/run.sh 2c2g
#   SCENARIOS="api-session web-ssr" RATES="10 50" bench/run.sh 1c1g
set -euo pipefail
cd "$(dirname "$0")/.."

PROFILE=${1:-1c1g}
DURATION=${DURATION:-20s}
VUS=${VUS:-32}
SCENARIOS=${SCENARIOS:-"api-session web-ssr login"}
RATES=${RATES:-"50 100 200 400 800"}
SLO_P95_MS=${SLO_P95_MS:-300}
PAUSE=${PAUSE:-5}
K6_CPUSET=${K6_CPUSET:-6-7}
OUT="bench/results/$PROFILE"
NET=atlas-bench_internal

mkdir -p "$OUT"
[[ ${CLEAN:-1} == 1 ]] && rm -f "$OUT"/*.json "$OUT"/*.stats "$OUT"/*.tsv
CONTAINERS=$(docker ps -q --filter label=com.docker.compose.project=atlas-bench)
[[ -n $CONTAINERS ]] || { echo "stack not running — bench/stack.sh $PROFILE" >&2; exit 1; }

docker stats --no-stream --format '{{.Name}}\t{{.MemUsage}}' $CONTAINERS > "$OUT/idle-mem.tsv"

sample() { # sums CPU% and memory of all stack containers, one line per sample
  while true; do
    docker stats --no-stream --format '{{.CPUPerc}} {{.MemUsage}}' $CONTAINERS 2>/dev/null \
      | awk '{ gsub("%","",$1); cpu+=$1; v=$2; u=v; gsub(/[0-9.]/,"",u); gsub(/[A-Za-z]/,"",v);
               m = (u=="GiB") ? v*1024 : (u=="KiB" ? v/1024 : v); mem+=m }
             END { printf "%.1f %.1fMiB\n", cpu, mem }' >> "$1"
  done
}

k6run() { # $1 = result name, $2 = script, extra docker args...
  local name=$1 script=$2; shift 2
  sample "$OUT/$name.stats" & local sampler=$!
  docker run --rm --network $NET --cpuset-cpus "$K6_CPUSET" --cpus 2 \
    -v "$PWD/bench/k6:/scripts:ro" -v "$PWD/$OUT:/results" \
    -e BASE_URL=http://caddy -e NAME="$name" -e DURATION="$DURATION" -e VUS="$VUS" -e SIGNIN_PATH="${SIGNIN_PATH:-/api/auth/sign-in}" -e SESSION_COOKIE="${SESSION_COOKIE:-atlas_session}" "$@" \
    grafana/k6 run --quiet --no-color "/scripts/$script.js" 2>&1 | grep -E 'req/s' || true
  kill $sampler 2>/dev/null || true
  wait $sampler 2>/dev/null || true
  sleep "$PAUSE"
}

echo "━━ throughput ($VUS VUs, $DURATION each)"
for s in $SCENARIOS; do k6run "$s" "$s"; done

echo "━━ visitor capacity (open model, SLO p95 < ${SLO_P95_MS}ms, errors < 1%)"
for rate in $RATES; do
  k6run "journey-$rate" journey -e RATE="$rate"
  node -e '
    const r = require(process.argv[1]);
    process.exit(r.p95 < Number(process.argv[2]) && r.errorRate < 0.01 && r.dropped <= r.iterationsPerSec ? 0 : 1)
  ' "$PWD/$OUT/journey-$rate.json" "$SLO_P95_MS" || { echo "   SLO broken at $rate visitors/s — stopping"; break; }
done

SLO_P95_MS=$SLO_P95_MS node bench/report.mjs "$PROFILE"
echo "report: $OUT/REPORT.md"
