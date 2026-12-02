# Design 8 — Distributed Job Scheduler / Durable Workflow Engine

**Hard · 45 min** (then 15 min of follow-ups with Claude)

## Why it matters
Temporal-style durable execution is behind modern job platforms and agent runtimes. Explain how it works underneath:
leases, at-least-once + idempotent activities, timers at scale, history replay.

## Prompt
Design a platform where teams schedule jobs (cron + one-off + delayed) and multi-step workflows with retries, timeouts and human approvals; jobs run on workers that can crash anytime.

**Scale & constraints**: 50M scheduled timers · 10k job starts/s peak (top of the hour) · a job must not run twice concurrently · timer accuracy ±1 s · workflows can last 30 days

## Must address
- lease / lock
- heartbeat
- at-least-once / at least once
- idempot
- timer / delay
- shard / partition
- retry / backoff
- event sourc / history / replay
- thundering herd / jitter / top of the hour

## Follow-ups the interviewer will ask
1. How do workers claim jobs without double execution (leases, fencing tokens)?
2. Store and fire 50M timers efficiently (timer wheel, time-bucketed partitions).
3. A worker dies mid-step. How does the workflow resume, and what is replayed?
4. The top-of-the-hour spike: 10× load at :00. Smoothing?
5. Versioning a workflow definition while 1M instances are mid-flight.

## Hints
<details><summary>Hint 1</summary>

Fencing tokens protect against a paused worker whose lease expired.
</details>

<details><summary>Hint 2</summary>

Event-sourced history + deterministic workflow code = replay; side effects live in activities.
</details>

<details><summary>Hint 3</summary>

Shard timers by (fire time bucket, hash) and poll buckets.
</details>

## How to practise
1. Set a 45-minute timer. Write `src/DESIGN.md` (it starts as the template). Talk out loud as you write.
2. `make test P=8`: the structure lint (sections, numbers, a diagram, trade-offs, the topics above).
3. Ask Claude **"review design 8"** for the real grading, then **"mock interview design 8"** for the follow-ups.
