#!/usr/bin/env node
// Kanban lokal untuk Software Factory. Tanpa dependency (Node >= 22).
//   node .claude/factory/board.mjs                 -> tulis docs/factory/board.html (snapshot)
//   node .claude/factory/board.mjs --serve [port]  -> http://localhost:4747, refresh otomatis tiap 3 detik
// Sumber data: docs/factory/<slug>/STATE.md dan tabel temuan di 06/07/08.
import { readFileSync, writeFileSync, readdirSync, existsSync, statSync, mkdirSync } from 'node:fs'
import { createServer } from 'node:http'
import { join, dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const root = resolve(here, '../..')
const factoryDir = join(root, 'docs/factory')

const STAGES = [
  ['00', 'intake', 'orchestrator'],
  ['01', 'prd', 'product-analyst'],
  ['02', 'design', 'architect'],
  ['03', 'db', 'db-designer'],
  ['04', 'backend', 'backend-dev'],
  ['05', 'frontend', 'frontend-dev'],
  ['06', 'qa', 'qa-engineer'],
  ['07', 'review', 'code-reviewer'],
  ['08', 'security', 'security-auditor'],
  ['09', 'devops', 'devops'],
  ['10', 'docs', 'tech-writer'],
]

function read(path) {
  try {
    return readFileSync(path, 'utf8')
  } catch {
    return null
  }
}

function frontMatter(text) {
  const m = text?.match(/^---\n([\s\S]*?)\n---/)
  const out = {}
  if (!m) return out
  for (const line of m[1].split('\n')) {
    const kv = line.match(/^([\w-]+):\s*(.*?)\s*(#.*)?$/)
    if (kv) out[kv[1]] = kv[2]
  }
  return out
}

function tableRows(text) {
  if (!text) return []
  return text
    .split('\n')
    .filter((l) => l.trim().startsWith('|'))
    .map((l) => l.trim().replace(/^\||\|$/g, '').split('|').map((c) => c.trim()))
    .filter((cells) => !cells.every((c) => /^:?-{2,}:?$/.test(c)))
}

function normStatus(s) {
  const v = (s || '').toLowerCase().replace(/[`*]/g, '')
  if (/done|selesai|approved/.test(v)) return 'done'
  if (/running|progress|jalan/.test(v)) return 'running'
  if (/gate|waiting|menunggu/.test(v)) return 'gate'
  if (/fix|iterasi/.test(v)) return 'fix'
  if (/block|stuck|eskalasi/.test(v)) return 'blocked'
  return 'pending'
}

function findings(slugDir) {
  const out = { open: 0, high: 0, critical: 0, items: [] }
  for (const f of ['06-qa.md', '07-review.md', '08-security.md']) {
    const rows = tableRows(read(join(slugDir, f)))
    for (const r of rows) {
      if (r.length < 4 || !/^[A-Z]{2,4}-\d+$/.test(r[0])) continue
      const sev = r[1].toLowerCase()
      const status = (r[r.length - 1] || '').toLowerCase()
      if (status !== 'open') continue
      out.open++
      if (sev === 'high' || sev === 'critical') {
        out[sev]++
        out.items.push({ id: r[0], severity: sev, where: r[2], text: r[4] || '' })
      }
    }
  }
  return out
}

export function collect() {
  const runs = []
  if (!existsSync(factoryDir)) return { generatedAt: new Date().toISOString(), runs }
  for (const slug of readdirSync(factoryDir).sort()) {
    const dir = join(factoryDir, slug)
    if (slug.startsWith('_') || !statSync(dir).isDirectory()) continue
    const stateText = read(join(dir, 'STATE.md'))
    const meta = frontMatter(stateText)
    const rows = tableRows(stateText).filter((r) => /^\d{2}/.test(r[0]))
    const stages = STAGES.map(([no, name, agent]) => {
      const row = rows.find((r) => r[0].startsWith(no))
      const hasFile = readdirSync(dir).some((f) => f.startsWith(`${no}-`))
      let status = row ? normStatus(row[2]) : hasFile ? 'done' : 'pending'
      return { no, name, agent: row?.[1] || agent, status, commit: row?.[3] || '', note: row?.[4] || '' }
    })
    runs.push({
      slug,
      branch: meta.branch || `feature/${slug}`,
      gateA: meta.gate_a || 'pending',
      gateB: meta.gate_b || 'pending',
      contract: meta.contract || 'open',
      fixIteration: Number(meta.fix_iteration || 0),
      stages,
      findings: findings(dir),
      updatedAt: stateText ? statSync(join(dir, 'STATE.md')).mtime.toISOString() : null,
    })
  }
  return { generatedAt: new Date().toISOString(), runs }
}

const COLUMNS = [
  ['pending', 'Pending'],
  ['running', 'Running'],
  ['gate', 'Menunggu Gate'],
  ['fix', 'Review / Fix'],
  ['blocked', 'Blocked'],
  ['done', 'Done'],
]

function page(data, live) {
  const json = JSON.stringify(data).replace(/</g, '\\u003c')
  return `<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Factory Board</title>
<style>
:root{--bg:#f6f7f9;--card:#fff;--ink:#16181d;--mute:#667085;--line:#e3e6eb;--pending:#98a2b3;--running:#2563eb;--gate:#d97706;--fix:#7c3aed;--blocked:#dc2626;--done:#16a34a}
@media (prefers-color-scheme:dark){:root{--bg:#0f1115;--card:#181b22;--ink:#e8eaee;--mute:#98a2b3;--line:#2a2f3a}}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--ink);font:14px/1.45 system-ui,sans-serif;padding:16px}
header{display:flex;flex-wrap:wrap;gap:8px 16px;align-items:baseline;margin-bottom:16px}
h1{font-size:18px;margin:0}.mute{color:var(--mute);font-size:12px}
.run{margin-bottom:28px}.run h2{font-size:15px;margin:0 0 4px}
.chips{display:flex;flex-wrap:wrap;gap:6px;margin:6px 0 10px}
.chip{border:1px solid var(--line);border-radius:999px;padding:2px 10px;font-size:12px;background:var(--card)}
.chip.bad{border-color:var(--blocked);color:var(--blocked)}
.board{display:grid;grid-template-columns:repeat(6,minmax(150px,1fr));gap:10px;overflow-x:auto}
.col{background:color-mix(in srgb,var(--card) 60%,var(--bg));border:1px solid var(--line);border-radius:10px;padding:8px;min-height:90px}
.col h3{font-size:12px;text-transform:uppercase;letter-spacing:.04em;margin:0 0 8px;display:flex;justify-content:space-between;color:var(--mute)}
.card{background:var(--card);border:1px solid var(--line);border-left:4px solid var(--c);border-radius:8px;padding:8px;margin-bottom:8px}
.card b{display:block}.card small{color:var(--mute);display:block;word-break:break-word}
.card.running{animation:pulse 1.6s ease-in-out infinite}
@keyframes pulse{50%{box-shadow:0 0 0 3px color-mix(in srgb,var(--running) 30%,transparent)}}
@media (prefers-reduced-motion:reduce){.card.running{animation:none}}
details{margin-top:8px}summary{cursor:pointer}
table{border-collapse:collapse;width:100%;font-size:12px}td,th{border-bottom:1px solid var(--line);padding:4px 6px;text-align:left}
.empty{padding:40px;text-align:center;color:var(--mute)}
@media (max-width:720px){.board{grid-template-columns:1fr}}
</style>
</head>
<body>
<header><h1>Software Factory Board</h1><span class="mute" id="stamp"></span><span class="mute">${live ? 'live: refresh tiap 3 detik' : 'snapshot: jalankan ulang skrip atau pakai --serve'}</span></header>
<main id="root"></main>
<script>
const COLUMNS=${JSON.stringify(COLUMNS)};
let data=${json};
function el(tag,cls,text){const e=document.createElement(tag);if(cls)e.className=cls;if(text!=null)e.textContent=text;return e}
function render(){
  document.getElementById('stamp').textContent='diperbarui '+new Date(data.generatedAt).toLocaleTimeString('id-ID');
  const root=document.getElementById('root');root.replaceChildren();
  if(!data.runs.length){root.append(el('div','empty','Belum ada run. Mulai dengan /factory-run <brief>.'));return}
  for(const run of data.runs){
    const sec=el('section','run');
    sec.append(el('h2',null,run.slug),el('div','mute',run.branch));
    const chips=el('div','chips');
    const f=run.findings;
    for(const [t,bad] of [['Gate A: '+run.gateA,0],['Gate B: '+run.gateB,0],['Kontrak: '+run.contract,0],['Fix: '+run.fixIteration+'/3',run.fixIteration>=3],['Temuan high/critical open: '+(f.high+f.critical),f.high+f.critical>0]])
      chips.append(el('span','chip'+(bad?' bad':''),t));
    sec.append(chips);
    const board=el('div','board');
    for(const [key,label] of COLUMNS){
      const items=run.stages.filter(s=>s.status===key);
      const col=el('div','col');const h=el('h3');h.append(el('span',null,label),el('span',null,String(items.length)));col.append(h);
      for(const s of items){
        const c=el('div','card '+key);c.style.setProperty('--c','var(--'+key+')');
        c.append(el('b',null,s.no+' '+s.name),el('small',null,s.agent));
        if(s.commit)c.append(el('small',null,'commit '+s.commit));
        if(s.note)c.append(el('small',null,s.note));
        col.append(c);
      }
      board.append(col);
    }
    sec.append(board);
    if(f.items.length){
      const d=el('details');d.open=true;d.append(el('summary',null,'Temuan high/critical yang masih open'));
      const t=el('table');const hr=el('tr');for(const x of ['ID','Severity','Lokasi','Deskripsi'])hr.append(el('th',null,x));t.append(hr);
      for(const i of f.items){const r=el('tr');for(const x of [i.id,i.severity,i.where,i.text])r.append(el('td',null,x));t.append(r)}
      d.append(t);sec.append(d);
    }
    root.append(sec);
  }
}
render();
${live ? "setInterval(async()=>{try{const r=await fetch('/state.json',{cache:'no-store'});data=await r.json();render()}catch{}},3000);" : ''}
</script>
</body>
</html>
`
}

const args = process.argv.slice(2)
if (import.meta.url === `file://${process.argv[1]}`) {
  const si = args.indexOf('--serve')
  if (si >= 0) {
    const port = Number(args[si + 1]) || 4747
    createServer((req, res) => {
      if (req.url?.startsWith('/state.json')) {
        res.writeHead(200, { 'content-type': 'application/json', 'cache-control': 'no-store' })
        res.end(JSON.stringify(collect()))
      } else {
        res.writeHead(200, { 'content-type': 'text/html; charset=utf-8' })
        res.end(page(collect(), true))
      }
    }).listen(port, '127.0.0.1', () => console.log(`Factory board: http://localhost:${port}`))
  } else {
    mkdirSync(factoryDir, { recursive: true })
    const out = join(factoryDir, 'board.html')
    writeFileSync(out, page(collect(), false))
    console.log(`Ditulis: ${out}`)
  }
}
