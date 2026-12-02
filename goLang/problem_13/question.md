# Problem 13 — Delayed Job Scheduler (heap + timers + graceful shutdown)

**Day 7 · Hard · ~2h**

## Story
You need "send the reminder email in 24h", "retry this webhook in 30s", "expire this
reservation in 15 minutes", without a 1-second polling loop that wakes the CPU for nothing.
Build an in-process scheduler: a **min-heap** ordered by due time, **one timer** for the earliest
job, a **bounded worker pool**, cancellation, and a shutdown that doesn't kill jobs halfway through.

## What you implement — `src/scheduler.go`
Read the doc comments; they are the contract. The tests use `testing/synctest`, so time is fake and
exact: "ran at exactly 2s" is a real assertion, and any goroutine still alive at the end fails the test.

## Go concepts you'll use
`container/heap` (implement `heap.Interface`) · `time.Timer` + `Reset`/`Stop` · a dispatcher
goroutine with `select` · signalling with a buffered `chan struct{}` (a "wake-up" channel) ·
worker pool via semaphore or fixed workers · `context.WithCancel` for running jobs ·
`sync.WaitGroup` · `testing/synctest`

<details><summary>Hint 1 — architecture</summary>

```
Schedule/Cancel  --(mutex)-->  heap of *item{at, seq, id, job, index}
                 --wake <- struct{}{} (non-blocking send, buffer 1)
dispatcher loop:
    lock; peek earliest; unlock
    if none: wait on wake or quit
    else: timer for (earliest.at - now); wait on timer, wake, or quit
    when due: pop, hand to a worker (acquire semaphore), go run it
```
</details>

<details><summary>Hint 2 — Cancel in O(log n)</summary>

Keep `map[ID]*item` and store each item's heap index (updated in `Swap`). Then `heap.Remove(h, item.index)`.
</details>

<details><summary>Hint 3 — tie-breaking</summary>

`Less`: `a.at.Before(b.at) || (a.at.Equal(b.at) && a.seq < b.seq)`, where `seq` is a counter that increments on each Schedule.
</details>

## Stretch goals
- Recurring jobs: `Every(interval, job)`. What happens if a run takes longer than the interval (skip or queue)?
- Persist jobs to disk so they survive restarts (encoding/gob). What are the exactly-once vs at-least-once trade-offs?
- Compare with a **hierarchical timing wheel** (used by Kafka and Netty) for millions of timers.
