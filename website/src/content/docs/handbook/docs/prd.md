---
title: "PRD template (product requirements document)"
description: "A short, copyable product requirements document template with guidance for each section: problem, users, success metrics, requirements, non-goals, risks and open questions."
lastReviewed: "2026-12-02"
sidebar:
  order: 1
  label: "PRD template"
---

A PRD answers **what** and **why**; the [design doc](/problem-set/handbook/docs/design-doc/) answers **how**. Aim for
two to four pages. If a section doesn't apply, delete it rather than filling it with words.

````markdown
# PRD: <feature or product name>
Owner: <name> · Status: draft | in review | approved · Last updated: <date>

## Problem
Who has the problem, what it is, why it matters now. Evidence (data, quotes, incidents). No solution yet.

## Users and jobs to be done
| User | What they need to get done | Today's workaround |
|---|---|---|

## Success metrics
| Metric | Baseline | Target | By when |
|---|---|---|---|
Guardrail metrics that must not get worse: …

## Scope
### Requirements (prioritised)
- P0 (must for launch): … — acceptance criteria: Given … When … Then …
- P1: …
### Non-goals
- …

## User experience
Key flows, sketches or screenshots, edge cases, error states.

## Non-functional requirements
Latency, availability, scale, security, privacy, compliance, cost, accessibility. Numbers where possible.

## Risks and assumptions
| Risk / assumption | Likelihood | Impact | How we'll test or mitigate |
|---|---|---|---|

## Launch plan
Rollout stages, who needs to know, support readiness, success review date.

## Open questions
- …
````

## Writing good requirements
- Make each requirement **testable**: it should be obvious whether it's met. "Fast" is not a requirement; "p95 search
  latency under 300 ms at 200 queries/second" is.
- Write acceptance criteria as **Given / When / Then**:
  *Given a team over its monthly budget, when it sends a request, then the gateway returns 429 with a Retry-After header
  and no provider is called.*
- Separate **P0** (launch blockers) from everything else. Be ruthless: most P0 lists are too long.
- Record **where each requirement came from** (a user interview, an incident, a regulation) so it can be questioned later.

## See also
- [Framing and the PRD](/problem-set/handbook/project/framing-and-prd/) — the thinking behind each section.
- [Non-functional requirements checklist](/problem-set/handbook/docs/nfrs/).
