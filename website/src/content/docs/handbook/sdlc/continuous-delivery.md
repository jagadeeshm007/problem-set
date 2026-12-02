---
title: "Continuous delivery, trunk-based development and safe releases"
description: "How modern teams release many times a day safely: continuous integration and delivery, trunk-based development, feature flags, canary and blue-green deployments, and rollback."
lastReviewed: "2026-12-02"
sidebar:
  order: 3
  label: "Continuous delivery"
---

**TL;DR** — Continuous delivery means your code is **always in a deployable state**, so releasing is a routine,
low-risk decision. It rests on three habits: integrate small changes into the main branch often, test them
automatically, and release progressively with a fast way back.

## Definitions
- **Continuous integration (CI):** every change is merged into the shared main branch frequently (at least daily) and
  verified by an automated build and tests.
- **Continuous delivery (CD):** "the ability to get changes of all types … into production … safely and quickly in a
  sustainable way" ([continuousdelivery.com](https://continuousdelivery.com/)). Every change *could* go to production.
- **Continuous deployment:** every change that passes the pipeline *does* go to production automatically.
- **Trunk-based development:** developers collaborate on a single branch ("trunk", usually `main`) and avoid
  long-lived feature branches; short-lived branches for review are fine ([trunkbaseddevelopment.com](https://trunkbaseddevelopment.com/)).

## Why small and frequent is safer
A release containing one change is easy to understand, test, review and roll back. A release containing 300 changes from
six weeks is none of those. Large batches also delay feedback: you learn a design was wrong after building on it for
a month. DORA's research consistently finds that delivery **speed and stability move together** in strong teams,
not against each other.

## Decoupling deploy from release
**Deploying** puts code on servers; **releasing** exposes behaviour to users. Separating them is what makes frequent
deployment safe.

| Technique | How it works | Use it for |
|---|---|---|
| **Feature flags** | Code ships dark; a runtime switch turns it on per user/tenant/percentage | Gradual exposure, kill switches, trunk-based work on unfinished features |
| **Canary release** | Route a small slice of traffic to the new version, compare metrics, then widen | Catching problems before they hit everyone |
| **Blue-green** | Two identical environments; switch traffic at once, switch back to roll back | Fast, clean rollback; needs double capacity |
| **Rolling update** | Replace instances gradually (Kubernetes default) | Stateless services with good readiness probes |
| **Dark launch / shadow traffic** | Send a copy of real traffic to the new path without using its result | Validating performance and correctness of rewrites |

Flags have a cost: every flag is a branch in your code. Give each an owner and an expiry date, and delete it once it's
fully rolled out.

## A good pipeline, stage by stage
1. **Commit stage** (minutes): build, unit tests, lint, static analysis, dependency and secret scanning.
2. **Acceptance stage**: integration and contract tests against real dependencies (containers, test databases).
3. **Artifact**: build once, sign it, record provenance; promote the *same* artifact through environments.
4. **Deploy**: progressive rollout with automated health checks and automatic rollback on SLO regression.
5. **Verify in production**: dashboards, synthetic checks, error budgets ([reliability](/problem-set/handbook/reliability/)).

## Database changes without downtime
Use **expand → migrate → contract**: add the new column/table (backwards compatible), deploy code that writes both and
reads new, backfill, then remove the old path in a later release. Never ship a schema change and the code depending on it
as one irreversible step.

## Interview questions
1. What's the difference between continuous delivery and continuous deployment?
2. How do you ship an unfinished feature on trunk without users seeing it?
3. How would you roll out a risky change to a payments service?
4. How do you rename a database column with zero downtime?

## Practice in this repo
- Rollout mechanics: [DevOps 4 (zero-downtime deployment)](/problem-set/problems/devops/problem-4/), [DevOps 8 (GitOps)](/problem-set/problems/devops/problem-8/).
- Pipeline security: [DevOps 10 (CI/CD supply chain)](/problem-set/problems/devops/problem-10/).
- Reviewing a risky rollout: [judgment 3](/problem-set/problems/judgment/problem-3/).

## References
- [continuousdelivery.com](https://continuousdelivery.com/) (Jez Humble) and *Continuous Delivery* (Humble & Farley).
- [trunkbaseddevelopment.com](https://trunkbaseddevelopment.com/) (Paul Hammant).
- [DORA capabilities](https://dora.dev/capabilities/) — the practices behind high delivery performance.
