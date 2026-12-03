---
title: "Privacy and personal data: engineering for GDPR, India's DPDP Act and beyond"
description: "Privacy engineering basics: data minimisation, purpose limitation, consent, retention and deletion, PII detection and pseudonymisation, and the main ideas of India's Digital Personal Data Protection Act 2023."
lastReviewed: "2026-12-03"
sidebar:
  order: 5
  label: "Privacy & PII"
---

**TL;DR** — Collect less, keep it for less time, know where it lives, and protect it everywhere it flows, including logs,
analytics, backups and LLM prompts. Laws differ in detail, but the engineering principles are the same.

:::caution[Not legal advice]
Privacy law is specific to each country and changes. Use this page for engineering principles; check current obligations
with official sources and your legal team.
:::

## Principles that show up in every privacy law
| Principle | Engineering meaning |
|---|---|
| **Data minimisation** | Don't collect or store fields you don't need |
| **Purpose limitation** | Use data only for the purpose it was collected for; tag data with its purpose |
| **Consent and notice** | Clear notice, recorded consent, easy withdrawal |
| **Retention limits** | Delete or anonymise when the purpose is served; automate it |
| **Individual rights** | Build export, correction and deletion into the system, including derived copies |
| **Security** | Encryption, access control, audit logs, breach detection and notification |
| **Accountability** | Know what you hold: a data inventory and data-flow map |

## India's Digital Personal Data Protection Act, 2023
India's DPDP Act sets up a consent-based framework for digital personal data. Key concepts: the **data principal** (the
person the data is about), the **data fiduciary** (who decides why and how data is processed), **data processors**, and
**significant data fiduciaries** with extra obligations. It requires notice and consent (with defined legitimate uses),
security safeguards, breach notification, rights for data principals (access, correction, erasure, grievance redressal),
special care for children's data, and it establishes a **Data Protection Board of India** to enforce it, with substantial
penalties. Implementing rules and commencement dates are set by the government; check
[MeitY's data protection page](https://www.meity.gov.in/data-protection-framework) for the current status.

## PII in practice
- **Detect** it: names, emails, phone numbers, government IDs (Aadhaar, PAN), payment data (card numbers, UPI IDs), and
  free text that contains them. Use validation (checksums like Verhoeff for Aadhaar, Luhn for cards) to cut false positives.
- **Pseudonymise** before it leaves your trust boundary: replace with tokens, keep the mapping in a secured vault, restore
  only where needed (for example in an LLM's final answer).
- **Keep it out of logs and traces** by default: redaction in the logging library, not in each call site.
- **LLM prompts and embeddings** are data stores too: redact before sending to model providers and before indexing.

## Interview questions
1. A user asks you to delete their data. Which systems do you need to touch?
2. Where in a RAG pipeline should PII masking happen, and why there?
3. How do you stop PII ending up in application logs?

## Practice in this repo
- PII detection and reversible masking for Indian formats (Aadhaar Verhoeff, PAN, UPI, cards): [GenAI 1](/problem-set/problems/genai/problem-1/).
- Spot PII logging in a PR: [judgment 2](/problem-set/problems/judgment/problem-2/).

## References
- [Digital Personal Data Protection Act, 2023](https://www.meity.gov.in/data-protection-framework) (MeitY).
- [GDPR full text](https://gdpr-info.eu/).
- *Privacy Engineering* resources from [IAPP](https://iapp.org/).
