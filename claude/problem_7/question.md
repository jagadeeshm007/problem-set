# Lab 7 — Prompt Engineering That Survives Production: Rewrite Four Bad Prompts

**~2h · GUIDE.md §10 · graded by Claude after the lint passes**

## Why
Prompts are code that nobody reviews. The four in `BEFORE.md` come from real codebases: shouting, no context, no
format, data and question in the wrong order, a secret in CLAUDE.md. Rewrite each with the techniques from Anthropic's
current guidance (platform.claude.com → Prompt engineering → Prompting best practices): be clear and direct, add
context (WHY), use examples, structure with XML tags, give a role, long documents first with the question last, ask for
quotes, define the output, and say what to do when unsure. Current models follow instructions precisely, so aggressive
emphasis ("CRITICAL: You MUST") now causes overtriggering rather than compliance.

## What you write — `src/prompts/`
`code_review_system.md`, `extract_call.md` (a sales-call compliance judge), `long_doc_qa.md`, `CLAUDE.md` (for a Go service).
`make test P=7` checks the structure; **"review claude problem 7"** grades quality against the rubric below.

## Rubric (Claude uses this)
Clarity (would a new colleague understand the task?) 25% · Context & motivation 20% · Output specification 20% ·
Examples (diverse, matching the format) 15% · Robustness (uncertainty, missing data, injection in inputs) 10% · Economy
(no filler; CLAUDE.md lean) 10%.

## Stretch
- Build a tiny eval for `extract_call.md`: 10 transcripts with labels, run it through the API (or Ollama), measure
  agreement with Cohen's kappa from GenAI 16. Iterate the prompt against the eval set, not against vibes.
- Run `/doctor prompt-audit` (or `/claude-api prompt-audit`) on your CLAUDE.md and compare its findings with yours.
