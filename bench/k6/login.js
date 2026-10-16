// Sign-in throughput (argon2id — intentionally CPU/RAM heavy)
import http from "k6/http"
import { BASE, closedModel, summary } from "./lib.js"

export const options = closedModel()
const body = JSON.stringify({ email: "admin@example.com", password: "password123" })
export default function () {
  http.post(`${BASE}/api/auth/sign-in`, body, { headers: { "Content-Type": "application/json" } })
}
export const handleSummary = summary
