# Lab 8 — Field Exercise: AI-DLC vs Plain Claude Code (spec-driven vs conversational AI development)

**~3h (spread over 2 days) · graded by Claude**

## Why
Two ways to build with an agent are emerging. One is **conversational** (Claude Code: explore → plan → code → verify,
you steer). The other is **structured/spec-driven** (AI-DLC on this machine, plus similar ideas in Kiro and spec-kit:
the AI drives a lifecycle of intent → requirements → design → units → code, with human approval gates and an audit trail).
Teams are choosing between them right now, and "how does your team use AI to ship?" is a standard 2026 interview question.
Have an answer from experience, with numbers.

## What you do
1. **Pick a real, small task in this repo** that touches 2–4 files and needs a design decision. Examples:
   `make stats` that aggregates every PROGRESS.md into one table; a `make new-attempt` that archives a solution;
   evolving one of your solved problems with a Level 2.
2. **Run A: AI-DLC.** `aidlc --version` (2.11 is installed), then in a git worktree run `/aidlc <your task>` in Claude Code.
   Let it propose the scope and plan, answer its questions, and stop at each approval gate to read what it produced
   (`aidlc/spaces/default/intents/…`). Note what you approved, rejected, or edited.
3. **Run B: plain Claude Code** in another worktree (`claude -w plain-run`): Shift+Tab into **plan mode**, ask for a plan,
   correct it, then let it implement and verify. Use `/cost` or the status line for usage.
4. Review both diffs as if they were PRs (use your judgment-track checklist). Count real defects.
5. Fill in `src/JOURNAL.md`, then `make test P=8` (structure) and **"review claude problem 8"** (substance).

## What to observe
- Where did each approach spend tokens and your attention? Which questions were useful, and which were ceremony?
- How did each handle verification? Did either claim success without running the tests?
- What would you trust each with: a typo fix, a new endpoint, a payments migration?
- Which artifacts would a teammate (or an auditor) want afterwards?

## Interview drill
1. "How do you use AI coding tools on your team?" Answer in 2 minutes with a concrete example and a metric.
2. How do you stop an agent from "making tests pass" by editing the tests? (Hint: your lab 3 hook, review, CI.)
3. When is structured ceremony worth its cost? When is it waste?
4. How do you review AI-generated code at volume without rubber-stamping it?
