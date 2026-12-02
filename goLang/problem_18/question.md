# Problem 18 — Concurrency Interview Puzzles

**Day 9 · Medium-Hard · ~1h30m**

## Story
In Go interviews, the concurrency round is often several short puzzles in one session. Each puzzle tests
whether you reach for the **right primitive** (unbuffered channel for hand-off, buffered channel as a
semaphore, `sync.Cond` or channel recycling for a barrier, context for cancellation) and whether
you can avoid deadlocks and leaks under pressure. Time-box yourself to **15 minutes each**, like a real interview.

| Puzzle | What it really tests |
|---|---|
| `Alternate` (odd/even printer) | hand-off with unbuffered channels; who closes what; termination when n is odd/even/0 |
| `MergeSorted` | k-way merge, `container/heap`, ctx-aware sends |
| `Barrier` | reusable synchronization: the "generation" trick |
| `Semaphore` | buffered channel as a counting semaphore, ctx-aware acquire, misuse detection |
| `FirstSuccess` | hedged requests, cancellation, buffered result channel to avoid leaks, `errors.Join` |
| `ParallelSum` | chunking, edge cases (more parts than items), no shared-counter contention |

## Go concepts you'll use
Unbuffered vs buffered channels · `select` · `sync.Cond` (or channel-per-generation) ·
`context.WithCancel` · `errors.Join` · `container/heap` · goroutine leak avoidance

<details><summary>Hint — Barrier generations</summary>

Hold `count` and a `release chan struct{}` under a mutex. Each arriving goroutine grabs the *current* channel.
The last one to arrive closes it, then installs a fresh channel and resets count. Everyone else waits on the channel they grabbed.
</details>

<details><summary>Hint — FirstSuccess without leaks</summary>

Make the results channel buffered with `len(fns)` so losers can always send and exit, even after you've returned.
</details>

## Stretch goals
- Dining philosophers with 5 goroutines and no deadlock. Explain *which* Coffman condition you broke.
- Implement `Alternate` for 3 goroutines (1,2,3,1,2,3…) generically for k goroutines.
- Rewrite `Semaphore` with `sync.Cond`, and argue why the channel version is usually preferred.
