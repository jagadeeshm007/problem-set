"""The agent loop at the heart of every coding harness (Claude Code, Cursor, Codex, your LangGraph agent).

A "harness" = model + tools + a loop + context management + permissions. The model only ever produces text and
tool-use requests; EVERYTHING else (running tools, deciding what's allowed, what the model sees next, when to stop)
is the harness. Build one and you understand why Claude Code behaves the way it does.

Message format (Anthropic Messages API style):
  user:      {"role": "user", "content": "text"}  or  {"role": "user", "content": [tool_result blocks]}
  assistant: {"role": "assistant", "content": [{"type": "text", "text": …}, {"type": "tool_use", "id", "name", "input"}]}
  tool_result block: {"type": "tool_result", "tool_use_id": …, "content": str, "is_error": bool}
"""
from __future__ import annotations

import json
from dataclasses import dataclass, field
from typing import Callable, Literal


@dataclass
class ToolCall:
    id: str
    name: str
    input: dict


@dataclass
class ModelTurn:
    text: str
    tool_calls: list[ToolCall] = field(default_factory=list)


Model = Callable[[str, list[dict]], ModelTurn]          # (system prompt, messages) -> one assistant turn
Tool = Callable[[dict], str]
Decision = Literal["allow", "ask", "deny"]


@dataclass
class AgentResult:
    final_text: str
    stop_reason: str            # "end_turn" | "max_turns"
    turns: int                  # number of model calls
    messages: list[dict]
    compactions: int = 0


def estimate_tokens(messages: list[dict]) -> int:
    """PROVIDED: crude but deterministic: 4 characters ≈ 1 token."""
    return len(json.dumps(messages)) // 4


def run_agent(
    model: Model,
    tools: dict[str, Tool],
    prompt: str,
    *,
    system: str = "",
    max_turns: int = 20,
    max_tool_output: int = 2_000,
    permission: Callable[[str, dict], Decision] = lambda name, inp: "allow",
    ask_user: Callable[[str, dict], bool] = lambda name, inp: False,
    context_budget: int | None = None,
    compact: Callable[[list[dict]], str] | None = None,
) -> AgentResult:
    """Run the loop until the model answers without tool calls (stop_reason "end_turn") or max_turns model calls.

    Rules (each one is a real harness behaviour; the tests check them):
    1. Append the model's turn as ONE assistant message: a text block (if text) then one tool_use block per call.
    2. Execute every tool call of that turn, then send ALL results back in ONE user message, in the SAME ORDER as
       the calls (parallel tool calls). Every tool_use must get exactly one tool_result.
    3. Errors are observations, not crashes: unknown tool, a tool raising, or a denied permission all produce a
       tool_result with is_error=True and a helpful message ("Unknown tool: x", "Error: <exception>",
       "Permission denied: <name>"). permission() == "ask" → ask_user(); False means denied.
    4. Truncate tool output longer than max_tool_output chars: keep the first max_tool_output chars and append
       f"\\n…[truncated {n} chars]" where n is the number of chars dropped.
    5. Loop guard: if the model requests the exact same (name, input) as a call it already made 2 times before,
       don't run it; return is_error "Repeated identical call 3 times; change approach."
    6. Context management: before each model call, if context_budget is set and estimate_tokens(messages) exceeds
       it, call compact(messages) → summary, and restart the history as a single user message:
       f"{prompt}\\n\\n<summary_of_previous_work>\\n{summary}\\n</summary_of_previous_work>". Count compactions.
    7. final_text = the text of the last assistant turn.
    """
    raise NotImplementedError  # TODO
