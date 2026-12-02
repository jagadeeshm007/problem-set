---
title: "Agent Skills (Anthropic, 2025): packaging expertise for agents with progressive disclosure"
description: "How Agent Skills package instructions, scripts and resources as folders with a SKILL.md file that agents load only when needed, why progressive disclosure matters for context windows, and its release as an open standard."
lastReviewed: "2026-12-02"
sidebar:
  order: 2025
  label: "Agent Skills · 2025"
---

:::tip[At a glance]
**Anthropic** · Agent Skills announced October 16, 2025 (Barry Zhang, Keith Lazuka, Mahesh Murag on the engineering blog) ·
published as an open standard in December 2025
:::

## The problem
General-purpose agents are capable but lack an organisation's **specific know-how**: how this team writes reports, which
script validates a spreadsheet, the steps of an internal process. Putting all of that into every prompt wastes the context
window, and long system prompts make agents worse at everything else. Building a separate specialised agent per task
doesn't scale either.

## The key idea
Package expertise as a **skill**: a folder containing a `SKILL.md` file (with `name` and `description` in YAML frontmatter
and instructions in the body), plus optional scripts and reference files. Skills use **progressive disclosure**:

```text
level 1: name + description of every installed skill   → always in context (a few tokens each)
level 2: the SKILL.md body                              → loaded when the task matches the description
level 3: linked files and scripts                       → read or executed only when the instructions need them
```

So an agent can have many skills installed while paying context only for the ones it uses. Skills are portable across
Claude apps, Claude Code and the API, and in December 2025 the format was published as an open standard.

## Trade-offs
- **The description is everything:** a vague description means the skill never triggers (or triggers wrongly).
- **Skills can include code:** installing one is like installing software, so trust and review matter.
- **Instructions are not guarantees:** invariants still need hooks, permissions or code, not prose.

## What it changed
Skills gave teams a lightweight, shareable way to customise agents without fine-tuning or building new agents, and made
**context engineering** (deciding what enters the model's window, and when) a first-class design concern.

## Build a toy version
- Package skills, a subagent, hooks and MCP servers as a plugin: [AI-assisted coding lab 4](/problem-set/problems/claude/problem-4/).
- How the agent loop and context management work underneath: [lab 1](/problem-set/problems/claude/problem-1/).

## Sources
- Anthropic, [Equipping agents for the real world with Agent Skills](https://www.anthropic.com/engineering/equipping-agents-for-the-real-world-with-agent-skills) (October 2025).
- [Claude blog: Skills](https://claude.com/blog/skills) (October 2025) · [agentskills.io](https://agentskills.io/) (open standard).
