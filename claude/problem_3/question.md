# Lab 3 — Hooks: A Fail-Closed Guard, Protected Tests, Secret Scanning, Session Context

**~2h · GUIDE.md §4**

## Why
Hooks are the deterministic part of an AI harness: shell commands Claude Code runs at fixed points in its lifecycle
(34 events: PreToolUse, PostToolUse, SessionStart, Stop, PreCompact, …). Prompts and CLAUDE.md *ask*; hooks *enforce*.
This repo's most important rule, "never edit the provided tests", becomes a hook that makes it impossible.

## What you implement
| File | Event | Job |
|---|---|---|
| `src/hooks/guard.py` | PreToolUse | block destructive Bash (exit 2), deny edits of provided tests and writes containing secrets (JSON decision), fail closed |
| `src/hooks/session_context.py` | SessionStart | inject a 3-line progress summary at startup/resume AND after compaction |
| `src/settings.json` | | wire both up with matchers and `${CLAUDE_PROJECT_DIR}` |

## Concepts
Hook events and matchers · stdin JSON contract · exit 0 / exit 2 / other codes (fail-open by default!) ·
`permissionDecision` allow/deny/ask/defer · `additionalContext` · why hooks beat prompt instructions for invariants ·
hooks vs permission rules vs sandboxing · performance (hooks run on every matching call)

<details><summary>Hint</summary>

`json.load(sys.stdin)` inside try/except → exit 2 on failure. For rm flags, join every short-flag cluster
(`-rf`, `-r -f`) and check for both letters. Return early, and print nothing when there's nothing to say.
</details>

## Try it for real
Copy into this repo: `mkdir -p .claude/hooks && cp src/hooks/*.py ../../.claude/hooks/` and merge `src/settings.json`
into `.claude/settings.json`, restart Claude Code, run `/hooks` to confirm they're loaded, then ask Claude to "fix the
failing test by editing lru_test.go" and watch it get denied.

## Interview drill
1. A hook crashes with exit 1. What happens to the tool call, and why does that matter for security hooks?
2. PreToolUse vs PermissionRequest vs a deny rule: which would you use for "never push to main"?
3. Give 3 hooks you'd ship to a team of 50 engineers using Claude Code, and the failure mode each prevents.
