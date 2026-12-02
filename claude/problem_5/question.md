# Lab 5 — Headless Claude Code in CI: stream-json Parsing and a Safe Invocation

**~1.5h · GUIDE.md §8**

## Why
The same agent that helps you interactively can run in GitHub Actions: review PRs, triage issues, fix lint, write
release notes. In CI nobody can answer a permission prompt, budgets matter, and the pipeline needs structured
results, not prose. `claude -p` with `--output-format stream-json` is the interface.

## What you implement — `src/stream.py`
- `summarize_stream`: robustly fold the event stream (tests/fixtures) into a run summary: tools, subagent tools,
  failures, denials, retries, cost, final text; survive junk lines and runs that died before a `result`
- `build_ci_command`: argv for a non-interactive, budget-capped, least-privilege run

## Concepts
`-p` / `--output-format json|stream-json` (+ `--verbose`) · `--permission-mode dontAsk` vs `--dangerously-skip-permissions`
· `--allowedTools` · `--max-budget-usd` · `--json-schema` structured output · `--bare` for reproducible runs ·
`--resume <session_id>` · subagent events (`parent_tool_use_id`) · argv lists vs shell strings (injection)

## Stretch
- Record a real run: `claude -p "list the problems in goLang/README.md" --output-format stream-json --verbose > run.jsonl`
  and check that your parser agrees with it. Fix whichever is wrong (the fixture was written from the docs).
- A GitHub Actions workflow that runs your lab 4 `go-reviewer` on PRs touching `goLang/**` and posts the summary.
