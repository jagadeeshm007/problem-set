#!/usr/bin/env bash
# One row per problem: top-level tests passed / total.
set -u
cd "$(dirname "$0")/.."
printf "%-11s %-7s %s\n" PROBLEM STATUS "PASSED/TOTAL"
for d in $(ls -d problem_* | sort -V); do
  out=$(go test -count=1 -timeout 60s -v "./$d/..." 2>&1)
  pass=$(grep -c '^--- PASS' <<<"$out")
  fail=$(grep -c '^--- FAIL' <<<"$out")
  if grep -qE '^(FAIL|panic:)|build failed|\[setup failed\]' <<<"$out"; then status="❌"; else status="✅"; fi
  printf "%-11s %-7s %s/%s\n" "$d" "$status" "$pass" "$((pass + fail))"
done
