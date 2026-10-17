#!/usr/bin/env bash
# PreToolUse (Edit|Write|MultiEdit|NotebookEdit): blokir edit ke .env* dan edit di branch main/master.
set -u
input=$(cat)
file=$(printf '%s' "$input" | jq -r '.tool_input.file_path // .tool_input.notebook_path // empty')
[ -z "$file" ] && exit 0

base=$(basename "$file")
case "$base" in
  .env.example | .env.server) ;;
  .env | .env.*)
    echo "BLOCKED: edit ke $base dilarang. Ubah .env.example/.env.server atau minta user mengubah .env sendiri." >&2
    exit 2
    ;;
esac

dir=$(dirname "$file")
[ -d "$dir" ] || dir="${CLAUDE_PROJECT_DIR:-.}"
branch=$(git -C "$dir" rev-parse --abbrev-ref HEAD 2>/dev/null || true)
case "$branch" in
  main | master)
    echo "BLOCKED: branch '$branch' tidak boleh diedit langsung. Buat branch dulu (feature/<slug>)." >&2
    exit 2
    ;;
esac
exit 0
