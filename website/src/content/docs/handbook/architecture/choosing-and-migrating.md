---
title: "Choosing an architecture and migrating safely: strangler fig, Conway's law, team topologies"
description: "A practical decision guide for architecture choices, how team structure shapes systems (Conway's law, Team Topologies), and how to migrate incrementally with the strangler fig and branch by abstraction."
lastReviewed: "2026-12-02"
sidebar:
  order: 6
  label: "Choosing & migrating"
---

**TL;DR** — Decide architecture from constraints (team, domain, scale, risk), write the decision down, and change it
incrementally. Big-bang rewrites fail far more often than they succeed; **strangle** the old system piece by piece instead.

## A decision guide
1. **What are the quality attributes that matter most?** Rank them ([NFRs](/problem-set/handbook/docs/nfrs/)). A ledger and
   a social feed should not have the same architecture.
2. **What does the team look like?** One team → one deployable is usually right. Many teams → boundaries that let them ship
   independently.
3. **Where is the complexity?** Rich business rules → invest in domain modelling ([DDD](/problem-set/handbook/practices/ddd/)).
   Mostly data plumbing → keep it simple.
4. **What will change?** Isolate the parts expected to change from the stable core.
5. **What can you operate?** Every new runtime component is something someone must monitor at 3am.
6. **Is it reversible?** Prefer the option that keeps future options open, and record the decision in an [ADR](/problem-set/handbook/docs/adr/).

## Conway's law and Team Topologies
Conway's law observes that system designs mirror the communication structures of the organisations that build them. Use it
deliberately (the "inverse Conway manoeuvre"): shape teams around the architecture you want.

*Team Topologies* (Skelton & Pais) describes four team types, **stream-aligned** (owns a flow of change for a business
area), **platform** (provides internal services to reduce others' cognitive load), **enabling** (helps teams adopt new
capabilities) and **complicated subsystem** (deep specialist area), and three interaction modes: **collaboration**,
**X-as-a-service** and **facilitation**. Architecture boundaries work best when they match these team boundaries.

## Migrating: the strangler fig
Named after a vine that grows around a tree until it replaces it. Martin Fowler's description: gradually build the new
system around the edges of the old one, routing more and more behaviour to the new parts, until the old system can be
switched off. It relies on finding **seams**, places where behaviour can be intercepted and redirected.

```mermaid
flowchart LR
  C[Clients] --> F{{"Facade / router"}}
  F -- "feature A, then B…" --> N[New service]
  F -- "everything else (shrinking)" --> L[Legacy system]
```

Steps: put a routing facade in front → move one capability at a time (with dual running or shadow traffic to compare
results) → migrate its data → retire the old path → repeat.

## Branch by abstraction (inside a codebase)
To replace a component without a long-lived branch: introduce an abstraction over the old implementation, move callers
to it, build the new implementation behind it, switch over (behind a flag), then delete the old one. Works with
[trunk-based development](/problem-set/handbook/sdlc/continuous-delivery/).

## Why big rewrites fail
They freeze feature work for months, underestimate the undocumented behaviour of the old system, and deliver all their
risk at once. Incremental migration delivers value early and lets you stop halfway if priorities change.

## Interview questions
1. How would you migrate a 10-year-old monolith's billing module into its own service?
2. How does team structure influence where you draw service boundaries?
3. When, if ever, is a full rewrite justified?

## Practice in this repo
- Replace a component behind an interface: the [Go 20](/problem-set/problems/go/problem-20/) storage layer.
- Zero-downtime schema changes (expand → migrate → contract): [continuous delivery](/problem-set/handbook/sdlc/continuous-delivery/).

## Sources
- Martin Fowler, [Strangler Fig Application](https://martinfowler.com/bliki/StranglerFigApplication.html).
- [Team Topologies key concepts](https://teamtopologies.com/key-concepts) (Skelton & Pais).
- Sam Newman, *Monolith to Microservices* (2019).
