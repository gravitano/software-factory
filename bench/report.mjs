// Aggregates bench/results/<profile>/*.json + *.stats into REPORT.md
import { readFileSync, readdirSync, writeFileSync, existsSync } from "node:fs"

const profile = process.argv[2] ?? "1c1g"
const dir = `bench/results/${profile}`
const slo = Number(process.env.SLO_P95_MS ?? 300)

const toMiB = (s) => {
  const m = /([\d.]+)\s*([KMG]i?B)/.exec(s ?? "")
  if (!m) return 0
  const f = { KiB: 1 / 1024, KB: 1 / 1024, MiB: 1, MB: 1, GiB: 1024, GB: 1024 }[m[2]] ?? 1
  return Number(m[1]) * f
}

function stats(name) {
  const file = `${dir}/${name}.stats`
  if (!existsSync(file)) return { cpu: 0, mem: 0 }
  const rows = readFileSync(file, "utf8").trim().split("\n").filter(Boolean)
  const cpu = rows.map((r) => parseFloat(r))
  const mem = rows.map((r) => toMiB(r.split(" ").slice(1).join(" ")))
  return {
    cpu: cpu.length ? cpu.reduce((a, b) => a + b, 0) / cpu.length : 0,
    mem: Math.max(0, ...mem),
  }
}

const results = readdirSync(dir)
  .filter((f) => f.endsWith(".json"))
  .map((f) => JSON.parse(readFileSync(`${dir}/${f}`, "utf8")))

const fmt = (n, d = 0) => Number(n).toFixed(d)
// Page views per journey iteration; keep in sync with PAGES in k6/journey.js.
const PAGE_VIEWS = 1
const labels = {
  "api-session": "API · session check (cookie auth)",
  "web-ssr": "Web · SSR home page",
  login: "API · sign-in (argon2id)",
}

let md = `# Benchmark — profile \`${profile}\`\n\n_Generated ${new Date().toISOString()}_\n\n`

md += `## Idle memory\n\n| Container | Memory |\n|---|---|\n`
for (const line of readFileSync(`${dir}/idle-mem.tsv`, "utf8").trim().split("\n")) {
  const [name, mem] = line.split("\t")
  md += `| ${name} | ${mem.split(" / ")[0]} |\n`
}

md += `\n## Throughput (closed model, no think time)\n\n`
md += `| Scenario | req/s | p50 ms | p95 ms | p99 ms | errors | stack CPU avg | stack mem peak |\n|---|---:|---:|---:|---:|---:|---:|---:|\n`
for (const key of Object.keys(labels)) {
  const r = results.find((x) => x.name === key)
  if (!r) continue
  const s = stats(key)
  md += `| ${labels[key]} | **${fmt(r.rps)}** | ${fmt(r.p50, 1)} | ${fmt(r.p95, 1)} | ${fmt(r.p99, 1)} | ${fmt(r.errorRate * 100, 2)}% | ${fmt(s.cpu)}% | ${fmt(s.mem)} MiB |\n`
}

const journeys = results
  .filter((r) => r.name.startsWith("journey-"))
  .map((r) => ({ ...r, rate: Number(r.name.split("-")[1]) }))
  .sort((a, b) => a.rate - b.rate)

if (journeys.length) {
  md += `\n## Visitor capacity (open model)\n\nEach visitor loads ${PAGE_VIEWS} SSR page(s) (see \`PAGES\` in bench/k6/journey.js).\nSLO: p95 < ${slo} ms, errors < 1%.\n\n`
  md += `| Visitors/s | Page views/s | p95 ms | p99 ms | errors | dropped | stack CPU avg | stack mem peak | SLO |\n|---:|---:|---:|---:|---:|---:|---:|---:|:---:|\n`
  let best = null
  for (const r of journeys) {
    const s = stats(r.name)
    const ok = r.p95 < slo && r.errorRate < 0.01 && r.dropped <= r.iterationsPerSec
    if (ok) best = r
    md += `| ${r.rate} | ${fmt(r.rps)} | ${fmt(r.p95, 1)} | ${fmt(r.p99, 1)} | ${fmt(r.errorRate * 100, 2)}% | ${r.dropped} | ${fmt(s.cpu)}% | ${fmt(s.mem)} MiB | ${ok ? "✅" : "❌"} |\n`
  }
  if (best) {
    md += `\n**Sustainable: ${best.rate} visitors/s ≈ ${fmt(best.rate * PAGE_VIEWS)} page views/s ≈ ${fmt((best.rate * 86400) / 1e6, 1)} M visitors/day at constant load.**\n`
    md += `Concurrent users (Little's law, 2-minute sessions): ≈ ${fmt(best.rate * 120)}.\n`
  }
}

writeFileSync(`${dir}/REPORT.md`, md)
