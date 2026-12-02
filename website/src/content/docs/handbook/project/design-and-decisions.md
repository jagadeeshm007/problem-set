---
title: "Step 2: design it and record the decisions"
description: "Turning requirements into a design: when to write a design doc, exploring alternatives, getting review, and recording architecture decisions as ADRs so future engineers know why."
lastReviewed: "2026-12-02"
sidebar:
  order: 2
  label: "2. Design & ADRs"
---

**TL;DR** — Design is where you make the expensive-to-change decisions on purpose. Write a design doc when the solution
is ambiguous or risky, compare real alternatives, get review from the people who'll be affected, and record each
significant decision as a short **ADR** so it outlives the meeting where it was made.

## When to write a design doc
Malte Ubl's [Design Docs at Google](https://www.industrialempathy.com/posts/design-docs-at-google/) gives the best test:
write one when the solution is **ambiguous**, meaning there are real trade-offs to weigh. If the doc would just be an
implementation manual, skip it. Larger projects tend to land at 10–20 pages; smaller ones at a 1–3 page "mini design doc".

## What goes in
1. **Context and scope** — the problem, briefly, and the boundaries.
2. **Goals and non-goals** — from the PRD, refined.
3. **The design** — system context diagram, components, APIs, data model and storage, key flows.
4. **Alternatives considered** — the strongest part of a good doc: what else you could do and why you didn't.
5. **Cross-cutting concerns** — security, privacy, reliability, observability, cost, migration and rollout.
6. **Open questions and risks.**

See the [design doc template](/problem-set/handbook/docs/design-doc/).

## Exploring alternatives honestly
For each major decision, list at least two real options and compare them on the criteria that matter for *this*
project (latency, cost, operability, team skills, time to market, reversibility). Mark decisions as
**one-way doors** (hard to reverse: data model, public API, storage engine) or **two-way doors** (easy to change: a
library, an internal interface). Spend your design time on one-way doors.

> *Capstone example:* where do rate-limit and budget counters live? In-process memory is fastest but wrong with more than
> one replica; Postgres is consistent but adds latency to every request; Redis with atomic Lua scripts is fast and shared,
> at the cost of one more dependency. Decision: Redis, fail-open for paid tiers if it's down. One-way-ish: changing it
> later means migrating live counters.

## Review
Share the doc early with the people affected: the teams who'll call it, operate it, secure it. Async comments first,
then a short meeting only for the disagreements. A design review is about **finding problems**, not approving a decision.

## Architecture Decision Records (ADRs)
An ADR captures one decision in one or two pages, stored in the repo next to the code (Michael Nygard, 2011):

- **Title** — short noun phrase ("Use Redis for rate-limit counters").
- **Status** — proposed, accepted, deprecated, superseded.
- **Context** — the forces at play.
- **Decision** — in full sentences, "We will…".
- **Consequences** — all of them, good and bad.

ADRs are numbered and never edited after acceptance; a new ADR supersedes an old one. Six months later, they answer
"why on earth did we do this?" See the [ADR template](/problem-set/handbook/docs/adr/).

## Trade-offs of documentation itself
Too little: decisions get relitigated, knowledge leaves with people. Too much: docs rot and nobody reads them. Keep docs
close to the code, short, and dated; update the design doc until the system ships, then let ADRs carry the history.

## Interview questions
1. Tell me about a design decision you'd make differently now.
2. How do you decide between two architectures when the team is split?
3. What's a one-way door decision, and how do you treat it differently?

## Practice in this repo
- Every [system design problem](/problem-set/problems/system-design/) uses this structure (template + rubric).
- Write 3 ADRs for the [capstone](/problem-set/problems/capstone/) (its acceptance checklist requires them).

## References
- [Design Docs at Google](https://www.industrialempathy.com/posts/design-docs-at-google/) (Malte Ubl, 2020).
- [Documenting Architecture Decisions](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions) (Michael Nygard, 2011).
- [The C4 model](https://c4model.com/) for diagrams.
