---
title: "Hexagonal (ports and adapters) and clean architecture"
description: "How hexagonal and clean architecture keep business logic independent of databases, frameworks and UIs, how to apply it pragmatically in Go, and when it's overkill."
lastReviewed: "2026-12-02"
sidebar:
  order: 5
  label: "Hexagonal & clean"
---

**TL;DR** — Put the business rules in the middle and make everything else (HTTP, databases, queues, third-party APIs)
**plug in** through interfaces. Your core logic becomes easy to test and survives framework and infrastructure changes.
Apply it where the domain logic is valuable and long-lived; skip it for thin CRUD.

## The idea
Alistair Cockburn's **hexagonal architecture** (2005), also called **ports and adapters**: "create your application to work
without either a UI or a database." The application exposes **ports** (interfaces describing what it needs or offers), and
**adapters** connect them to the outside world.

- **Driving (primary) adapters** call the application: HTTP handlers, CLI, tests, message consumers.
- **Driven (secondary) adapters** are called by it: database repositories, payment gateways, email senders.

```mermaid
flowchart LR
  subgraph Driving adapters
    H[HTTP handler]
    GR[gRPC server]
    TS[Tests]
  end
  subgraph Core["Application core"]
    P1([Inbound ports]) --> D[Domain logic] --> P2([Outbound ports])
  end
  subgraph Driven adapters
    PG[(Postgres adapter)]
    K[Kafka publisher]
    FK[Fake payment gateway]
  end
  H --> P1
  GR --> P1
  TS --> P1
  P2 --> PG
  P2 --> K
  P2 --> FK
```

**Clean architecture** (Robert C. Martin) and **onion architecture** express the same rule: **dependencies point inward**.
The domain knows nothing about frameworks; outer layers depend on inner ones.

## In Go, pragmatically
- Define small interfaces **where they're used** (in the domain package), not where they're implemented:
  `type OrderStore interface { Save(ctx, Order) error }`.
- Keep handlers thin: decode the request, call the domain, map errors to status codes.
- Wire everything in `main` (or one `wire`/constructor file). No global singletons.
- Test the domain with in-memory fakes; test adapters against real dependencies (containers).

## Trade-offs
| Gain | Cost |
|---|---|
| Domain logic testable without infrastructure | More files and indirection |
| Swap databases/providers with contained changes | Premature abstraction if you'll never swap anything |
| Clear boundaries for teams and AI agents to work within | Mapping between domain and storage models |

**When it's overkill:** a service that's mostly moving data between an API and a table. A straightforward handler-to-SQL
design is easier to read. Add ports when real complexity or a second implementation appears.

## Interview questions
1. How would you test business logic that depends on a database and a payment provider?
2. Where should interfaces live in Go, and why?
3. When is a layered architecture just ceremony?

## Practice in this repo
- Dependency injection via small interfaces: [Go 5](/problem-set/problems/go/problem-5/), [Go 20](/problem-set/problems/go/problem-20/).
- Thin handlers, domain errors mapped in one place: [Go 25 (`ToStatus`)](/problem-set/problems/go/problem-25/), [Go 16](/problem-set/problems/go/problem-16/).

## Sources
- Alistair Cockburn, [Hexagonal Architecture](https://alistair.cockburn.us/hexagonal-architecture/) (2005).
- Robert C. Martin, *Clean Architecture* (2017).
