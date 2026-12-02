---
title: "Design doc and RFC template"
description: "A copyable technical design document / RFC template: context, goals and non-goals, design, alternatives, cross-cutting concerns, rollout and open questions, with tips for getting useful reviews."
lastReviewed: "2026-12-02"
sidebar:
  order: 2
  label: "Design doc / RFC template"
---

Design docs (Google's term) and RFCs ("request for comments", used by many companies for cross-team proposals) are the
same tool: a written proposal that invites criticism *before* the expensive part. Use one when the solution is
ambiguous ([when to write one](/problem-set/handbook/project/design-and-decisions/)).

````markdown
# Design: <name>
Author(s): … · Reviewers: … · Status: draft | in review | approved | implemented · Last updated: <date>

## Context and scope
What exists today, what's changing, and the boundaries of this design. Link the PRD.

## Goals and non-goals
- Goals: …
- Non-goals: …

## Design
### Overview
A system-context diagram and one paragraph a newcomer can understand.
### Components and responsibilities
### APIs and contracts
Request/response shapes, errors, idempotency, versioning.
### Data model and storage
Entities, keys, indexes, partitioning, retention, and which store and why.
### Key flows
Sequence of the main paths, including failure paths.

## Alternatives considered
| Option | Pros | Cons | Why not |
|---|---|---|---|

## Cross-cutting concerns
- Security and privacy (threat model, authz, secrets, PII)
- Reliability (failure modes, SLOs, degradation behaviour)
- Observability (metrics, logs, traces, alerts)
- Performance and capacity (estimates with numbers)
- Cost
- Migration, rollout and rollback

## Risks and open questions
````

## Getting a useful review
- Send it to the people who'll **call, operate and secure** the system, not just your team.
- Ask specific questions: "I'm least sure about the caching strategy in §3.4."
- Collect comments asynchronously; meet only to resolve disagreements.
- Record the outcome: decisions go into [ADRs](/problem-set/handbook/docs/adr/), the doc's status becomes *approved*.

## See also
- The [system design template](/problem-set/problems/system-design/template/) in this repo, used for interview-style designs.
- [C4 diagrams](/problem-set/handbook/docs/c4/) for the diagrams section.
