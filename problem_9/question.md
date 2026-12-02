# Problem 9 — Generic Pub/Sub Broker

**Day 5 · Hard · ~1h30m**

## Story
Your monolith needs an in-process event bus: the `orders` module publishes `OrderPlaced`, and
`email`, `analytics` and `inventory` subscribe. A slow subscriber (say, analytics doing a big
write) must **never** stall checkout. Modules come and go at runtime, and the bus must shut down cleanly.

## What you implement — `src/broker.go`
`Broker[T]` with `Subscribe`, `Publish`, `Dropped`, `Subscribers`, `Close`. The doc comments are the contract.

The hard part is **channel lifecycle under concurrency**. In Go:
- sending on a closed channel **panics**
- closing a closed channel **panics**
- the race detector catches unsynchronized map access

…and `Publish`, `unsubscribe` and `Close` can all run at the same moment. `TestConcurrentChaos`
is built to trigger exactly these bugs. Make it pass reliably: `make test P=9` several times,
or `go test -race -count=20 -run Chaos ./problem_9/...`.

## Go concepts you'll use
Generic types · channels as subscription handles · **who owns `close`** · non-blocking send
(`select` + `default`) · `sync.Mutex` / `RWMutex` · `sync.Once` · `atomic.Uint64` · closures returned
as cancel functions (like `context.WithCancel`) · map of maps / map of sets · race detector

<details><summary>Hint 1 — the core invariant</summary>

A channel may only be closed by code holding the same lock that `Publish` holds while sending.
Then "close" and "send" can never overlap.
</details>

<details><summary>Hint 2 — data structure</summary>

`subs map[string]map[*subscriber]struct{}`, where `type subscriber struct { ch chan T }`. A pointer
key makes removal O(1) without searching a slice.
</details>

<details><summary>Hint 3 — non-blocking send</summary>

```go
select {
case s.ch <- msg:
    delivered++
default:
    b.dropped.Add(1)
}
```
Because this never blocks, it is safe to do while holding the lock.
</details>

<details><summary>Hint 4 — idempotent unsubscribe</summary>

Inside unsubscribe, under the lock: if the subscriber is still in the map, delete it and close its channel.
Otherwise do nothing. Close does the same for everyone. Whoever removes a subscriber from the map closes its channel.
</details>

## Stretch goals
- Publish holds the lock while looping over all subscribers. With 10k subscribers, how long does
  Subscribe wait? Would `RWMutex` help? (Careful: closing during `RLock`…)
- Wildcard topics: subscribing to `orders.*` receives `orders.placed` and `orders.shipped`.
- A blocking `PublishCtx(ctx, topic, msg)` variant that waits for slow subscribers until ctx is done.
