# Problem 21 — Kafka Consumer Semantics: At-Least-Once, Idempotency, DLQ

**Day 11 · Hard · ~2h**

## Why this one is for you
Your resume says *"idempotent Go service with safe retries… 40 consumers holding lag near zero"*. Expect
an interviewer to dig in: "What delivery guarantee do you have? When do you commit? What happens on a
rebalance mid-batch? How is it idempotent? Where do poison messages go? Why is ordering only per partition?"
This problem makes you implement exactly those semantics, against a provided in-memory broker.

## What's given — `src/broker.go` (read it, don't edit it)
Partitioned topics, key → partition hashing, `Fetch`, and per-group `Commit`/`Committed` offsets.

## What you implement — `src/consumer.go`
1. **`Consumer.Run`**: one goroutine per partition, sequential within a partition, commit **after** success.
   On cancellation, stop promptly and **don't** commit the interrupted message.
2. **Retries + DLQ**: `MaxRetries` retries with backoff (ctx-aware), then produce to the DLQ and commit past it.
3. **`Dedup`**: bounded, atomic check-and-set by event ID. It turns at-least-once *delivery* into exactly-once *effects*.

The tests simulate a crash mid-processing and then verify **no message is lost** and **no effect is applied twice**.

## Go concepts you'll use
Goroutine per partition · `sync.WaitGroup` · ctx-aware sleeps (`select` on timer + `ctx.Done()`) ·
mutex-protected map + `container/list` (or a ring buffer) for bounded memory · error classification ·
at-least-once vs at-most-once vs exactly-once

<details><summary>Hint 1 — partition loop</summary>

```
offset := broker.Committed(group, topic, p)
for ctx not done:
    msgs := Fetch(ctx, topic, p, offset, batch)
    if empty: wait PollInterval (or ctx) ; continue
    for each m: if !process(ctx, m) { return }   // interrupted -> no commit
                Commit(group, topic, p, m.Offset+1); offset = m.Offset+1
```
</details>

<details><summary>Hint 2 — Dedup</summary>

`map[string]struct{}` + a FIFO queue (slice ring or `container/list`) of ids. On insert beyond capacity,
pop the oldest id and delete it from the map. All of this happens under one mutex.
</details>

## Interview drill
1. Commit before vs after processing: which guarantee does each give?
2. Why can't Kafka give you global ordering across partitions? How do you keep per-user ordering?
3. A consumer group has 40 consumers but the topic has 32 partitions. What happens?
4. How would you make the *sink* idempotent if it's an S3/GCS Parquet file instead of a DB? (deterministic object names / manifests)
5. What causes consumer lag spikes, and which metrics and alerts would you set? (lag, processing time, rebalance count)

## Stretch goals
- Batch commits: commit every 50 messages or 1 second. What does that change for duplicates after a crash?
- Simulate a **rebalance**: two consumers in the same group split partitions dynamically.
- Exponential backoff with jitter for retries (reuse problem 11).
