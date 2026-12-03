---
title: "Event-driven architecture, CQRS and event sourcing"
description: "How event-driven systems work: events vs commands, pub/sub and logs, choreography vs orchestration, sagas, the transactional outbox, CQRS and event sourcing, with trade-offs and when to use each."
lastReviewed: "2026-12-02"
sidebar:
  order: 3
  label: "Event-driven, CQRS, ES"
---

**TL;DR** — In event-driven systems, components announce **facts** ("OrderPlaced") and others react, instead of calling each
other directly. You gain decoupling, scalability and a natural audit trail; you pay with eventual consistency and harder
debugging. Use it where many consumers need the same facts or workflows span services, and keep request/response where
the caller needs an answer now.

## Vocabulary
| Term | Meaning |
|---|---|
| **Event** | A fact that happened, named in past tense (`PaymentCaptured`). Immutable. |
| **Command** | A request to do something (`CapturePayment`). Can be rejected. |
| **Pub/sub** | Publishers don't know subscribers; a broker delivers events. |
| **Log-based broker** | Events retained in an ordered, replayable log (Kafka). Consumers track offsets. |
| **Queue** | Each message processed by one consumer, then removed (SQS, RabbitMQ work queues). |

## Choreography vs orchestration
- **Choreography:** each service reacts to events and emits its own. Loose coupling, no central brain, but the end-to-end
  flow is invisible and hard to change.
- **Orchestration:** a coordinator (a workflow engine like Temporal, or a saga orchestrator) tells services what to do
  next. The flow is explicit and observable; the orchestrator is another component to run.
Rule of thumb: choreography for simple fan-out ("notify everyone who cares"), orchestration for multi-step business
processes with compensation.

## Sagas: transactions across services
A **saga** is a sequence of local transactions, each with a **compensating action** that undoes it if a later step fails
(reserve stock → charge card → create shipment; if shipping fails, refund and release stock). There's no global rollback;
you design the undo path explicitly, and steps must be **idempotent** because messages can be delivered more than once.

### A checkout saga with compensation
```mermaid
sequenceDiagram
  participant O as Order service
  participant I as Inventory
  participant P as Payments
  participant S as Shipping
  O->>I: reserve stock
  I-->>O: reserved
  O->>P: charge card
  P-->>O: charged
  O->>S: create shipment
  S-->>O: failed
  O->>P: refund (compensate)
  O->>I: release stock (compensate)
```

## The transactional outbox
Problem: you need to update your database **and** publish an event; doing both separately can lose one. Solution: in the
**same database transaction**, write the change and a row in an `outbox` table; a separate relay publishes outbox rows to the
broker (or change data capture reads the database log). At-least-once publishing plus idempotent consumers gives reliable
effects.

```mermaid
sequenceDiagram
  participant S as Order service
  participant DB as Database
  participant RL as Outbox relay
  participant B as Broker
  participant C as Consumers
  S->>DB: one transaction: UPDATE orders + INSERT outbox row
  RL->>DB: poll new outbox rows
  RL->>B: publish OrderPlaced (at least once)
  B->>C: deliver
  C->>C: dedupe by event id, then apply
```

## CQRS
**Command Query Responsibility Segregation** uses different models for writes (validating business rules) and reads
(shaped for each screen or query), often with separate stores kept in sync by events. Useful when read and write
patterns differ a lot (complex domain logic, many denormalised views, search indexes). Costs: two models, sync lag.

## Event sourcing
Store the **sequence of events** as the source of truth and derive current state by replaying them. You get a complete audit
history, the ability to rebuild new read models from history, and time travel for debugging. Costs: event schemas are
forever (versioning is hard), replay performance needs snapshots, and querying current state needs projections. Use it for
domains where history *is* the product (ledgers, workflows, compliance), not as a default.

## Trade-offs summary
| Gain | Cost |
|---|---|
| Decoupled producers and consumers | Eventual consistency; harder to reason about "current state" |
| Add consumers without changing producers | Hidden dependencies on event schemas |
| Natural audit trail, replay | Tracing a flow across services needs correlation ids and tracing |
| Absorbs load spikes (buffering) | Duplicates and out-of-order delivery must be handled |

## Interview questions
1. How do you guarantee an event is published if and only if the database write commits?
2. Choreography or orchestration for an order checkout flow? Why?
3. What breaks when you change an event's schema, and how do you evolve it safely?

## Practice in this repo
- At-least-once consumers, commits and DLQs: [Go 21](/problem-set/problems/go/problem-21/). Pub/sub: [Go 9](/problem-set/problems/go/problem-9/).
- Event-sourced replay of a workflow: [GenAI 15](/problem-set/problems/genai/problem-15/).
- Design with events: [system design 4](/problem-set/problems/system-design/problem-4/), [system design 6](/problem-set/problems/system-design/problem-6/).
- The story behind the log: [Kafka](/problem-set/stories/data/kafka/).

## References
- *Designing Data-Intensive Applications* (Kleppmann), chapters on stream processing and derived data.
- Chris Richardson, [microservices.io patterns](https://microservices.io/patterns/) — saga, transactional outbox, CQRS.
