---
title: "Architecture"
description: "Monolith, modular monolith, microservices, event-driven, serverless, CQRS, hexagonal and cell-based architectures: trade-offs, when to use each, and migrations."
sidebar:
  order: 0
  label: Overview
---

There is no best architecture, only trade-offs that fit a team, a domain and a stage of growth. This section compares the major styles, gives a decision guide, covers migration patterns such as the strangler fig, and examines public case studies of companies that moved in both directions.

## In this section

- **[Architecture styles compared: monolith to cell-based](/problem-set/handbook/architecture/styles/)** — A side-by-side comparison of the main software architecture styles — monolith, modular monolith, SOA, microservices, event-driven, serverless, CQRS/event sourcing, hexagonal and cell-based — with strengths, costs and when each fits.
- **[Monolith, modular monolith or microservices? Trade-offs and real case studies](/problem-set/handbook/architecture/monolith-vs-microservices/)** — When a monolith, a modular monolith or microservices fits, the real costs of each, and what Shopify, Segment and Uber learned moving between them.
- **[Event-driven architecture, CQRS and event sourcing](/problem-set/handbook/architecture/event-driven/)** — How event-driven systems work: events vs commands, pub/sub and logs, choreography vs orchestration, sagas, the transactional outbox, CQRS and event sourcing, with trade-offs and when to use each.
- **[Serverless and cell-based architectures](/problem-set/handbook/architecture/serverless-and-cells/)** — When serverless functions and managed services are the right call and when they get expensive, and how cell-based architecture limits the blast radius of failures at very large scale.
- **[Hexagonal (ports and adapters) and clean architecture](/problem-set/handbook/architecture/hexagonal/)** — How hexagonal and clean architecture keep business logic independent of databases, frameworks and UIs, how to apply it pragmatically in Go, and when it's overkill.
- **[Choosing an architecture and migrating safely: strangler fig, Conway's law, team topologies](/problem-set/handbook/architecture/choosing-and-migrating/)** — A practical decision guide for architecture choices, how team structure shapes systems (Conway's law, Team Topologies), and how to migrate incrementally with the strangler fig and branch by abstraction.
