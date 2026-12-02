---
title: "Code review that improves code and people"
description: "How to review code effectively: what to look for and in what order, giving useful comments, reviewing AI-generated code at volume, and keeping review fast."
lastReviewed: "2026-12-02"
sidebar:
  order: 4
  label: "Code review"
---

**TL;DR** — Review is for **catching what tests can't** (design, security, failure handling, readability) and for
**spreading knowledge**. Review in priority order, comment with reasons, keep turnaround fast, and leave formatting to
tools.

## What to look for, in order
1. **Does it solve the right problem?** Read the description and linked issue first.
2. **Tests:** do they test the behaviour, including edge cases and failures? Were existing tests changed, and why?
3. **Trust boundaries:** input validation, authn/authz, injection, secrets, size limits.
4. **Data integrity:** races, transactions, idempotency, money types, migrations.
5. **Failure semantics:** timeouts, retries, error handling, what the caller sees, partial failure.
6. **Operability:** logs, metrics, alerts, feature flags, rollback.
7. **Design and readability:** names, cohesion, complexity, duplication.
8. **Style:** only what linters don't catch.

## Writing good comments
- Explain **why**, not just what: "This retries non-idempotent POSTs, so a timeout could create two orders."
- Label severity: *blocking*, *should fix*, *nit*, *question*.
- Suggest, don't command; ask when unsure ("Is this called from more than one goroutine?").
- Praise specific good decisions. It teaches as much as criticism.

## Keeping review fast
- Small PRs (a few hundred lines). Large ones get rubber-stamped.
- Review within a working day; unblock first, polish later.
- Automate formatting, linting, type checks and security scans so humans don't spend time on them.

## Reviewing AI-generated code
AI makes large, plausible diffs cheap to produce, which moves the bottleneck to review. Extra checks:
- Read the **tests first**: were they weakened, mocked into meaninglessness, or edited to pass?
- Check **APIs actually exist** in the versions you use; generated code often uses outdated or invented functions.
- Look for **over-reach**: changes outside the requested scope, new dependencies, deleted error handling.
- Treat it like a capable stranger's PR: the author is accountable for every line they submit, whoever typed it.

## Interview questions
1. What do you look at first in a 600-line PR?
2. How do you give critical feedback to a senior colleague?
3. How does your team review AI-written code?

## Practice in this repo
- Timed review drills against hidden answer keys: [judgment 1–3](/problem-set/problems/judgment/).
- The review checklist the drills train: [judgment track overview](/problem-set/problems/judgment/).

## References
- Google, [Engineering Practices: Code Review](https://google.github.io/eng-practices/review/).
- Michael Lynch, [How to Do Code Reviews Like a Human](https://mtlynch.io/human-code-reviews-1/).
