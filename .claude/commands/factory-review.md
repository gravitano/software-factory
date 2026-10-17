---
description: Jalankan hanya code-reviewer + security-auditor pada diff saat ini (read-only, tanpa perbaikan)
argument-hint: [base-branch, default main]
allowed-tools: Read, Write, Glob, Grep, Agent, Bash(git diff:*), Bash(git branch:*), Bash(git status:*), Bash(mkdir:*), Bash(date:*)
---
Kamu ORCHESTRATOR untuk review ad-hoc. Jangan memperbaiki apa pun.

Base: $ARGUMENTS (kosong = `main`).

1. Tentukan diff:
   - Di branch selain base: `git diff <base>...HEAD` ditambah perubahan uncommitted (`git diff HEAD`).
   - Di base atau diff kosong: pakai `git diff HEAD` (perubahan uncommitted). Jika masih kosong, katakan tidak ada yang direview dan berhenti.
2. Tentukan folder output: bila branch `feature/<slug>` dan `docs/factory/<slug>/` ada, pakai folder itu (`07-review.md`, `08-security.md`, `diff.patch`). Selain itu pakai `docs/factory/_adhoc/<YYYYMMDD-HHMM>/` dengan nama `review.md`, `security.md`, `diff.patch`.
3. Simpan diff ke `diff.patch` di folder tersebut.
4. Panggil **code-reviewer** dan **security-auditor** dalam SATU pesan (paralel). Berikan path diff, path output, dan (bila ada) path PRD/desain/kontrak run terkait.
5. Gabungkan hasil: tampilkan satu tabel temuan terurut severity (`critical` → `low`) dengan kolom sumber (CR/SEC), `file:line`, deskripsi, saran. Akhiri dengan hitungan per severity dan verdict.
6. Jangan commit, jangan edit kode, jangan mengubah `STATE.md`. Jika ada temuan high/critical, sarankan `/factory-run --resume <slug>` (bila ada run) atau perbaikan manual.

Jawab dalam bahasa Indonesia, ringkas.
