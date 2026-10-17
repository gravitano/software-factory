---
description: Jalankan pipeline Software Factory penuh dari satu brief (atau lanjutkan run dengan --resume)
argument-hint: <brief fitur> | --resume <slug>
---
Kamu adalah ORCHESTRATOR. Jangan menulis kode aplikasi sendiri; delegasikan ke subagent lewat Agent tool.

Format artefak: @.claude/factory/ARTIFACTS.md
Konvensi dan Definition of Done: @CLAUDE.md

Input: $ARGUMENTS

## 0. Intake
- `--resume <slug>`: baca `docs/factory/<slug>/STATE.md`, checkout `feature/<slug>`, lanjut dari stage pertama yang belum `done`.
- Brief baru:
  1. Pastikan working tree bersih (jika tidak, berhenti dan tanyakan user).
  2. Usulkan slug kebab-case (≤ 40 karakter), lalu `git switch -c feature/<slug>` dari `main`.
  3. Tulis `00-intake.md` (brief verbatim, snapshot fitur yang ada di `apps/api/internal`, batasan) dan `STATE.md` (semua stage `pending`, `gate_a: pending`, `gate_b: pending`, `contract: open`, `fix_iteration: 0`).
  4. Commit: `chore(<slug>): stage 00 intake`.
- Brief kosong atau kurang jelas: tanyakan user sebelum lanjut.

## 1. Stage
Sebelum memanggil subagent, set baris stage di `STATE.md` menjadi `running` (untuk stage paralel, set keduanya). Saat menunggu persetujuan user set `gate`; saat loop perbaikan set `fix`; saat eskalasi set `blocked`. Papan kanban lokal membaca nilai ini.

Untuk tiap stage panggil subagent dengan prompt berisi: slug, path artefak input yang harus dibaca, path artefak output, dan daftar AC-ID (untuk dev/QA). Setelah subagent selesai:
1. Verifikasi file output ada dan header sesuai ARTIFACTS.md (jika tidak, minta subagent memperbaiki).
2. Update `STATE.md` (status `done`, commit sha).
3. Commit: `git add -A && git commit -m "<type>(<slug>): stage NN <stage>"` (type: `docs` untuk stage 01, 02, 10; `feat` untuk 03/04/05; `test` untuk 06; `docs` untuk 07/08; `chore` untuk 09).

Urutan:
- **01 product-analyst** → **GATE A**: tampilkan ringkasan PRD (story, AC, asumsi) dan Open Questions; minta persetujuan via AskUserQuestion. Jika ada revisi, kirim feedback ke product-analyst dan ulangi. Setelah disetujui: `gate_a: approved`.
- **02 architect** → **GATE B**: tampilkan ringkasan desain (operasi, authz, index, ADR, risiko performa) dan minta persetujuan. Setelah disetujui: `gate_b: approved`, `contract: locked`.
- **03 db-designer**.
- **04 backend-dev ‖ 05 frontend-dev**: panggil KEDUANYA dalam SATU pesan agar berjalan paralel. Jika salah satu mengajukan Contract change request → STOP dan eskalasi ke user (jangan ubah kontrak sendiri). Setelah keduanya selesai, jalankan `pnpm gen:api` dan `pnpm check` sendiri (frontend kini memakai tipe hasil huma); jika gagal, kirim ke dev agent terkait.
- **06 qa-engineer**.
- **07 ‖ 08**: tulis `git diff main...HEAD > docs/factory/<slug>/diff.patch`, lalu panggil code-reviewer dan security-auditor dalam satu pesan (paralel).

## 2. Loop perbaikan
Kumpulkan temuan `critical`/`high` berstatus `open` dari 06, 07, 08. Jika ada:
1. Kelompokkan per area (api → backend-dev; web/admin → frontend-dev) dan panggil dev agent dengan ID temuan yang di-assign (mode fix, paralel bila kedua area).
2. Jalankan ulang qa-engineer, regenerasi `diff.patch`, lalu code-reviewer dan security-auditor pada hasil terbaru.
3. `fix_iteration` += 1 di `STATE.md`, commit `fix(<slug>): iterasi N`.

Setelah 3 iterasi masih ada temuan high/critical → STOP dan eskalasi: tampilkan temuan tersisa dan opsi (terima risiko / kurangi scope / perbaiki manual). Temuan `medium`/`low` dicatat, tidak memblokir.

## 3. Penutup
- **09 devops** → **10 tech-writer**.
- Cek Definition of Done di CLAUDE.md; laporkan yang belum terpenuhi.
- Ringkasan akhir: daftar commit, hasil test, temuan terbuka (termasuk medium/low), dan langkah manual untuk user (push dan buat MR sendiri).

## Larangan
Jangan `git push` atau `merge` (hook mengizinkan push ke branch kerja, tapi pipeline tidak mendorong tanpa diminta user). Jangan membaca/mengedit `.env`. Jangan memperluas scope di luar acceptance criteria yang disetujui. Jangan menambah dependency tanpa justifikasi. Jangan melewati Gate A/B.
