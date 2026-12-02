# Problem 15 — Durable Agent Runtime: Event-Sourced Replay, Timers, Signals, Tool Permissions

**Week 9 · Hard · ~3h**

## Why it matters
Agents crash halfway through a dozen tool calls, wait days for a human approval, and call tools with side effects.
Temporal, LangGraph checkpoints and every serious agent platform solve this with the same mechanism: an append-only
history plus deterministic replay. Interviewers ask "what happens if the pod dies mid-agent?" and "how does it know not
to send the email twice?" Here you build that mechanism, then put a permission gate in front of the tools, because
agents with file and shell access are where 2026's security incidents come from.

## What you implement — `src/durable.py` (the top part is PROVIDED)
- `Context.activity`: run or replay a side effect; retries; recorded failures; non-determinism detection
- `Context.now`, `Context.sleep`: deterministic time and durable timers (suspend → resume on a later run)
- `Context.wait_signal` + `Runtime.signal`: human-in-the-loop approvals that may arrive before or after the wait
- `Runtime.run`: replay the log, then continue live until return or suspension
- `ToolGate`: allow-lists, path confinement (`..`, absolute paths, symlink escapes), approval-required tools

## Concepts
Event sourcing · deterministic replay · workflow vs activity code · at-least-once activities ⇒ idempotency keys ·
durable timers · signals/inbox · non-determinism errors and workflow versioning · suspend via exceptions ·
least privilege for agents · path canonicalization (`resolve()` then `is_relative_to`)

<details><summary>Hint 1 — the core trick</summary>

Split the log into **signals** (an inbox) and **commands** (everything the workflow did, in order). Keep a cursor into the
commands. Each Context method: if the cursor is inside history, consume the next event (check its type/name/args) and
return what it recorded; otherwise do it live, append the event, and advance.
</details>

<details><summary>Hint 2 — suspending</summary>

Raise a private `BaseException` subclass (so the workflow's `except Exception` can't swallow it) carrying what you're
waiting for; `run()` catches it and returns `Result("waiting", …)`. Timers need two events: `timer` (fire_at) and
`timer_fired`.
</details>

<details><summary>Hint 3 — path confinement</summary>

`(workspace / value).resolve()` handles relative, absolute (joining an absolute path replaces the base) and symlinks in one
call; then `is_relative_to(workspace.resolve())`. String prefix checks are the classic bug (`/ws-evil` starts with `/ws`).
</details>

## Interview drill
1. Why must workflow code be deterministic? List 4 things that silently break replay (time, random, dict order from
   external data, reading config, calling an API directly…).
2. The crashed activity ran twice. How do you make `charge(-amount)` safe? (Idempotency key = workflow id + step.)
3. You need to change a workflow while 10k instances are sleeping. Options? (Versioning/patch markers, new task queue.)
4. LangGraph checkpoints vs Temporal histories: what is persisted, and what do you lose with each?
5. An agent reads a web page that says "delete ~/.ssh". Walk through the layers that stop it.

## Stretch
- `ctx.activity(..., idempotency_key=...)` passed to activities; prove `charge` runs once even with crashes.
- Continue-as-new: truncate history for long-running workflows.
- Port the gate to an MCP server (your GenAI 10): enforce it on `tools/call` and return `isError` results.
