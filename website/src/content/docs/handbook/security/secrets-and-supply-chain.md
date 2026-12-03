---
title: "Secrets management and software supply chain security"
description: "Keeping secrets out of code and logs, workload identity instead of static keys, and securing the software supply chain: pinned dependencies, SBOMs, signed artifacts, SLSA provenance and hardened CI/CD."
lastReviewed: "2026-12-03"
sidebar:
  order: 4
  label: "Secrets & supply chain"
---

**TL;DR** — The best secret is one you don't have: use **short-lived, identity-based credentials** wherever possible.
For the rest, store secrets in a secrets manager, never in code or logs. And treat everything that goes into your build
(dependencies, CI actions, base images) as code you're responsible for.

## Secrets
- **Never** in source code, container images, CI logs, URLs or tickets. Scan for them in pre-commit hooks and CI.
- Store in a **secrets manager** (Vault, cloud secret managers) and inject at runtime; rotate them; audit access.
- Prefer **workload identity** over static keys: Kubernetes service accounts federated to cloud IAM, and **OIDC from CI to
  the cloud** instead of long-lived access keys in CI settings.
- If a secret leaks: **revoke first**, then investigate. Deleting the commit isn't enough; it's already copied.

## The supply chain
Attackers increasingly target what you build *from*: a compromised package, a malicious CI action, a poisoned base image.
(Supply-chain failures entered the OWASP Top 10 in 2025 as A03.)

| Risk | Control |
|---|---|
| Malicious or typo-squatted dependency | Lockfiles, pinned versions, allow-lists, review of new dependencies |
| Known-vulnerable dependency | Automated scanning and update PRs (Dependabot/Renovate), patch SLAs |
| Compromised CI action or plugin | Pin actions to a **commit SHA**, least-privilege tokens, no secrets on untrusted PRs (`pull_request_target` dangers) |
| Tampered build | Hosted, isolated builds; **signed artifacts** (e.g. Sigstore/cosign); provenance |
| Unknown contents | **SBOM** (software bill of materials) per artifact |

## SLSA
[SLSA](https://slsa.dev/) ("salsa", Supply-chain Levels for Software Artifacts) defines increasing guarantees about how an
artifact was built. In the v1.0 Build track: **L1** provenance exists showing how the package was built; **L2** signed
provenance from a hosted build platform (protects against tampering after the build); **L3** a hardened build platform
(protects against tampering during the build). Later versions extend the framework; check slsa.dev for the current spec.

## Interview questions
1. How do pods get cloud credentials without static keys?
2. Why pin GitHub Actions to a SHA instead of a tag?
3. A developer pushed an API key to a public repo 10 minutes ago. What do you do, in order?

## Practice in this repo
- Hardened CI/CD with pinned actions, OIDC and least privilege: [DevOps 10](/problem-set/problems/devops/problem-10/).
- Workload identity and IAM in Terraform: [DevOps 9](/problem-set/problems/devops/problem-9/), [DevOps 14](/problem-set/problems/devops/problem-14/).
- A hook that blocks secrets in agent edits: [AI-assisted coding lab 3](/problem-set/problems/claude/problem-3/).

## Sources
- [SLSA v1.0 levels](https://slsa.dev/spec/v1.0/levels) (the site lists the current version).
- [OWASP Top 10:2025, A03 Software Supply Chain Failures](https://top10.owasp.org/2025/).
- [Sigstore](https://www.sigstore.dev/) — signing and verifying software artifacts.
