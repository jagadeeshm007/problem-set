---
title: "Delivery semantics, idempotency and exactly-once effects"
description: "At-most-once, at-least-once and exactly-once delivery, why exactly-once delivery is a myth but exactly-once effects are achievable, idempotency keys, deduplication, the outbox pattern and sagas."
lastReviewed: "2026-12-02"
sidebar:
  order: 5
  label: "Delivery & idempotency"
---

**TL;DR** — Networks can lose and duplicate messages. You can choose **at-most-once** (may lose) or **at-least-once** (may
duplicate). "Exactly once" in practice means **at-least-once delivery + idempotent processing**, giving exactly-once
*effects*.

## The three semantics
| Semantics | How | Risk | Use when |
|---|---|---|---|
| **At-most-once** | Send once, never retry; or commit before processing | Lost messages | Metrics samples, logs where loss is OK |
| **At-least-once** | Retry until acknowledged; commit after processing | Duplicates | Almost everything important |
| **Exactly-once effects** | At-least-once + idempotent handling / transactional dedupe | Complexity | Payments, orders, inventory, billing |

Systems advertising "exactly-once" (for example Kafka transactions) provide it **within their own boundary**; once an effect
leaves that boundary (an email, a card charge, a call to another API), you need idempotency again.

## Making operations idempotent
1. **Natural idempotency:** "set status = PAID" is safe to repeat; "add ₹100" isn't. Prefer absolute state over deltas when you can.
2. **Idempotency keys:** the caller supplies a unique key; the server stores key → result and returns the stored result on
   repeats ([Stripe's design](/problem-set/stories/infra/stripe-idempotency/)).
3. **Deduplication tables:** consumers record processed message ids, **in the same transaction** as the effect.
4. **Conditional writes:** `UPDATE … WHERE version = 7`, `INSERT … ON CONFLICT DO NOTHING`, compare-and-set.
5. **Deterministic outputs:** writing a file named by (topic, partition, offset range) makes a retried write produce the
   same object instead of a duplicate.

## Consumer commit order
For a queue/log consumer: **process, then commit the offset** (at-least-once). Committing first gives at-most-once. Commit
after a batch is fully processed, and make processing idempotent because a crash between processing and commit will
replay the batch.

## Across services: outbox and sagas
- **Transactional outbox:** write the state change and the event to publish in one local transaction; a relay publishes
  later ([event-driven architecture](/problem-set/handbook/architecture/event-driven/)).
- **Sagas:** multi-service workflows as local transactions plus compensations, each step idempotent.
- **Durable workflow engines** (Temporal-style) record each step's result so a crashed workflow resumes without
  repeating completed steps.

## Poison messages
A message that always fails will be retried forever and block its partition. Retry a bounded number of times with backoff,
then move it to a **dead-letter queue (DLQ)** with the error, alert, and provide a way to replay after a fix.

## Interview questions
1. Your consumer charges a card, then crashes before committing the offset. What happens on restart, and how do you prevent a double charge?
2. Why is "exactly-once delivery" impossible in general but "exactly-once processing" achievable?
3. Where do you store idempotency keys and for how long?

## Practice in this repo
- At-least-once consumer with commits, retries, DLQ and idempotency: [Go 21](/problem-set/problems/go/problem-21/).
- `ON CONFLICT` idempotent creates under concurrency: [Go 24](/problem-set/problems/go/problem-24/).
- Durable replay that avoids repeating side effects: [GenAI 15](/problem-set/problems/genai/problem-15/).
- Find the broken dedupe in a webhook PR: [judgment 1](/problem-set/problems/judgment/problem-1/).

## References
- *Designing Data-Intensive Applications*, chapter "Stream Processing" (exactly-once and idempotence).
- Brandur Leach, [Implementing Stripe-like Idempotency Keys in Postgres](https://brandur.org/idempotency-keys).
