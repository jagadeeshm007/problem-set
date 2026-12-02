---
title: "Architecture styles compared: monolith to cell-based"
description: "A side-by-side comparison of the main software architecture styles — monolith, modular monolith, SOA, microservices, event-driven, serverless, CQRS/event sourcing, hexagonal and cell-based — with strengths, costs and when each fits."
lastReviewed: "2026-12-02"
sidebar:
  order: 1
  label: "Styles compared"
---

**TL;DR** — Architecture is the set of decisions that are expensive to change. Every style trades something: simplicity
for independence, consistency for availability, speed of change for operational cost. Choose by your team size, domain,
scale and how fast things change, not by what's fashionable.

## The styles at a glance

| Style | Core idea | Shines when | Costs |
|---|---|---|---|
| **Monolith** | One deployable unit, one codebase, usually one database | Small team, early product, fast iteration | Grows tangled without discipline; scales as a whole |
| **Modular monolith** | One deployable, strong internal module boundaries | Growing teams that want independence without distributed systems | Needs enforced boundaries (tooling, reviews) |
| **Service-oriented (SOA)** | Coarse services shared across an enterprise, often via a central bus | Integrating many existing enterprise systems | Central middleware becomes a bottleneck |
| **Microservices** | Many small services, each owning its data, deployed independently | Many teams needing independent delivery; parts with very different scaling | Distributed-systems complexity, ops overhead, data consistency |
| **Event-driven** | Components communicate by publishing and reacting to events | Decoupled workflows, real-time data, many consumers of the same facts | Harder to trace and reason about; eventual consistency |
| **Serverless** | Functions and managed services; the provider runs the servers | Spiky or low traffic, glue code, small teams | Cold starts, limits, lock-in, cost at high steady load |
| **CQRS / event sourcing** | Separate write and read models; store events as the source of truth | Complex domains with audit needs, many read views | Complexity, eventual consistency, schema evolution of events |
| **Hexagonal / clean** | Business logic at the centre, I/O behind ports and adapters | Long-lived business logic; testability | More indirection; overkill for simple CRUD |
| **Cell-based** | Many independent copies ("cells") of the whole stack, each serving a slice of customers | Very large scale where blast radius must be limited | Routing layer, duplicated infrastructure, cross-cell features |

These aren't exclusive: a modular monolith can be hexagonal inside, publish events, and run in cells.

## The forces that decide
1. **Team structure.** Conway's law: systems mirror the communication structure of the organisation that builds them.
   Independent services need independent teams to own them.
2. **Rate and locality of change.** Parts that change together belong together.
3. **Scaling and reliability differences.** A part with 100× the load or a stricter SLO may deserve to be separate.
4. **Data consistency needs.** Splitting data across services trades transactions for coordination (sagas, outbox).
5. **Operational maturity.** Microservices without CI/CD, observability and on-call discipline multiply pain.
6. **Reversibility.** Prefer designs that keep options open: clear module boundaries make a later split cheap.

## Interview questions
1. When would you choose a modular monolith over microservices?
2. What problems does event-driven architecture solve, and which does it create?
3. How does Conway's law affect architecture decisions?

## Go deeper
- [Monolith, modular monolith or microservices?](/problem-set/handbook/architecture/monolith-vs-microservices/)
- [Event-driven architecture, CQRS and event sourcing](/problem-set/handbook/architecture/event-driven/)
- [Serverless and cell-based architectures](/problem-set/handbook/architecture/serverless-and-cells/)
- [Hexagonal and clean architecture](/problem-set/handbook/architecture/hexagonal/)
- [Choosing and migrating](/problem-set/handbook/architecture/choosing-and-migrating/)

## References
- *Fundamentals of Software Architecture* (Richards & Ford, 2nd ed.) — the styles and their trade-offs in depth.
- *Building Microservices* (Sam Newman, 2nd ed.) and *Monolith to Microservices* (Newman).
