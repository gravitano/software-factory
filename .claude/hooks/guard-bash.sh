#!/usr/bin/env bash
# PreToolUse (Bash): blokir push/merge, commit di main/master, dan membaca .env.
set -u
input=$(cat)
cmd=$(printf '%s' "$input" | jq -r '.tool_input.command // empty')
[ -z "$cmd" ] && exit 0

block() {
  echo "BLOCKED: $1" >&2
  exit 2
}

# Pisahkan per segmen agar "echo x && git push" tetap terdeteksi.
if printf '%s' "$cmd" | grep -Eq '(^|[;&|(]|&&)[[:space:]]*git[[:space:]]+(-C[[:space:]]+[^[:space:]]+[[:space:]]+)?(push|merge)([[:space:]]|$)'; then
  block "git push/merge dilarang. Push dan merge dilakukan manual oleh user."
fi

branch=$(git -C "${CLAUDE_PROJECT_DIR:-.}" rev-parse --abbrev-ref HEAD 2>/dev/null || true)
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
