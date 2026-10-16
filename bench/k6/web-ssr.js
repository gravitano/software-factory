// Web SSR: home page (no API call, measures the Node SSR floor)
import http from "k6/http"
import { BASE, closedModel, summary } from "./lib.js"

export const options = closedModel()
export default function () {
  http.get(`${BASE}/`)
}
export const handleSummary = summary
