# Problem 1 — Linux & Bash for On-Call: Log Triage + Health Check

**DevOps Day 1 · Medium · ~1h30m**

## Why this one is for you
You've handled 100+ incidents. In many of them the fastest tool was `awk` on a box or inside a pod,
not a dashboard. You have RHCSA; this sharpens the scripting half: **text processing pipelines, exit
codes, strict mode, traps, retries**. These are exactly what SRE interviews and real 3am pages test.

## What you implement
- **`src/triage.sh`**: summarize an nginx log: request count, 5xx rate, top IPs, p50/p95 latency, slowest path.
  The exact output format is in the script header. Test fixture: `tests/access.log`.
- **`src/healthcheck.sh`**: poll a URL with exponential backoff (used as a post-deploy gate).

Both must start with `set -euo pipefail`. Know what each flag does and where it bites
(`grep` returning 1 on no match under `-e`; `${var:-}` under `-u`).

## Concepts
`awk` (fields, arrays, `END`, printf), `sort -k`/`-n`/`-r`, `uniq -c`, `head`, `sed` · exit codes & `$?` ·
`set -euo pipefail` · `trap '...' EXIT INT TERM` · `mktemp` · `curl -s -o /dev/null -w '%{http_code}' --max-time` ·
arithmetic `$(( ))` · argument validation with `[[ =~ ]]` · stdout vs stderr

<details><summary>Hint 1 — fields</summary>

In the combined format `$1` is the IP, `$9` is the status, `$7` is the path with the query, and `$NF` is the request time.
Strip the query with `sub(/\?.*/, "", path)`.
</details>

<details><summary>Hint 2 — percentiles in bash</summary>

Print the latencies, `sort -n`, then `awk -v p=95 '{a[NR]=$1} END {i=int((p*NR+99)/100); print a[i]}'`
(integer ceil). Watch out for NR == 0.
</details>

<details><summary>Hint 3 — curl status without failing under -e</summary>

`code=$(curl -s -o /dev/null -w '%{http_code}' --max-time 2 "$url" || true)`. curl prints `000` on connection errors.
</details>

## Interview drill (answer in your own words, 2–3 lines each)
1. A disk is 100% full but `du` shows only 40% used. Why? (`lsof +L1`: deleted files still held open.)
2. Load average is 40 on an 8-core box but CPU is 10% busy. What's happening? (D-state / IO wait: `vmstat`, `iostat`, `ps -eo state`)
3. `kill -9` vs `kill -15`: why should containers handle SIGTERM? What's PID 1's special signal behavior?
4. How do you find which process listens on port 8080? (`ss -ltnp`)
5. What are inodes, and how can you run out of them with free disk space?

## Stretch goals
- Run `shellcheck` on both scripts (`sudo apt install shellcheck`) and fix every warning.
- Make `triage.sh` also accept gzipped logs (`zcat -f`).
- Write a `systemd` unit + timer that runs the health check every minute (your RHCSA skills).
