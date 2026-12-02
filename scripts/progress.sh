#!/usr/bin/env bash
# Run from a track directory (make progress) or the repo root (make progress / scripts/progress.sh all).
# Prints one row per problem: ✅ if `make test P=N` passes.
set -u
root="$(cd "$(dirname "$0")/.." && pwd)"

track_progress() {
  local dir="$1"
  printf "\n\033[1m%s\033[0m\n" "$(basename "$dir")"
  for d in $(cd "$dir" && ls -d problem_* 2>/dev/null | sort -V); do
    n="${d#problem_}"
    start=$(date +%s)
    if make -s -C "$dir" test P="$n" >/dev/null 2>&1; then s="✅"; else s="❌"; fi
    title=$(head -1 "$dir/$d/question.md" 2>/dev/null | sed 's/^# //')
    printf "  %-3s %s  %-60s %3ss\n" "$n" "$s" "${title:0:60}" "$(( $(date +%s) - start ))"
  done
}

if [[ "${1:-}" == "all" ]]; then
  for t in goLang devops GenAI react judgment system-design claude; do track_progress "$root/$t"; done
else
  track_progress "$PWD"
fi
