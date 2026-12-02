# Problem 5 — Token-Bucket Rate Limiter + HTTP Middleware

**Day 3 · Hard · ~1h30m**

## Story
Your public API is getting hammered by a few clients. Product wants each user limited to
*N requests/second with short bursts allowed*, and a proper `429` with `Retry-After` so
well-behaved clients back off. Tests must be **deterministic**: no `time.Sleep` to wait for refills.

## The algorithm (token bucket)
- A bucket holds up to `burst` tokens and starts full.
- Tokens refill continuously at `rate` per second (fractions count: 0.5/s means one token every 2s).
- Each event costs one token. No token available → deny.
- **Don't run a goroutine that adds tokens on a ticker.** Compute the refill when a request arrives:
  `tokens = min(burst, tokens + elapsed.Seconds()*rate)`.

## What you implement — `src/ratelimit.go`
1. `TokenBucket`: `Allow`, `AllowN`, `Tokens`, `RetryAfter`. Safe for concurrent use.
2. `KeyedLimiter`: one bucket per key, created on first use. `Cleanup(idle)` removes keys idle for at least `idle`.
3. `Middleware(l, keyFn) func(http.Handler) http.Handler`: the standard Go middleware shape.
   On deny: status 429, `Retry-After` header in whole seconds (rounded **up**, at least 1),
   body `rate limit exceeded\n` (hint: `http.Error`).
4. **Time is injected** through the `Clock` interface. `nil` means real time.

## Go concepts you'll use
Interfaces for dependency injection (`Clock`) · `time.Time` / `time.Duration` math · `sync.Mutex` ·
float precision · `net/http` handlers & middleware · `httptest.NewRecorder` · `sync.WaitGroup.Go` (Go 1.25) ·
`math.Ceil` · map of pointers + cleanup to bound memory

<details><summary>Hint 1 — fields</summary>

`mu sync.Mutex; rate float64; burst float64; tokens float64; last time.Time; clock Clock`
</details>

<details><summary>Hint 2 — the nil clock</summary>

Define `type realClock struct{}` with `func (realClock) Now() time.Time { return time.Now() }`
and substitute it in the constructor.
</details>

<details><summary>Hint 3 — RetryAfter</summary>

`missing := 1 - tokens`. Seconds to wait = `missing / rate`. Convert carefully:
`time.Duration(secs * float64(time.Second))`.
</details>

<details><summary>Hint 4 — Cleanup needs "last seen" per key</summary>

Store a small struct per key: the bucket plus `lastSeen time.Time`.
</details>

## Stretch goals
- `Wait(ctx) error`: block until a token is available or ctx is done. How do you test it with a fake clock?
- `BenchmarkTokenBucketParallel` shows lock contention. For KeyedLimiter, try **sharding**: 16 maps, each with its own mutex, chosen by `hash(key) % 16`.
- Run `Cleanup` from a background goroutine with a `time.Ticker`, stopped via `context`.
- Trusting `X-Forwarded-For` for the key is a security hole. Why?
