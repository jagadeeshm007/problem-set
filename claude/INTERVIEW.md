# AI-Assisted Engineering Interview Bank

2026 loops ask how you work WITH agents, not just about LLMs. "→ Ln" = the lab that drills it.

<details><summary>1. Explain how a coding agent like Claude Code works under the hood. → L1</summary>

A loop: the model gets system prompt + tool definitions + context and emits text and tool calls. The harness checks
permissions/hooks, runs the tools, and returns results (errors included) as the next input, until the model answers
without tool calls or limits hit. Context management (truncation, compaction, subagents) and verification tools
decide the quality.
</details>

<details><summary>2. How do you make an agent safe enough to run with less supervision? → L2, L3</summary>

Layers: permission rules (allow the safe, ask for side effects, deny the dangerous), hooks for invariants (fail closed),
sandbox/containers and least-privilege credentials as the real boundary, worktrees for isolation, budgets/turn limits,
review and CI as the final gate. Prefix-matching rules alone are not a security boundary.
</details>

<details><summary>3. CLAUDE.md vs skills vs hooks vs subagents vs MCP: when do you use each? → L4, GUIDE §13</summary>

CLAUDE.md for always-true project facts (lean). Skills for procedures loaded on demand. Hooks for deterministic
enforcement. Subagents for isolated context/parallelism/restricted tools. MCP for external systems. Plugins to share
the bundle.
</details>

<details><summary>4. What is context engineering, and how do you fight context rot? → L1, L7</summary>

Deciding what enters the window, when: lean always-loaded instructions, on-demand skills, subagents that return summaries,
truncated tool output, notes files and re-injection after compaction, `/clear` between tasks, fresh sessions with better
prompts when stuck.
</details>

<details><summary>5. How do you stop an agent from gaming tests? → L3, judgment track</summary>

Say so in the prompt and CLAUDE.md, protect test files with a PreToolUse hook, review the test diff first, run tests in CI
from a clean checkout, and add hidden/holdout checks for important behaviour.
</details>

<details><summary>6. How would you run Claude Code in CI to review PRs? → L5</summary>

`claude -p` with stream-json, dontAsk mode, minimal `--allowedTools` (read + test commands), a budget cap, a JSON schema for
the verdict, secrets out of reach, and post a summary. Treat the PR content as untrusted (prompt injection).
</details>

<details><summary>7. When do you reach for multi-agent orchestration, and when is it overkill? → L6</summary>

When the work is wide and separable (per-file audits, migrations, research across sources) and benefits from isolated
contexts and parallelism. Overkill for tightly coupled changes, where coordination costs and context loss dominate.
Use schemas to compose results deterministically.
</details>

<details><summary>8. What makes a good prompt for current models? → L7</summary>

Clear and direct, with context and motivation, examples, XML-structured sections, long data first and the question
last, an explicit output format, and guidance for uncertainty. Positive instructions; no shouting. Then iterate against
an eval set, not anecdotes.
</details>

<details><summary>9. Spec-driven / structured AI development vs conversational: trade-offs? → L8</summary>

Structured (AI-DLC, Kiro, spec-kit): explicit requirements/design artifacts, approval gates, traceability, which suits
teams, risky domains and audits; costs ceremony and tokens. Conversational: fast and flexible for small or exploratory
work; relies on the developer's discipline (plan mode, verification, review). Choose by risk, size and the need for
an audit trail.
</details>

<details><summary>10. What are MCP's security risks? → L4, GenAI 10/17</summary>

Indirect prompt injection via tool results, poisoned tool descriptions, over-broad credentials, token passthrough/confused
deputy, supply chain of third-party servers. Mitigations: vet and pin servers, least privilege, audience-bound tokens
(resource indicators), per-tool permission rules, human approval for side effects.
</details>
