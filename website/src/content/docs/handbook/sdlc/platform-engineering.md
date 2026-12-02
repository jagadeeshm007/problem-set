---
title: "Platform engineering and internal developer platforms"
description: "What platform engineering is, the attributes of a good internal developer platform (CNCF), golden paths, platform-as-a-product thinking, and when a platform team is worth it."
lastReviewed: "2026-12-02"
sidebar:
  order: 5
  label: "Platform engineering"
---

**TL;DR** — A platform team builds the paved roads other engineers use to build, ship and run software: CI/CD,
environments, observability, secrets, templates. Done well it removes repeated work and cognitive load from every product
team. Done badly it's a gatekeeping ticket queue. The difference is treating the platform as a **product** with users.

## What a platform is
The CNCF [Platforms white paper](https://tag-app-delivery.cncf.io/whitepapers/platforms/) defines a platform as an
integrated collection of capabilities, defined and presented according to the needs of the platform's users. It lists
seven attributes of a good one:

1. **Platform as a product** — it has users, a roadmap and feedback loops.
2. **User experience** — portals, APIs and CLIs designed for developers.
3. **Documentation and onboarding** — people can start without asking someone.
4. **Self-service** — no ticket needed for common tasks.
5. **Reduced cognitive load** — teams don't need to be Kubernetes experts to deploy.
6. **Optional and composable** — teams can use parts and step off the paved road when they must.
7. **Secure by default** — the easy path is the safe path.

## Typical capabilities
CI/CD and build automation · environments and infrastructure (often via IaC and Kubernetes) · observability ·
secrets and identity · golden-path templates ("create a new service" scaffolds) · artifact storage · data and messaging
services · security scanning. Developer portals (Backstage is the best-known open-source one) tie them together.

## Golden paths
A golden path is the supported, documented, opinionated way to do a common task, such as creating a new service with CI,
dashboards, alerts and deployment already wired. It shouldn't be mandatory: if most teams leave it, it's a bad path.

## When is a platform team worth it?
- **Worth it:** many teams repeat the same infrastructure work; onboarding a new service takes days; incidents come from
  inconsistent setups; security and compliance need consistent controls.
- **Not yet:** one or two teams; the "platform" would be a wrapper nobody asked for. Shared scripts and good docs are enough.

## Measuring it
Use the same delivery metrics as everyone else ([DORA](/problem-set/handbook/sdlc/measuring/)) plus adoption and
satisfaction of platform users. DORA's 2024 report found platforms can *also* lower stability and throughput when done
poorly, so measure outcomes, not features shipped.

## Interview questions
1. How would you decide what a platform team should build first?
2. How do you stop a platform from becoming a bottleneck?
3. What belongs in a "create a new service" golden path?

## Practice in this repo
- Paved-road pieces: [DevOps 6 (Helm chart)](/problem-set/problems/devops/problem-6/), [DevOps 8 (GitOps repo)](/problem-set/problems/devops/problem-8/), [DevOps 10 (CI/CD)](/problem-set/problems/devops/problem-10/), [DevOps 11 (operators)](/problem-set/problems/devops/problem-11/).
- A platform for AI usage: [system design 5 (LLM platform)](/problem-set/problems/system-design/problem-5/).

## References
- CNCF [Platforms white paper](https://tag-app-delivery.cncf.io/whitepapers/platforms/) and its [Platform Engineering Maturity Model](https://tag-app-delivery.cncf.io/whitepapers/platform-eng-maturity-model/).
- *Team Topologies* (Skelton & Pais, 2019) — platform teams, stream-aligned teams and cognitive load.
