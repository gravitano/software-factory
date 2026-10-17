#!/usr/bin/env bash
# PreToolUse (Bash): blokir merge, push berbahaya (ke main/master, force, --all/--mirror/--delete),
# commit di main/master, dan membaca .env. Push biasa ke branch non-main diizinkan.
set -u
input=$(cat)
cmd=$(printf '%s' "$input" | jq -r '.tool_input.command // empty')
[ -z "$cmd" ] && exit 0

block() {
  echo "BLOCKED: $1" >&2
  exit 2
}

branch=$(git -C "${CLAUDE_PROJECT_DIR:-.}" rev-parse --abbrev-ref HEAD 2>/dev/null || true)
git_re='(^|[;&|(]|&&)[[:space:]]*git[[:space:]]+(-C[[:space:]]+[^[:space:]]+[[:space:]]+)?'

# merge: selalu manual oleh user.
if printf '%s' "$cmd" | grep -Eq "${git_re}merge([[:space:]]|\$)"; then
  block "git merge dilarang. Merge dilakukan manual oleh user."
fi

# push: izinkan hanya push biasa ke branch non-main/master.
if printf '%s' "$cmd" | grep -Eq "${git_re}push([[:space:]]|\$)"; then
  # Ambil bagian argumen setelah 'push' sampai akhir segmen perintah.
  args=$(printf '%s' "$cmd" | sed -E 's/.*git[[:space:]]+(-C[[:space:]]+[^[:space:]]+[[:space:]]+)?push//' | sed -E 's/[;&|].*//')
  for tok in $args; do
    case "$tok" in
      --force | -f | --force-if-includes) block "git push --force dilarang. Pakai --force-with-lease pada branch non-main." ;;
      --all | --mirror | --tags | --prune) block "git push $tok dilarang (bisa menyentuh main). Sebutkan branch secara eksplisit." ;;
      --delete | -d) block "git push --delete dilarang. Hapus branch remote manual oleh user." ;;
      +*) block "refspec dengan '+' (force) dilarang." ;;
      -*) ;;
      *)
        # origin / remote name dan refspec: cek tujuan main/master.
        dest="${tok##*:}"
        dest="${dest#refs/heads/}"
        case "$dest" in
          main | master) block "push ke '$dest' dilarang. Buat PR atau push manual oleh user (dengan '!')." ;;
        esac
        ;;
    esac
  done
  # Tujuan implisit (tanpa ref) = branch saat ini; tolak bila main/master.
  case "$branch" in
    main | master) block "push dari '$branch' dilarang. Pindah ke branch kerja." ;;
  esac
fi

case "$branch" in
  main | master)
    if printf '%s' "$cmd" | grep -Eq '(^|[;&|(])[[:space:]]*git[[:space:]]+(commit|rebase|reset[[:space:]]+--hard|cherry-pick|revert)([[:space:]]|$)'; then
      block "git commit/rebase/reset di '$branch' dilarang. Pindah ke feature/<slug>."
    fi
    ;;
esac

if printf '%s' "$cmd" | grep -Eq '(cat|less|more|head|tail|bat|source|\.)[[:space:]]+[^|;&]*\.env([[:space:]]|$|\.(local|production|staging))'; then
  block "membaca file .env dilarang (secrets)."
fi
exit 0
