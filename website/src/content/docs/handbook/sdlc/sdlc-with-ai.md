---
title: "The SDLC with AI: assistants, agents, spec-driven development and what the evidence says"
description: "How AI changes each phase of software delivery, what research from DORA, METR and Stack Overflow actually shows, spec-driven development, and practices that keep quality high."
lastReviewed: "2026-12-02"
sidebar:
  order: 6
  label: "SDLC with AI"
---

**TL;DR** — AI now takes part in every phase of the SDLC. The evidence says it **amplifies** whatever a team already is:
teams with strong testing, review and delivery practices get faster; teams without them ship more instability. The
bottleneck moves from writing code to **specifying intent and verifying results**, so those skills matter more than ever.

## What the evidence says (as of late 2026)
- **Adoption is near-universal.** Stack Overflow's 2025 survey: 84% of respondents use or plan to use AI tools; 51% of
  professional developers use them daily.
- **Trust is low.** In the same survey more developers distrust AI output accuracy (46%) than trust it (33%), and
  favourable sentiment fell from over 70% (2023–2024) to 60% in 2025.
- **Delivery effects depend on the system.** DORA's 2024 report found AI adoption improved individual productivity,
  flow and satisfaction but was associated with *lower* delivery stability and throughput. The 2025 report
  ("State of AI-assisted Software Development", ~5,000 respondents) found AI adoption now associated with **higher
  throughput**, still with **lower stability**, which the authors link to larger volumes of change exposing weak testing
  and feedback loops. Its headline: AI is an **amplifier** of an organisation's existing strengths and weaknesses.
- **Perceived speed ≠ measured speed.** METR's randomised study (July 2025, 16 experienced open-source developers, early-2025
  tools) found tasks took **19% longer** with AI, while developers believed they'd been sped up by about 20%. METR's
  February 2026 follow-up with newer tools estimated speedups instead, but METR itself called those numbers unreliable
  because of selection effects and changing work patterns. The honest summary: effects vary a lot by task, tool and person,
  and **you should measure your own outcomes** rather than trust impressions.

## AI in each phase

| Phase | Where AI helps | What still needs a human |
|---|---|---|
| Discover / define | Summarising research and feedback, drafting PRDs, finding edge cases | Choosing the problem, judging value, saying no |
| Design | Exploring alternatives, drafting design docs and diagrams | Trade-off decisions, accountability, cross-team alignment |
| Build | Generating code, tests, refactors, migrations; agents completing multi-step tasks | Defining "done", reviewing every line you ship |
| Test | Generating test cases, finding gaps, fuzzing ideas | Deciding what matters; spotting tests that test nothing |
| Review | First-pass review, security and style checks | Final judgment on design and risk |
| Release / operate | Summarising alerts and incidents, drafting runbooks, querying logs | Incident command, risky remediation decisions |

## Spec-driven development
A growing response to "vibe coding" is to make the **specification** the primary artifact and let agents implement it:

- **GitHub Spec Kit** describes itself as a toolkit giving AI coding agents structured processes and templates. Its core
  flow runs as agent commands: constitution → specify → plan → tasks → implement → converge.
- **Kiro** generates three files per feature, `requirements.md`, `design.md` and `tasks.md`, through Requirements,
  Design and Tasks phases.
- **AI-DLC** and similar frameworks add approval gates between stages and an audit trail of decisions.

The idea is old (good teams always wrote specs); what's new is that the spec is directly executable by an agent, so
the quality of your requirements and design shows up immediately in the code.

## Practices that keep quality high
1. **Verification first.** Give agents a way to check themselves (tests, type checks, linters) and require it before "done".
2. **Small, reviewable changes.** AI makes large diffs cheap to produce and expensive to review. Keep batches small.
3. **Review like it's a stranger's PR.** Read tests first, then trust boundaries, data integrity and failure handling.
4. **Protect invariants mechanically.** Hooks and CI rules (for example "never edit provided tests") beat prompt instructions.
5. **Least privilege for agents.** Restrict tools, credentials and network; treat tool output and web content as untrusted (prompt injection).
6. **Measure outcomes.** Track DORA metrics and defect rates before and after adoption, not lines generated.
7. **Keep humans learning.** Juniors especially need to build skills, not just accept suggestions.

## Interview questions
1. How does your team use AI in development, and how do you know it helps?
2. How do you review AI-generated code at volume without rubber-stamping it?
3. What new security risks do coding agents introduce, and how do you mitigate them?
4. When is spec-driven development worth its overhead?

## Practice in this repo
- Understand and configure agents: the [AI-assisted coding track](/problem-set/problems/claude/) (agent loop, permissions, hooks, workflows, prompting, AI-DLC field exercise).
- Review AI-written code: [judgment 1–3](/problem-set/problems/judgment/).

## Sources
- DORA [2024 report](https://dora.dev/research/2024/dora-report/), [2025 report](https://dora.dev/research/2025/) and Google Cloud's [2025 announcement](https://cloud.google.com/blog/products/ai-machine-learning/announcing-the-2025-dora-report) (Sept 2025).
- METR, [early-2025 developer study](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/) (July 2025) and [February 2026 update](https://metr.org/blog/2026-02-24-uplift-update/).
- [Stack Overflow Developer Survey 2025: AI](https://survey.stackoverflow.co/2025/ai).
- [GitHub Spec Kit](https://github.com/github/spec-kit) and [Kiro specs](https://kiro.dev/docs/specs/).
