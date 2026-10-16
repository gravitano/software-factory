import http from "k6/http"

export const BASE = __ENV.BASE_URL || "http://atlas-vps"
export const NAME = __ENV.NAME || "bench"
export const DURATION = __ENV.DURATION || "30s"
export const VUS = Number(__ENV.VUS || 64)
export const SIGNIN_PATH = __ENV.SIGNIN_PATH || "/api/auth/sign-in"
export const SESSION_COOKIE = __ENV.SESSION_COOKIE || "atlas_session"

export function signIn() {
  const res = http.post(
    `${BASE}${SIGNIN_PATH}`,
    JSON.stringify({ email: "admin@example.com", password: "password123" }),
    { headers: { "Content-Type": "application/json" } },
  )
  if (res.status !== 200) throw new Error(`sign-in failed: ${res.status} ${res.body}`)
  return res.cookies[SESSION_COOKIE][0].value
}

/** Max-throughput executor: fixed VUs, no think time. */
export function closedModel() {
  return {
    discardResponseBodies: true,
    scenarios: { main: { executor: "constant-vus", vus: VUS, duration: DURATION } },
    summaryTrendStats: ["avg", "p(50)", "p(95)", "p(99)", "max"],
  }
}

/** Compact JSON result consumed by bench/report.mjs */
export function summary(data) {
  const m = data.metrics
  const d = m.http_req_duration.values
  const out = {
    name: NAME,
    rps: m.http_reqs.values.rate,
    iterationsPerSec: m.iterations ? m.iterations.values.rate : 0,
    requests: m.http_reqs.values.count,
    errorRate: m.http_req_failed ? m.http_req_failed.values.rate : 0,
    dropped: m.dropped_iterations ? m.dropped_iterations.values.count : 0,
    p50: d["p(50)"],
    p95: d["p(95)"],
    p99: d["p(99)"],
    max: d.max,
  }
  return {
    [`/results/${NAME}.json`]: JSON.stringify(out),
    stdout: `${NAME}: ${out.rps.toFixed(0)} req/s  p95=${out.p95.toFixed(1)}ms  p99=${out.p99.toFixed(1)}ms  err=${(out.errorRate * 100).toFixed(2)}%\n`,
  }
}
