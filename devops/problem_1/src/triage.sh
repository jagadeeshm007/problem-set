#!/usr/bin/env bash
# triage.sh — summarize an nginx access log during an incident.
#
# Usage: triage.sh <access.log>
#
# Log line format (nginx "combined" + $request_time in seconds as the LAST field):
#   10.0.0.5 - - [02/Dec/2026:10:00:00 +0530] "GET /api/orders?x=0 HTTP/1.1" 200 100 "-" "curl/8.5" 0.012
#
# Output (exactly this shape):
#   requests=25
#   errors_5xx=7
#   error_rate=28.00%
#   top_ips:
#     10.0.0.5 9
#     10.0.0.7 6
#     192.168.1.20 6
#   p50_ms=45
#   p95_ms=900
#   slowest=/api/reports 2345ms
#
# Rules: top 3 IPs by count (ties: IP ascending as text); latencies in ms rounded to the nearest integer;
# percentiles use nearest rank (index ceil(p/100*n)); the slowest path has its ?query removed.
# Errors: no argument -> usage on stderr, exit 2. Unreadable file -> message on stderr, exit 1.
set -euo pipefail

# TODO: implement (awk, sort, uniq, head are your friends)
exit 1
