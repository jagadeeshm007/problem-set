# Lab 6 — Workflows: Orchestrate Many Subagents with a Script

**~1.5h · GUIDE.md §9 · needs node**

## Why
One agent in one context window doesn't scale to "review all 26 Go problems" or "audit every route". Claude Code's
**workflows** are JavaScript scripts that fan work out to many subagents deterministically: pipelines, parallelism,
structured outputs with schemas, phases and resumable runs. They're the orchestration layer above subagents.

## What you write — `src/review-track.js`
- `meta`: name `review-track`, a description (≥ 20 chars), phases `Review` then `Summarize` (a pure literal)
- for every `args.files` entry, a reviewer agent labelled `review:<file>`, phase `Review`, with a JSON schema containing
  `issues` (each `{line, severity, message}`) and the file name in the prompt, all running concurrently (`pipeline`)
- a failed agent returns `null`: collect those files in `failed` instead of crashing
- if there are issues: ONE summarizer (`label: 'summary'`, phase `Summarize`, schema with `markdown`) whose prompt
  contains the findings; return `{issues, report: summary.markdown, failed}`
- no issues: skip the summarizer and return `{issues: 0, report: 'clean', failed}`
- no `Date.now()` / `Math.random()` (replayability)

`tests/run_workflow.mjs` mocks the documented runtime. Then use it for real: copy it to `.claude/workflows/`, run
`/review-track` with your files, and watch `/workflows`.

## Interview drill
1. Subagents vs workflows vs agent teams: when does each fit?
2. Why must workflow scripts be deterministic (no time/random)? Same reason as lab GenAI 15.
3. How do structured outputs (schemas) change how you can compose agents?
