#!/usr/bin/env bash
# healthcheck.sh — wait for a service to become healthy (used in deploy pipelines).
#
# Usage: healthcheck.sh <url> [attempts=5] [delay_seconds=1]
#
# - GET <url> with curl (timeout 2s per attempt). Success = HTTP 2xx.
# - Between failed attempts, sleep delay, then double it (exponential backoff).
# - Print one line per attempt to stderr:  "attempt 1/5: status=503"
#   (connection failures print status=000)
# - On success print "healthy after N attempt(s)" to stdout and exit 0.
# - After the last failed attempt print "unhealthy after N attempts" to stderr and exit 1.
# - No URL -> usage on stderr, exit 2. attempts/delay that aren't positive integers -> exit 2.
# - Any temp file you create must be removed even on Ctrl-C (use trap).
set -euo pipefail

# TODO: implement
exit 1
