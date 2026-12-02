# Debug drill — INC-2307: log-indexer falls behind during an outage, then OOMs

**Severity**: SEV-2 (we lost error visibility exactly when we needed it) · **Service**: log-indexer (Go)

- Normal day: ~200 failed requests/min, ingest p99 = 4 ms per 1 MiB chunk, RSS 120 MB.
- During yesterday's payment outage, 5xx rose to ~40k/min. Ingest latency per chunk climbed from 4 ms to **9 s** and
  kept climbing; Kafka consumer lag reached 2 h.
- RSS grew to 3.8 GB, but `ErrorIDs` held only ~600k IDs of 13 bytes each (≈ 8 MB of real data).
- A `heap` profile (`go tool pprof -sample_index=inuse_space`) shows almost all live memory allocated in
  `strings.genSplit` / the network read path, not in `append`.
- A downstream team reported that their copy of the ID list "changed by itself" after they edited it.

## Your job
1. Fix `src/ingest.go` so `make test P=5` passes. Compare `make bench P=5` before/after (use `benchstat` if installed).
2. Fill in `src/RCA.md`. Explain why heap profiles point at the allocation site, not the retainer.
