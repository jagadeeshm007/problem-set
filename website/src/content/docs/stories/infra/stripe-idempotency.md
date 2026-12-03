---
title: "Idempotency keys (Stripe, 2017): retrying a payment without charging twice"
description: "How Stripe's idempotency keys let clients safely retry API requests over unreliable networks, with exponential backoff and jitter, and why the pattern is now standard for APIs that move money or state."
lastReviewed: "2026-12-02"
sidebar:
  order: 2017.5
  label: "Idempotency keys · 2017"
---

:::tip[At a glance]
**Stripe** · Brandur Leach, *Designing robust and predictable APIs with idempotency* (Stripe blog, February 22, 2017)
:::

## The problem
A client sends "charge this card ₹4,999" and the connection drops. Did the charge happen? The request might have failed
before reaching the server, failed while processing, or succeeded with the response lost on the way back. Retrying risks a
**double charge**; not retrying risks a **lost payment**. Networks fail like this all the time.

## The key idea
Let the client make the request **idempotent**: it generates a unique **Idempotency-Key** (for example a UUID) and sends it
as a header. The server records the key with the result of the first execution. If the same key arrives again, the server
returns the **stored result** instead of executing the operation again. Clients can then retry freely; Stripe pairs this with
**exponential backoff and jitter**, so retries from many clients don't hit a recovering server all at once.

```mermaid
sequenceDiagram
  participant C as Client
  participant S as API server
  participant DB as Store
  C->>S: POST /v1/charges, Idempotency-Key 8e03…
  S->>DB: key unseen → execute charge, store (key → result)
  S--xC: response lost (network)
  C->>S: retry, same Idempotency-Key 8e03…
  S->>DB: key seen → load stored result
  S-->>C: same result, charged once
```

## Doing it right
- Store the key and the operation's state **in the same transaction** as the effect, or use a state machine with recovery
  points for multi-step operations.
- Handle **concurrent duplicates** (two retries at once) with a unique constraint or lock on the key.
- Reject reuse of a key with a **different request body**.
- Expire keys after a retention window (Stripe documents 24 hours).

## Trade-offs
- **Storage and complexity** on the server for every mutating endpoint.
- **Clients must cooperate** by generating and reusing keys correctly.
- It gives exactly-once *effects*, not exactly-once *delivery*: the network still delivers at least once.

## What it changed
Idempotency keys became the expected pattern for payment and other state-changing APIs (and an IETF draft standardises the
`Idempotency-Key` header). The same thinking, at-least-once delivery plus idempotent processing, underlies reliable event
consumers and durable workflows.

## Build a toy version
- `ON CONFLICT` idempotent creates under concurrency: [Go 24](/problem-set/problems/go/problem-24/).
- Idempotent consumers: [Go 21](/problem-set/problems/go/problem-21/). Retries with jitter: [Go 25](/problem-set/problems/go/problem-25/).
- Spot a broken dedupe in a payment webhook PR: [judgment 1](/problem-set/problems/judgment/problem-1/).

## Sources
- Brandur Leach, [Designing robust and predictable APIs with idempotency](https://stripe.com/blog/idempotency) (Stripe, 2017).
- [Stripe API: idempotent requests](https://docs.stripe.com/api/idempotent_requests).
