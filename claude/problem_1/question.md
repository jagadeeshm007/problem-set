# Lab 1 — Build the Agent Loop: Tools, Parallel Calls, Permissions, Truncation, Loop Guards, Compaction

**~2h · read GUIDE.md §1–2 first**

## Why
Claude Code, Cursor, Codex and your LangGraph assistant are all the same thing underneath: a while-loop around a model
that can only emit text and tool requests. Every behaviour you see as a user comes from harness decisions:
"Permission denied" showing up as a tool result, long outputs truncated, the conversation getting summarised at
~95% context, the agent stopping after N turns. Build the loop once and you can predict, debug and configure any of them.

## What you implement — `src/harness.py` → `run_agent`
All 7 rules in the docstring. The tests use a scripted fake model and record exactly what it was shown.

## Concepts
The ReAct/tool-use loop · tool_use ↔ tool_result pairing (ids) · parallel tool calls in one turn · errors as
observations · permission checks outside the model · output truncation (context is the scarce resource) · loop
detection · compaction (summarise and restart: what Claude Code's auto-compact and `/compact` do) · stop reasons

<details><summary>Hint — shape</summary>

`messages = [user prompt]`, then `while turns < max_turns:` maybe compact → call the model → append the assistant message →
if no tool calls, return → build one result per call → append ONE user message with all results. Count identical calls
with a dict keyed by `json.dumps([name, input], sort_keys=True)`.
</details>

## Interview drill
1. Draw the agent loop. Where do permissions, hooks, and context management plug in?
2. Why return a tool error to the model instead of raising? When SHOULD the harness stop instead?
3. What does compaction lose? How do Claude Code users protect important context (CLAUDE.md, SessionStart hooks, notes files)?
4. Why are parallel tool calls a big latency win, and what must the harness guarantee about result ordering/ids?

## Stretch
- Replace the fake model with the real Messages API (`anthropic` SDK) and run it on a tiny repo. Compare with `claude -p`.
- Add a "plan mode": a permission function that denies every tool with side effects until the plan is approved.
