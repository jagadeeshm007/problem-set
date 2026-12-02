# Problem 25 — gRPC Interceptors: Trace Propagation, Retries with Jitter, Recovery, Error Mapping

**Week 8 · Medium-Hard · ~2.5h**

## Why
You put Prometheus/Grafana/Loki in front of services, but "how does a trace id get from service A to service B?"
and "why can retries take down a recovering service?" are the follow-ups seniors get. Interceptors (gRPC) and
middleware (HTTP) are where all of this lives: tracing, retries, auth, metrics and panic recovery. Here you
build that layer yourself, the way the OpenTelemetry and gRPC libraries do.

## Setup (read `src/provided.go`)
It is what `protoc-gen-go-grpc` would generate for an `orders.v1.Orders` service (with a JSON codec, so no protoc),
plus a tiny tracing model: `SpanContext`, `Span`, `Recorder`, `ContextWithSpan`. Tests run real gRPC over
`bufconn` (in-memory connections).

## What you implement — `src/interceptors.go`
1. `ParseTraceparent` / `FormatTraceparent` — the W3C Trace Context header (`00-<trace>-<span>-<flags>`)
2. `ClientTracing` / `ServerTracing` — start child spans, inject/extract `traceparent` through gRPC metadata,
   and pass the server span to the handler so a second hop continues the same trace
3. `Retry` — only for retryable codes, only for idempotent methods, exponential backoff with **full jitter**,
   never sleeping past the deadline
4. `Recovery` — a panic becomes `codes.Internal`, and the server stays up
5. `ToStatus` — domain errors → gRPC codes, without leaking internals

## Concepts
Unary client/server interceptors and chaining order · metadata (incoming vs outgoing) · W3C Trace Context ·
parent/child spans · retry storms and the thundering herd · full vs equal jitter · retry budgets · idempotency ·
deadline propagation · `status`/`codes` · fail-safe error messages

<details><summary>Hint 1 — propagation</summary>

Client: `metadata.AppendToOutgoingContext(ctx, "traceparent", …)`. Server: `metadata.FromIncomingContext(ctx)` then
`md.Get("traceparent")` (keys are lowercase). The server span must go into the ctx you pass to `handler`.
</details>

<details><summary>Hint 2 — retry loop shape</summary>

`for attempt := 0; ; attempt++ { err := invoker(…); if done(err) { return err }; d := rand in [0, cap); if deadline would pass { return err }; sleep }`.
`rand.Int64N` from `math/rand/v2`. The default sleep is a `time.NewTimer` + `select` on `ctx.Done()`.
</details>

<details><summary>Hint 3 — recovery</summary>

A named return value plus a deferred `recover()` lets you overwrite `err`. Put Recovery *inside* tracing in the
chain, so the span sees the Internal code.
</details>

## Interview drill
1. Why full jitter? Sketch what 10,000 clients with plain exponential backoff do to a recovering service.
2. A retry layer at the client, one in the service mesh and one in the SDK each retry 3 times. How many requests hit the database?
   What is a retry budget?
3. Which gRPC codes are safe to retry? Why is `DEADLINE_EXCEEDED` on a payment call dangerous?
4. How does the deadline propagate from the edge to the 4th hop? What if a service ignores ctx?
5. Head vs tail sampling. How does the `sampled` flag affect downstream services?
6. You rewrote JVM services in Go. Where did you put timeouts, retries and tracing, and what would you change now?

## Stretch
- Stream interceptors (`grpc.StreamServerInterceptor`) for a server-streaming `WatchOrders`.
- A retry budget: allow retries only while retries < 10% of requests (token bucket, shared per client).
- Swap the toy tracer for real OpenTelemetry (`otelgrpc`) and export to Jaeger with Docker.
- A metrics interceptor: a RED histogram per method (reuse your problem 13 histogram).
