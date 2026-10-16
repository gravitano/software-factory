// API: session check (cookie → session cache/DB lookup), the cost every admin request pays
import http from "k6/http"
import { BASE, SESSION_COOKIE, closedModel, signIn, summary } from "./lib.js"

export const options = closedModel()
export function setup() {
  return { token: signIn() }
}
export default function ({ token }) {
  http.get(`${BASE}/api/auth/session`, { cookies: { [SESSION_COOKIE]: token } })
}
export const handleSummary = summary
