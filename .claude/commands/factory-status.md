---
description: Ringkas progres tiap stage Software Factory (semua run, atau satu slug)
argument-hint: [slug]
allowed-tools: Read, Glob, Grep, Bash(git log:*), Bash(git branch:*), Bash(git status:*)
---
Tampilkan status pipeline Software Factory. Hanya baca, jangan mengubah apa pun.

Slug: $ARGUMENTS (kosong = semua run di `docs/factory/*/STATE.md`, abaikan folder `_adhoc`).

Untuk tiap run:
1. Baca `STATE.md` dan header artefak `docs/factory/<slug>/*.md`.
2. Tampilkan tabel `Stage | Agent | Status | Commit | Catatan` untuk stage 00–10.
3. Tampilkan: `gate_a`, `gate_b`, `contract`, `fix_iteration` (x/3), branch (`git branch --list 'feature/<slug>'`), dan commit terakhir (`git log -1 --format=%h\ %s feature/<slug>`).
4. Hitung temuan `critical`/`high` berstatus `open` di `06-qa.md`, `07-review.md`, `08-security.md` (grep baris tabel).
5. Beri satu baris "Langkah berikutnya": gate yang menunggu persetujuan, stage berikutnya, atau eskalasi bila `fix_iteration` = 3 dan masih ada high. Perintah lanjut: `/factory-run --resume <slug>`.

Jika belum ada run, katakan itu dan arahkan ke `/factory-run <brief>`. Jawab dalam bahasa Indonesia, ringkas.
