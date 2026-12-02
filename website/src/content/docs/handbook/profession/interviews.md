---
title: "Engineering interview loops, round by round"
description: "The rounds in a modern software engineering interview loop (coding, system design, low-level design, practical and AI-era rounds, behavioural) and how to prepare for each."
lastReviewed: "2026-12-02"
sidebar:
  order: 4
  label: "Interview loops"
---

**TL;DR** — Most loops test four things: can you code, can you design, can you reason about trade-offs, and can people
work with you. The rounds change name and format between companies, but preparing for those four covers nearly all of them.

## The rounds

| Round | What they test | How to prepare | Practice here |
|---|---|---|---|
| **Coding / DSA** | Correct, clean code under time pressure; complexity; communication | Patterns over volume: arrays, hashing, two pointers, graphs, heaps, DP; talk while you code | [Go 19](/problem-set/problems/go/problem-19/), [Go 18](/problem-set/problems/go/problem-18/) |
| **Practical / machine coding** | Building something that works: an LRU cache, a rate limiter, a small service | Write small, complete, tested programs in your main language | [Go 3](/problem-set/problems/go/problem-3/), [Go 5](/problem-set/problems/go/problem-5/), [Go 6](/problem-set/problems/go/problem-6/) |
| **Low-level design (LLD)** | Object/module design, interfaces, extensibility | Model a parking lot, a ledger, a scheduler; justify each abstraction | [Go 2](/problem-set/problems/go/problem-2/), [Go 13](/problem-set/problems/go/problem-13/) |
| **System design (HLD)** | Architecture, scale, data, failure modes, trade-offs, with numbers | Timed 45-minute designs; estimate first; deep-dive the hard part | [System design track](/problem-set/problems/system-design/) |
| **Debugging / code review** (increasingly common) | Reading unfamiliar code, finding real bugs, judging AI-generated code | Review PRs on a timer; reproduce, isolate, explain | [Judgment track](/problem-set/problems/judgment/) |
| **Domain round** | Depth in your area: Kubernetes, databases, ML, frontend | Be able to explain your tools' internals | DevOps, GenAI, React tracks |
| **Behavioural / leadership** | Ownership, conflict, failure, impact, collaboration | 6–8 STAR stories with numbers, practised aloud | [Levels](/problem-set/handbook/profession/levels/) |

## AI in interviews (2026)
Companies are split. Some forbid AI assistants in interviews; others run rounds where you're *expected* to use one and are
judged on how you direct it, review its output and catch its mistakes. Ask the recruiter which applies. Either way, the
skills being measured are the same: understanding the problem, verifying correctness, and explaining trade-offs.

## How to perform well in any round
1. **Clarify first.** Restate the problem, ask about constraints and edge cases, agree on the goal.
2. **Think aloud.** Interviewers grade your reasoning, not just the final answer.
3. **Start simple, then improve.** A working simple solution beats an unfinished clever one.
4. **Test your own work.** Walk through an example and an edge case before saying "done".
5. **Name trade-offs.** "I chose X over Y because…; the cost is…" is the senior signal.

## The STAR format for behavioural answers
**S**ituation (context, briefly) → **T**ask (what you were responsible for) → **A**ction (what *you* did, specifically)
→ **R**esult (numbers, and what you learned). Prepare stories on: an incident you resolved, a technical decision you drove,
a disagreement, a mistake, something you owned end to end, and someone you helped grow.

## References
- *Designing Data-Intensive Applications* (Kleppmann) — the best single preparation for system design.
- *System Design Interview* vol. 1–2 (Alex Xu) — practice-oriented designs.
- Each track's interview bank in this repo, for example the [Go interview bank](/problem-set/problems/go/interview/).
