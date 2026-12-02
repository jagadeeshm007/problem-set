---
title: "Domain-Driven Design: strategic and tactical, without the ceremony"
description: "Domain-Driven Design explained practically: ubiquitous language, bounded contexts and context maps (strategic), entities, value objects, aggregates and domain events (tactical), and when DDD is worth it."
lastReviewed: "2026-12-02"
sidebar:
  order: 1
  label: "Domain-Driven Design"
---

**TL;DR** — DDD says: the hardest part of most software is the **business domain**, so model it carefully with the people
who know it, and draw boundaries where the meaning of words changes. The strategic half (bounded contexts) helps every
team; the tactical half (aggregates, value objects) pays off only where business rules are genuinely complex.

## Strategic DDD (use almost everywhere)
- **Ubiquitous language:** developers and domain experts use the **same words** with the same meaning, in conversation,
  docs and code. If the business says "settlement", the code shouldn't say `PaymentBatchJob`.
- **Bounded context:** a boundary within which a model and its language are consistent. "Customer" in *Billing* (payment
  methods, invoices) is a different model from "Customer" in *Support* (tickets, satisfaction). Forcing one shared
  `Customer` model across both creates a tangled mess.
- **Context map:** how contexts relate: who is upstream/downstream, shared kernels, **anti-corruption layers** that translate
  another context's model so it doesn't leak into yours.
- **Subdomains:** *core* (your competitive advantage: invest most here), *supporting*, and *generic* (buy or reuse: auth,
  email, payments processing).

Bounded contexts are the best starting point for service or module boundaries
([monolith vs microservices](/problem-set/handbook/architecture/monolith-vs-microservices/)).

## Tactical DDD (use where rules are complex)
| Building block | What it is | Example (payments ledger) |
|---|---|---|
| **Entity** | Has identity that persists over time | `Account` |
| **Value object** | Defined by its values, immutable | `Money{amountPaise, currency}` |
| **Aggregate** | A cluster of objects changed together, with one root enforcing invariants | `Account` + its pending holds; "balance never negative" |
| **Domain event** | Something that happened that the domain cares about | `FundsReserved` |
| **Repository** | Loads and saves aggregates | `AccountRepository` |
| **Domain service** | Logic that doesn't belong to one entity | `TransferService` (moves money between two aggregates) |

Key rule: **one transaction modifies one aggregate**. Changes across aggregates happen through domain events and eventual
consistency, which keeps aggregates small and contention low.

## When DDD is worth it
- **Yes:** complex, changing business rules (finance, logistics, insurance, healthcare); many teams; long-lived systems.
- **No:** CRUD apps, data pipelines, thin integrations. Use the language and boundary ideas; skip the tactical patterns.

## Common mistakes
- Treating DDD as a folder structure (`entities/`, `repositories/`) without talking to domain experts.
- Huge aggregates that lock half the database.
- One "canonical" enterprise model shared by every service.

## Interview questions
1. What's a bounded context? Give an example of the same word meaning different things in two parts of a business.
2. Why should a transaction modify only one aggregate?
3. How do you keep another team's model from leaking into your service?

## Practice in this repo
- Model money and invariants: [Go 2 (ledger)](/problem-set/problems/go/problem-2/), [system design 6](/problem-set/problems/system-design/problem-6/).

## References
- Eric Evans, *Domain-Driven Design* (2003) — the original.
- Vaughn Vernon, *Implementing Domain-Driven Design* (2013) and *Domain-Driven Design Distilled* (2016).
- *Learning Domain-Driven Design* by Vlad Khononov (O'Reilly, 2021) — modern, practical introduction.
