# Debug drill — INC-2291: pricing-aggregator OOMKilled every ~6 hours

**Severity**: SEV-3 · **Service**: pricing-aggregator (Go) · **On call**: you

- Memory climbs linearly (~40 MB/h) until the 512Mi limit; the pod is OOMKilled and restarts. Latency is fine until the end.
- `go_goroutines` grows from ~50 to 1.2M between restarts, and the slope rises with upstream error rate.
- `curl :6060/debug/pprof/goroutine?debug=1` top entries:
  ```
  1183392 @ ... fanout.FetchAll.func1+0x8f   fanout.go:24   (chan send)
        1 @ ... fanout.StartRefresher.func1   fanout.go:42   (select)
  ```
- Upstream pricing API also reports 3× more requests than our traffic justifies during error spikes.
- After a config reload (which calls `StartRefresher` again with a fresh context), refreshes double.

## Your job
1. Fix `src/fanout.go` so `make test P=4` passes (the tests check leaks, cancellation and the concurrency limit).
2. Fill in `src/RCA.md` as you would for a real postmortem.
