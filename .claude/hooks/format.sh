#!/usr/bin/env bash
# PostToolUse (Edit|Write|MultiEdit): format file yang baru diedit. Lint penuh dijalankan di akhir stage, bukan di sini.
set -u
input=$(cat)
file=$(printf '%s' "$input" | jq -r '.tool_input.file_path // empty')
[ -z "$file" ] && exit 0
[ -f "$file" ] || exit 0
root="${CLAUDE_PROJECT_DIR:-$(pwd)}"

case "$file" in
  *.go)
    if command -v gofmt >/dev/null 2>&1; then
      out=$(gofmt -w "$file" 2>&1) || { echo "gofmt gagal pada $file:
$out" >&2; exit 2; }
    elif command -v docker >/dev/null 2>&1; then
      rel="${file#"$root"/apps/api/}"
      out=$(docker run --rm -v "$root/apps/api":/src -w /src golang:1 gofmt -w "$rel" 2>&1) || { echo "gofmt gagal pada $file:
$out" >&2; exit 2; }
    fi
    ;;
  *.svelte | *.ts | *.js | *.css | *.json | *.md)
    case "$file" in
      */node_modules/* | */pnpm-lock.yaml | */openapi.json | */schema.d.ts) exit 0 ;;
    esac
    if [ -d "$root/node_modules" ]; then
      out=$(cd "$root" && pnpm exec prettier --write "$file" 2>&1) || { echo "prettier gagal pada $file:
$out" >&2; exit 2; }
    fi
    ;;
esac
exit 0
