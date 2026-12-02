# Problem 4 — Worker Pool & Channel Pipelines

**Day 2 · Hard · ~2h**

## Story
An image service must resize 10,000 images. Doing it one by one is too slow. Spawning
10,000 goroutines that all hit the storage API at once gets you rate-limited. You need
**bounded** parallelism, results in the original order, and if one image fails, everything else stops.

## Part A — `src/pool.go`: `Process`
```go
func Process[T, R any](ctx context.Context, inputs []T, workers int,
    fn func(context.Context, T) (R, error)) ([]R, error)
```
1. At most `workers` calls to `fn` at the same time (and with enough inputs, exactly `workers`).
2. `results[i]` corresponds to `inputs[i]`.
3. **First error wins**: cancel the others' context, start no new work, return *that* error.
4. Parent ctx cancelled → return `ctx.Err()`.
5. **No goroutine leaks.** Every goroutine you start has finished by the time you return.

## Part B — `src/pipeline.go`: `Generate`, `Stage`, `FanIn`
The classic Go pipeline pattern: each stage owns and **closes** its output channel, and every
send must also watch `ctx.Done()`. Otherwise a stage blocks forever when the consumer walks away.

```go
ctx, cancel := context.WithCancel(ctx)
defer cancel()
out := FanIn(ctx, Stage(ctx, Generate(ctx, urls...), 8, fetch), Generate(ctx, cached...))
for v := range out { ... }
```

## Go concepts you'll use
Goroutines · unbuffered vs buffered channels · `close` and range-over-channel · `select` ·
`sync.WaitGroup` (and Go 1.25's `wg.Go`) · `context.WithCancel` / `WithCancelCause` · `sync.Once` ·
semaphores via buffered channels · goroutine leaks · ownership rule: **only the sender closes**

<details><summary>Hint 1 — Process shape</summary>

Feed indexes `0..n-1` into a `jobs` channel from one goroutine. Start `workers` goroutines that read
jobs and write `results[i]` directly. Writing to different indexes of one slice is race-free.
Record the first error with `sync.Once`, then `cancel()`.
</details>

<details><summary>Hint 2 — the feeder must also stop</summary>

```go
select {
case jobs <- i:
case <-ctx.Done():
    return
}
```
</details>

<details><summary>Hint 3 — closing a fan-in / multi-worker output</summary>

N goroutines write to one channel, so none of them can close it. Start a separate goroutine that does
`wg.Wait(); close(out)`.
</details>

<details><summary>Hint 4 — returning the right error</summary>

After `wg.Wait()`: if you recorded a fn error, return it. Otherwise, if `ctx.Err() != nil`, return that.
</details>

## Stretch goals
- Compare your Process with `golang.org/x/sync/errgroup` + `SetLimit`. Rewrite it with errgroup in a branch (`make attempt P=4 NAME=errgroup`).
- Make `Stage` preserve order. What does that cost in memory?
- `make bench P=4` with workers = 1, NumCPU, 100. Explain the curve.
