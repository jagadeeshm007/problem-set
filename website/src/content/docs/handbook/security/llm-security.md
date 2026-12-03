---
title: "Security for LLM applications and agents: OWASP Top 10 for LLMs 2025"
description: "The OWASP Top 10 for LLM Applications (2025) explained with practical defences: prompt injection, sensitive information disclosure, excessive agency, improper output handling, vector and embedding weaknesses, and unbounded consumption."
lastReviewed: "2026-12-03"
sidebar:
  order: 6
  label: "LLM & agent security"
---

**TL;DR** — Treat the model as an **untrusted component that can be talked into anything**. Everything it reads (web pages,
documents, tool results) may contain instructions, and everything it outputs must be validated before it touches a system.
Defend in layers; no single filter is enough.

## OWASP Top 10 for LLM Applications 2025
| # | Risk | Practical defences |
|---|---|---|
| LLM01 | **Prompt Injection** (direct and indirect, via retrieved content or tool output) | Separate and label untrusted content, least-privilege tools, human approval for side effects, output checks |
| LLM02 | **Sensitive Information Disclosure** | Redact PII/secrets before prompts and logs, per-tenant data isolation, don't put secrets in prompts |
| LLM03 | **Supply Chain** | Vet models, datasets, plugins and MCP servers like dependencies; pin versions |
| LLM04 | **Data and Model Poisoning** | Control and validate training/fine-tuning and RAG sources |
| LLM05 | **Improper Output Handling** | Never `eval` model output; validate against schemas; encode before rendering HTML/SQL/shell |
| LLM06 | **Excessive Agency** | Minimal tools and permissions, scoped credentials, confirmation for destructive actions |
| LLM07 | **System Prompt Leakage** | Assume system prompts can leak; never rely on them for security or secrets |
| LLM08 | **Vector and Embedding Weaknesses** | Permission-aware retrieval (filter by tenant/ACL before ranking), isolate indexes |
| LLM09 | **Misinformation** | Grounding with citations, evaluation, human review for high-stakes output |
| LLM10 | **Unbounded Consumption** | Token and cost budgets, rate limits, timeouts, loop limits for agents |

OWASP has also published newer lists for 2026 and an agentic-applications Top 10; check genai.owasp.org for the latest.

## Agents raise the stakes
Agents can read files, browse, call APIs and run commands, so a successful injection becomes an **action**, not just a bad
answer. Practical controls:
- **Allow-lists** of tools per agent; separate read-only from write tools.
- **Sandboxes** (containers, restricted file system and network) for code execution.
- **Human-in-the-loop** for anything irreversible: payments, deletions, sending messages, merging code.
- **Deterministic guards** (hooks, policy engines) around tool calls, not just instructions in the prompt.
- **Audit logs** of every tool call with inputs and outputs.

## Interview questions
1. How would you defend a RAG assistant against instructions hidden in a retrieved document?
2. Why is prompt-based filtering alone insufficient?
3. Design the permission model for a coding agent that can run shell commands.

## Practice in this repo
- Injection detection, guardrails and judge evaluation: [GenAI 11](/problem-set/problems/genai/problem-11/).
- Tool permission gates and durable approvals: [GenAI 15](/problem-set/problems/genai/problem-15/).
- Agent permission rules and fail-closed hooks: [AI-assisted coding labs 2–3](/problem-set/problems/claude/problem-2/).
- Spot `eval` of model output and cross-tenant leaks in a PR: [judgment 2](/problem-set/problems/judgment/problem-2/).

## Sources
- [OWASP Top 10 for LLM Applications 2025](https://genai.owasp.org/llm-top-10/).
