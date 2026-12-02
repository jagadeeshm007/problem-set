# Problem 16 — Production-Ready HTTP Service (slog, request IDs, recover, probes, embed)

**Day 8 · Medium-Hard · ~1h45m**

## Story
Most of your on-call incidents start with "find the logs for this failing request". That only works if
every log line is **structured JSON** carrying a **request ID** that also comes back to the client. Kubernetes
needs **separate liveness and readiness probes** for zero-downtime rollouts, and one nil-pointer panic should
produce a clean 500 instead of a dropped connection. This is the skeleton every Go service you write should start from.

## What you implement — `src/service.go`
`Chain`, `RequestID` + `RequestIDFrom`, `Logging`, `Recover`, `NewApp`. The doc comments define the exact behavior.
`static/index.html` is already there; serve it with **`//go:embed static`**.

## Go concepts you'll use
`log/slog` (JSON handler, attributes, levels) · context values with an **unexported key type** ·
`crypto/rand` + `encoding/hex` · `defer` + `recover()` · middleware composition · a status-recording
`ResponseWriter` (problem 15!) · `embed.FS` + `http.FileServerFS` · `http.StripPrefix` · ServeMux method routing

<details><summary>Hint 1 — context keys</summary>

`type ctxKey struct{}`, then `context.WithValue(r.Context(), ctxKey{}, id)` and `r.WithContext(ctx)`. An
unexported key type means no other package can collide with or overwrite your value.
</details>

<details><summary>Hint 2 — middleware order inside NewApp</summary>

`Chain(mux, RequestID, Logging(l), Recover(l))`: Recover sits *inside* Logging, so Logging still sees the 500.
RequestID is outermost so both can read the ID.
</details>

<details><summary>Hint 3 — embed</summary>

```go
//go:embed static
var staticFS embed.FS
mux.Handle("GET /static/", http.FileServerFS(staticFS))   // paths already start with static/
```
</details>

## Stretch goals
- Add `GET /metrics` with request counts per status using `expvar` or Prometheus text format (devops problem 13).
- Propagate the request ID to outgoing HTTP calls (a `RoundTripper` that sets the header).
- Add OpenTelemetry tracing: a span per request, with the trace ID in the logs.
- Readiness vs liveness: what goes wrong if `/healthz` checks the database? (Cascading restarts.)
