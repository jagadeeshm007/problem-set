---
title: "Delivery models: waterfall, V-model, Scrum, Kanban, Shape Up, XP — and when each fits"
description: "A practical comparison of software delivery models — waterfall, V-model, iterative, Scrum, Kanban, Shape Up and Extreme Programming — with trade-offs and when to use each."
lastReviewed: "2026-12-02"
sidebar:
  order: 2
  label: "Delivery models"
---

**TL;DR** — There is no best process. Plan-driven models fit stable, expensive-to-change, regulated work. Iterative
models fit uncertain work where learning fast matters. Most healthy teams use a light mix: some planning cadence, a
visible flow of work, strong engineering practices, and continuous delivery underneath.

## The models

| Model | Core idea | Fits when | Costs |
|---|---|---|---|
| **Waterfall** | Sequential phases, each finished before the next | Requirements stable and well understood; change very costly | Late feedback; big-bang risk |
| **V-model** | Waterfall with a test level mapped to each design level | Safety-critical and regulated systems (automotive, medical) | Heavy documentation; slow to change |
| **Iterative / incremental** | Build in increments, revisit earlier decisions | Large systems with partly known requirements | Needs architecture that tolerates change |
| **Scrum** | Fixed-length sprints, a prioritised backlog, defined roles and ceremonies | Product teams that need a planning rhythm and stakeholder cadence | Ceremony overhead; sprints can become mini-waterfalls |
| **Kanban** | Visualise work, limit work in progress, optimise flow | Ops, platform and support work with unpredictable arrivals | Needs discipline on WIP limits; less built-in planning |
| **Shape Up** | Shape the work, bet on it for a fixed cycle, no extensions by default | Product teams that want autonomy and fewer meetings | Requires strong shaping; less suited to interrupt-driven work |
| **Extreme Programming (XP)** | Engineering practices: TDD, pairing, CI, small releases, refactoring | Any team that wants quality at speed; combines with the others | Needs buy-in to practices like TDD and pairing |

## Two that deserve a closer look

**Kanban** treats delivery as flow. The key lever is the **work-in-progress (WIP) limit**: fewer things in progress means
each finishes sooner (Little's Law: average lead time = WIP ÷ throughput). Measure cycle time and you'll usually find work
spends most of its life waiting, not being worked on.

**Shape Up** (Basecamp) works in **six-week cycles** followed by a **two-week cool-down**. Instead of estimating, the
team sets an **appetite**: how much time the problem is worth. Senior people *shape* a pitch at the right level of detail,
a **betting table** picks which pitches to commit to, and a **circuit breaker** cancels projects that don't ship in one
cycle by default instead of extending them.

## Choosing
- **How uncertain is the problem?** High → short iterations and frequent feedback.
- **How costly is a change after release?** High (firmware, regulated systems) → more up-front design and verification.
- **How interrupt-driven is the work?** High (SRE, support, platform) → Kanban-style flow.
- **How mature are the engineering practices?** Low → fix CI, tests and review first; no process compensates for them.

Process debates usually hide the real constraint. If releases are painful, the fix is
[continuous delivery](/problem-set/handbook/sdlc/continuous-delivery/), not a new ceremony.

## Common failure modes
- **Cargo-cult Scrum:** all the meetings, none of the feedback; velocity treated as a target.
- **"Agile" as no planning:** no shared goals, constant reprioritisation, burnout.
- **Process as substitute for engineering:** a perfect board with a two-week manual release.

## Interview questions
1. Your team's sprints keep spilling over. What do you investigate?
2. When would you choose Kanban over Scrum?
3. How does WIP relate to lead time?

## Practice in this repo
- Flow and planning in a real project: [planning and milestones](/problem-set/handbook/project/plan-and-build/).
- Little's Law in capacity planning: [system design 1](/problem-set/problems/system-design/problem-1/).

## References
- [Shape Up](https://basecamp.com/shapeup) by Ryan Singer (free online) — source of the terms above.
- *Kanban* by David J. Anderson (2010).
- *Extreme Programming Explained* by Kent Beck (2nd ed., 2004).
- [The Scrum Guide](https://scrumguides.org/) — the official definition.
