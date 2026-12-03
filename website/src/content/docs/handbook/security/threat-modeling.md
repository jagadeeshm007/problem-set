---
title: "Threat modelling with STRIDE"
description: "A lightweight way for any engineering team to find security problems in a design before building it: data-flow diagrams, trust boundaries, the six STRIDE categories and turning threats into mitigations."
lastReviewed: "2026-12-03"
sidebar:
  order: 1
  label: "Threat modelling"
---

**TL;DR** — Threat modelling is asking four questions during design: **What are we building? What can go wrong? What
will we do about it? Did we do a good job?** An hour with a whiteboard finds problems that are expensive to fix after launch.

## Step 1: draw the system
A simple data-flow diagram: users and external systems, processes (services), data stores, and the flows between them.
Mark **trust boundaries**: where data crosses from less trusted to more trusted (internet → API, tenant → shared service,
LLM output → tool execution).

## Step 2: find threats with STRIDE
For each element and flow, especially at trust boundaries, ask about the six STRIDE categories (Microsoft):

| Threat | Meaning | Typical mitigation |
|---|---|---|
| **S**poofing | Pretending to be another user or system | Strong authentication, mTLS, signed tokens |
| **T**ampering | Modifying data or code | Integrity checks, signatures, least-privilege write access |
| **R**epudiation | Denying an action with no way to prove otherwise | Audit logs that can't be altered, signed records |
| **I**nformation disclosure | Exposing data to the wrong people | Authorisation per object, encryption, minimising data |
| **D**enial of service | Making the system unavailable to valid users | Rate limits, quotas, timeouts, resource limits |
| **E**levation of privilege | Gaining rights you shouldn't have | Least privilege, input validation, sandboxing |

## Step 3: decide and record
For each threat: mitigate, transfer, accept (with a named owner) or remove the feature. Put the results in the design doc's
security section and turn mitigations into tickets and tests.

## Worked example: an LLM gateway
- *Spoofing:* a team uses another team's API key → per-team keys, hashed at rest, rotation, scoped permissions.
- *Information disclosure:* prompts containing PII logged in plaintext → redaction before logging and egress.
- *Denial of service:* one team exhausts provider quotas → per-team rate limits and budgets.
- *Elevation of privilege:* prompt injection makes an agent call a destructive tool → tool allow-lists, human approval for side effects.

## Interview questions
1. Threat-model a file upload feature in five minutes.
2. What's a trust boundary? Name three in a typical web app.
3. How do you fit threat modelling into a fast-moving team?

## Practice in this repo
- Find the security bugs in AI-written PRs: [judgment 1–3](/problem-set/problems/judgment/).
- Authorisation from first principles: [Go 26](/problem-set/problems/go/problem-26/).

## Sources
- Microsoft, [Threat Modeling Tool threats (STRIDE)](https://learn.microsoft.com/en-us/azure/security/develop/threat-modeling-tool-threats).
- Adam Shostack, *Threat Modeling: Designing for Security* (2014) — the four-question framework.
