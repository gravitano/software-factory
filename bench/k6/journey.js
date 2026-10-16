// Open model: RATE new visitors per second, each loading every page in PAGES.
// Used to find sustainable visitors/second. Add your public pages to PAGES
// (and keep PAGE_VIEWS in bench/report.mjs in sync).
import http from "k6/http"
import { check } from "k6"
import { BASE, DURATION, summary } from "./lib.js"

const RATE = Number(__ENV.RATE || 10)
const PAGES = ["/"]

export const options = {
  discardResponseBodies: true,
  scenarios: {
    visitors: {
      executor: "constant-arrival-rate",
      rate: RATE,
      timeUnit: "1s",
      duration: DURATION,
      preAllocatedVUs: Math.min(200, Math.max(20, RATE)),
      maxVUs: Math.min(600, Math.max(50, RATE * 2)),
    },
  },
  summaryTrendStats: ["avg", "p(50)", "p(95)", "p(99)", "max"],
}

export default function () {
  for (const path of PAGES) {
    check(http.get(`${BASE}${path}`), { ok: (r) => r.status === 200 })
  }
}

export const handleSummary = summary
