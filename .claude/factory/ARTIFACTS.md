# Format Artefak Software Factory

Setiap stage menulis artefak ke `docs/factory/<slug>/NN-<stage>.md`. Stage berikutnya membaca artefak ini, **bukan** riwayat chat.

## Header wajib (semua artefak `.md`)

```yaml
---
slug: <slug>
stage: 04-backend
agent: backend-dev
status: draft | approved | done | blocked
iteration: 0
inputs: [01-prd.md, 02-design.md, 02-contract.yaml, 03-db.md]
ac_covered: [AC-01.1, AC-01.2]
---
```

## Isi per stage

| File | Agent | Section wajib |
|---|---|---|
| `00-intake.md` | orchestrator | Brief (verbatim), Snapshot repo (fitur yang sudah ada di `apps/api/internal`), Batasan |
| `01-prd.md` | product-analyst | Problem, Persona, Goals/Non-goals, User Stories (`US-01`), Acceptance Criteria (`AC-01.1`, Given/When/Then, tag `api\|web\|admin`), NFR (termasuk budget performa), Asumsi, Open Questions |
| `02-design.md` | architect | Arsitektur (mermaid), Paket fitur & file (`internal/<feature>`), Authz matrix (publik vs grup `admin`), Cache/SSR, Index plan, Keputusan (link ADR di `docs/adr/`), Risiko |
| `02-contract.yaml` | architect | OpenAPI 3.1 target: nama schema persis seperti di huma, camelCase, error `{error,statusCode}`, list di-clamp ≤100, `x-ac: [AC-..]` per operasi. **Locked** setelah Gate B |
| `03-db.md` | db-designer | ERD (mermaid), tabel/kolom, index + query yang dilayani, migration & seed |
| `04-backend.md` | backend-dev | Implementasi (operasi → file → AC), Deviasi dari desain, Contract change requests, Out-of-scope notes, Perintah verifikasi + hasil ringkas |
| `05-frontend.md` | frontend-dev | Implementasi (route → file → AC), Deviasi, Contract change requests, Out-of-scope notes, Perintah verifikasi + hasil |
| `06-qa.md` | qa-engineer | Matriks AC → test → status, Contract check, Hasil run, Temuan |
| `07-review.md` | code-reviewer | Ringkasan, Tabel temuan |
| `08-security.md` | security-auditor | Ringkasan, Tabel temuan, Hasil audit dependency |
| `09-devops.md` | devops | Perubahan infra/CI, Env vars, Deploy checklist, Rollback checklist |
| `10-docs.md` | tech-writer | File docs yang diubah, Entri CHANGELOG |
| `STATE.md` | orchestrator | Tabel stage, gate, contract, fix_iteration |
| `diff.patch` | orchestrator | `git diff main...HEAD` untuk reviewer/security |

## Tabel temuan (06/07/08)

```
| ID | Severity | File:line | AC / OWASP | Deskripsi | Saran | Status |
```
- ID: `QA-01`, `CR-01`, `SEC-01`. Severity: `critical | high | medium | low`. Status: `open | fixed | accepted`.
- Hanya `critical`/`high` yang memicu loop perbaikan.

## STATE.md

```yaml
---
slug: <slug>
branch: feature/<slug>
gate_a: pending | approved      # PRD
gate_b: pending | approved      # desain teknis
contract: open | locked
fix_iteration: 0                # maks 3
---
```
Diikuti tabel `| Stage | Agent | Status | Commit | Catatan |` untuk stage 00–10 (baris diawali nomor stage, mis. `04 backend`).

Nilai kolom Status (dibaca papan kanban `board.mjs`): `pending | running | gate | fix | blocked | done`.
- `running`: orchestrator menulisnya SEBELUM memanggil agent.
- `gate`: menunggu persetujuan user (Gate A/B).
- `fix`: sedang di loop perbaikan.
- `blocked`: butuh eskalasi.

## Aturan umum
- Artefak berbahasa Indonesia; kode, identifier, dan nama file berbahasa Inggris.
- Rujuk AC-ID di setiap implementasi dan test. Tidak ada pekerjaan tanpa AC-ID.
- Hal di luar AC → "Out-of-scope notes", jangan dikerjakan.
- Agent tidak melakukan `git commit`; orchestrator yang commit per stage.
