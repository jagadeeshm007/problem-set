"""Claude Code headless mode for CI: run `claude -p … --output-format stream-json --verbose` and turn the event stream
into something a pipeline can act on (pass/fail, cost, which tools ran, what was denied).

Each stdout line is one JSON object (see tests/fixtures/*.jsonl and question.md):
  {"type": "system", "subtype": "init", "session_id", "model", "tools", "mcp_servers": [{"name", "status"}], …}
  {"type": "system", "subtype": "api_retry", "attempt", "max_retries", "retry_delay_ms", "error_status", …}
  {"type": "assistant", "message": {"content": [text / tool_use blocks]}, "parent_tool_use_id": null | "toolu_…"}
  {"type": "user", "message": {"content": [tool_result blocks]}, "parent_tool_use_id": …}
  {"type": "stream_event", "event": {…partial message deltas…}}          (only with --include-partial-messages)
  {"type": "result", "subtype": "success" | "error_…", "is_error", "result", "session_id", "total_cost_usd",
   "num_turns", "permission_denials": [{"tool_name", "tool_use_id", "tool_input"}]}
The result event is the final answer but is not guaranteed to be the LAST line; keep reading. Lines that aren't
JSON objects (blank lines, stray logs) must be skipped, never crash the pipeline.
"""
from __future__ import annotations

from typing import Iterable


def summarize_stream(lines: Iterable[str]) -> dict:
    """Return {
        "session_id": str | None, "model": str | None,
        "failed_mcp_servers": [names whose init status isn't "connected"],
        "tools_used": [tool_use names of the MAIN agent, in order],
        "subagent_tools": [tool_use names from messages with a parent_tool_use_id, in order],
        "failed_tools": [names of tools whose tool_result has is_error true (map tool_use_id → name)],
        "permission_denials": [tool_name, …] from the result event,
        "api_retries": number of api_retry events,
        "final_text": result text or None, "is_error": bool (True if no result event at all),
        "cost_usd": float (0.0 if absent), "num_turns": int (0 if absent),
    }"""
    raise NotImplementedError  # TODO


def build_ci_command(prompt: str, *, allowed_tools: list[str], max_budget_usd: float, json_schema: dict | None = None) -> list[str]:
    """argv (a LIST, never a shell string: the prompt may contain quotes and $) for a non-interactive CI run:
    claude -p <prompt>, stream-json output (which requires --verbose), permission mode dontAsk (anything not
    pre-approved is refused instead of hanging on a prompt nobody can answer), --allowedTools joined by commas,
    --max-budget-usd, and --json-schema <compact JSON> when a schema is given."""
    raise NotImplementedError  # TODO
