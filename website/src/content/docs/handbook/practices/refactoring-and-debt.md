---
title: "Refactoring, technical debt and keeping a codebase healthy"
description: "What refactoring is (and isn't), how to classify and pay down technical debt, making the case to stakeholders, and habits that keep codebases changeable."
lastReviewed: "2026-12-02"
sidebar:
  order: 5
  label: "Refactoring & tech debt"
---

**TL;DR** — Refactoring is changing structure **without changing behaviour**, in small safe steps backed by tests.
Technical debt is the gap between the code you have and the code that would make today's changes easy. Pay it down where it
slows you, continuously, rather than in heroic rewrites.

## Refactoring
Martin Fowler's definition: a change to the internal structure of software to make it easier to understand and cheaper to
modify, **without changing its observable behaviour**. Small steps (rename, extract function, move, inline, introduce
parameter object), each keeping tests green, committed often.

- **When:** before adding a feature ("make the change easy, then make the easy change", Kent Beck), during review, and
  whenever you read confusing code twice.
- **Not refactoring:** rewriting a module while also adding features and changing behaviour in one big PR.

## Technical debt
Ward Cunningham's metaphor: shipping imperfect code to learn faster is like borrowing; the **interest** is the extra cost of
every future change until you pay it back. Not all debt is equal:

| Kind | Example | Response |
|---|---|---|
| Deliberate, prudent | "Ship with the simple design, revisit at 10× load" | Record it (ADR/ticket with a trigger) |
| Accidental | Design that made sense, then the domain changed | Refactor as you touch it |
| Reckless | No tests, copy-paste everywhere | Stop adding; fix the hot spots first |
| Bit rot | Outdated dependencies, deprecated APIs | Routine upgrades, automation (Renovate/Dependabot) |

## Prioritising
Pay down debt where **change frequency × pain** is highest. Version-control history shows hot spots: files that change
often and have many bugs. Debt in code nobody touches can wait.

## Making the case
Speak in outcomes: lead time, incident counts, onboarding time, delivery risk. "This module caused 4 of last quarter's 9
incidents and every change takes 3 days to test" is a budget request people can approve. Reserve a steady share of capacity
for it rather than negotiating each time.

## Interview questions
1. How do you decide which tech debt to pay down first?
2. How do you refactor code that has no tests?
3. Tell me about a time you convinced stakeholders to invest in quality.

## Practice in this repo
- Refactor a working solution after it passes, then compare in review: any problem + "review <track> problem N".
- Debug and fix production-style code: [judgment 4–6](/problem-set/problems/judgment/problem-4/).

## References
- Martin Fowler, *Refactoring* (2nd ed., 2018).
- Michael Feathers, *Working Effectively with Legacy Code* (2004) — adding tests to untested code.
- Adam Tornhill, *Your Code as a Crime Scene* (2nd ed.) — finding hot spots from version history.
