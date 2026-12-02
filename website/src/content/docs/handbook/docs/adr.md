---
title: "Architecture Decision Records (ADRs): template and examples"
description: "How to write Architecture Decision Records: Michael Nygard's format, where to keep them, when to write one, and a complete worked example."
lastReviewed: "2026-12-02"
sidebar:
  order: 3
  label: "ADRs"
---

An **Architecture Decision Record** captures one significant decision, its context and its consequences, in one or two
pages, stored in the repository. The format comes from Michael Nygard's 2011 post
[Documenting Architecture Decisions](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions).

## When to write one
Write an ADR for decisions that are **hard to reverse** or that **future engineers will question**: choice of data store,
public API style, consistency model, messaging pattern, a framework, a security boundary. Don't write them for choices a
code review can settle.

## Template
````markdown
# ADR-0007: <short noun phrase>
Status: proposed | accepted | deprecated | superseded by ADR-00NN
Date: <YYYY-MM-DD>

## Context
The forces at play: requirements, constraints, what we know and don't. Neutral, factual.

## Decision
We will … (full sentences, active voice).

## Consequences
What becomes easier, what becomes harder, new risks, follow-up work. Include the negative ones.
````

Keep them in the repo (for example `docs/adr/0007-redis-for-rate-limits.md`), numbered sequentially. Never edit an
accepted ADR's decision; write a new one that supersedes it.

## Example
````markdown
# ADR-0002: Use Redis with Lua scripts for rate limits and budget reservations
Status: accepted · Date: 2026-03-14

## Context
The gateway runs 6+ replicas. Rate limits (requests/minute per API key) and token budgets (per team per month) must be
enforced across replicas with < 2 ms added latency. In-process counters would let each replica admit the full limit.
Postgres row updates would add 3–10 ms and contend on hot rows for large teams.

## Decision
We will keep counters in Redis and update them with Lua scripts, so check-and-decrement is atomic. Budgets are reserved
up front from an estimate and reconciled when the response completes. If Redis is unavailable we fail open for paid
tiers (log and alert) and fail closed for anonymous traffic.

## Consequences
+ Fast, shared, atomic enforcement; simple horizontal scaling of the gateway.
− A new critical dependency: Redis outages degrade enforcement (accepted, with alerts and a runbook).
− Fail-open means possible overspend during an outage; finance agreed to a cap of one hour of overspend.
− Monthly budgets need a durable copy: a job snapshots Redis counters into the Postgres ledger every minute.
````

## Lightweight alternatives
Some teams use the **Y-statement** form in a single sentence: *"In the context of X, facing Y, we decided for Z and
against W, to achieve Q, accepting downside D."* Useful for smaller decisions.

## See also
- [Design and decisions](/problem-set/handbook/project/design-and-decisions/) — one-way vs two-way doors.
- [adr.github.io](https://adr.github.io/) — templates and tooling collected by the community.
