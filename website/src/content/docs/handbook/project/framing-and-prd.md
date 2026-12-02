---
title: "Step 1: frame the problem and write the PRD"
description: "How to start a project well: a crisp problem statement, users and success metrics, scope and non-goals, and a product requirements document (PRD) or PR/FAQ that people actually read."
lastReviewed: "2026-12-02"
sidebar:
  order: 1
  label: "1. Frame it & write the PRD"
---

**TL;DR** — Most failed projects fail before any code: they solve the wrong problem, or nobody agreed what success
looks like. Spend a little time making the problem, the users, the success metric and the **non-goals** explicit, and
write them down where everyone can disagree early.

## 1. The problem statement
One paragraph that answers: **who** has the problem, **what** it is, **why** it matters now, and **how we'll know** it's solved.

> *Example (the capstone):* Teams across the company call several LLM providers directly. Spend is untracked, keys leak
> into repos, one provider outage takes down three products, and nobody can enforce token budgets. We'll know it's solved
> when every LLM call goes through one gateway with per-team budgets, cost attribution, and automatic failover.

Notice what's missing: the solution. Write the problem before you fall in love with an answer.

## 2. Users and jobs to be done
List the user types and what each needs to get done. For the gateway: product engineers (call models easily),
team leads (control spend), the platform team (operate it), security (audit and keys), finance (attribution).

## 3. Success metrics
Pick 2–4 measurable outcomes, with a baseline and a target, for example: *share of LLM traffic through the gateway
0% → 90% in a quarter; added latency p95 < 20 ms; spend attributed per team 100%.* Add **guardrail metrics** that must not
get worse (error rate, cost per request).

## 4. Scope and non-goals
Non-goals are the most useful section of any PRD: they stop scope creep and settle arguments early.
*Non-goals for v1: fine-tuning, prompt management UI, multi-region active-active.*

## 5. The PRD
A **product requirements document** collects the above plus requirements and open questions. Keep it short; a good PRD
is read, a long one is skimmed. See the [PRD template](/problem-set/handbook/docs/prd/).

### Alternative: the PR/FAQ
Amazon's *working backwards* approach writes a mock **press release** and **FAQ** before building: heading, summary,
the customer problem, the solution, a quote, then external FAQs (what customers will ask) and internal FAQs (feasibility,
cost, risks). It forces you to describe the outcome from the customer's side, which exposes weak ideas quickly.

## Trade-offs
| Approach | Strength | Risk |
|---|---|---|
| Detailed PRD | Clarity, alignment across many stakeholders | Slow; false certainty about the unknown |
| Lean one-pager | Fast; easy to change | Gaps discovered late |
| PR/FAQ | Customer-centred; kills weak ideas early | Unfamiliar to most teams; needs practice |
| Prototype first | Learn from something real | Prototypes become production by accident |

Match the effort to the uncertainty and cost of being wrong.

## Common mistakes
- Writing the solution into the problem statement.
- Metrics that can't be measured, or that you'd hit without the project.
- No non-goals, so everything becomes a requirement.
- Skipping the people who'll operate or secure the system.

## Interview questions
1. How do you decide whether a feature request is worth building?
2. How do you define success for an internal platform project?
3. Tell me about a project where requirements changed midway. What would you do differently?

## Practice in this repo
- Write the PRD for the [capstone](/problem-set/problems/capstone/) before coding it.
- Requirements prompts in every [system design problem](/problem-set/problems/system-design/).

## References
- [Working Backwards PR/FAQ](https://workingbackwards.com/concepts/working-backwards-pr-faq-process/) (Working Backwards LLC, by former Amazon leaders).
- *Inspired* by Marty Cagan — product discovery for technology products.
