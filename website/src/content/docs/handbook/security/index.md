---
title: "Security & data"
description: "Threat modelling, authentication and authorization, secrets, software supply chain, privacy and PII (including India's DPDP Act), and security for LLM applications."
sidebar:
  order: 0
  label: Overview
---

Security is a property of the whole life cycle, not a final review. This section covers the practices every engineer is expected to know.

## In this section

- **[Threat modelling with STRIDE](/problem-set/handbook/security/threat-modeling/)** — A lightweight way for any engineering team to find security problems in a design before building it: data-flow diagrams, trust boundaries, the six STRIDE categories and turning threats into mitigations.
- **[Application security essentials: OWASP Top 10:2025 and API Security Top 10](/problem-set/handbook/security/appsec/)** — The current OWASP Top 10 (2025 edition) and OWASP API Security Top 10 (2023) explained for engineers, with the coding habits and controls that prevent each class of vulnerability.
- **[Authentication and authorisation: passwords, OAuth 2.1, OIDC, JWTs and access models](/problem-set/handbook/security/authn-authz/)** — What every engineer should know about identity: modern password rules (NIST SP 800-63B rev. 4), MFA, sessions vs tokens, OAuth 2.1 and OpenID Connect, JWT pitfalls, and RBAC, ABAC and relationship-based authorisation.
- **[Secrets management and software supply chain security](/problem-set/handbook/security/secrets-and-supply-chain/)** — Keeping secrets out of code and logs, workload identity instead of static keys, and securing the software supply chain: pinned dependencies, SBOMs, signed artifacts, SLSA provenance and hardened CI/CD.
- **[Privacy and personal data: engineering for GDPR, India's DPDP Act and beyond](/problem-set/handbook/security/privacy/)** — Privacy engineering basics: data minimisation, purpose limitation, consent, retention and deletion, PII detection and pseudonymisation, and the main ideas of India's Digital Personal Data Protection Act 2023.
- **[Security for LLM applications and agents: OWASP Top 10 for LLMs 2025](/problem-set/handbook/security/llm-security/)** — The OWASP Top 10 for LLM Applications (2025) explained with practical defences: prompt injection, sensitive information disclosure, excessive agency, improper output handling, vector and embedding weaknesses, and unbounded consumption.
