---
title: "Application security essentials: OWASP Top 10:2025 and API Security Top 10"
description: "The current OWASP Top 10 (2025 edition) and OWASP API Security Top 10 (2023) explained for engineers, with the coding habits and controls that prevent each class of vulnerability."
lastReviewed: "2026-12-03"
sidebar:
  order: 2
  label: "OWASP Top 10s"
---

**TL;DR** — Most real-world breaches come from a short list of mistakes, and **broken access control** tops both lists.
Learn the categories, then build habits that make them hard to introduce.

## OWASP Top 10:2025 (web applications)
| # | Category | Prevent it by |
|---|---|---|
| A01 | **Broken Access Control** | Deny by default; check authorisation on every request for every object |
| A02 | **Security Misconfiguration** | Hardened defaults, config as code, no debug endpoints in production |
| A03 | **Software Supply Chain Failures** | Pin and verify dependencies, SBOMs, signed builds ([supply chain](/problem-set/handbook/security/secrets-and-supply-chain/)) |
| A04 | **Cryptographic Failures** | TLS everywhere, standard libraries, no home-made crypto, proper key management |
| A05 | **Injection** | Parameterised queries, safe APIs, contextual output encoding |
| A06 | **Insecure Design** | Threat modelling, secure patterns, abuse cases in requirements |
| A07 | **Authentication Failures** | MFA, rate limiting, safe session handling, modern password rules |
| A08 | **Software or Data Integrity Failures** | Verify signatures, protect CI/CD, don't deserialise untrusted data |
| A09 | **Security Logging and Alerting Failures** | Log security events, alert on them, protect the logs |
| A10 | **Mishandling of Exceptional Conditions** | Fail safely, handle errors explicitly, don't leak internals in errors |

## OWASP API Security Top 10 (2023)
| # | Category |
|---|---|
| API1 | **Broken Object Level Authorization** (fetching `/orders/124` when you own `/orders/123`) |
| API2 | Broken Authentication |
| API3 | Broken Object Property Level Authorization (reading or setting fields you shouldn't) |
| API4 | Unrestricted Resource Consumption (no limits on size, rate, cost) |
| API5 | Broken Function Level Authorization (calling admin endpoints) |
| API6 | Unrestricted Access to Sensitive Business Flows (bots buying all the tickets) |
| API7 | Server Side Request Forgery (SSRF) |
| API8 | Security Misconfiguration |
| API9 | Improper Inventory Management (forgotten old versions and debug APIs) |
| API10 | Unsafe Consumption of APIs (trusting third-party responses) |

## Habits that prevent most of these
1. **Authorise every object access** in one place, with tests for "user A can't read user B's data".
2. **Parameterise every query**; never build SQL/shell/HTML by string concatenation.
3. **Validate input at boundaries**: types, sizes, allowed values. Limit request sizes and rates.
4. **Errors:** log details internally, return generic messages externally.
5. **Secrets** never in code, logs or URLs.
6. **Dependencies:** pinned, scanned, updated regularly.

## Interview questions
1. What's broken object-level authorisation, and how do you test for it?
2. How does SQL injection happen in code that "escapes" input?
3. What's SSRF, and why are cloud metadata endpoints a classic target?

## Practice in this repo
- Spot injection, authz and secret leaks in PRs: [judgment 1](/problem-set/problems/judgment/problem-1/), [judgment 2](/problem-set/problems/judgment/problem-2/).
- JWT verification pitfalls, PKCE and relationship-based authz: [Go 26](/problem-set/problems/go/problem-26/).

## Sources
- [OWASP Top 10:2025](https://top10.owasp.org/2025/).
- [OWASP API Security Top 10 (2023)](https://api-security.owasp.org/editions/2023/en/0x11-t10).
