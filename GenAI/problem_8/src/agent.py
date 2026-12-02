"""A tool-calling agent loop from scratch (what LangGraph's prebuilt ReAct agent / OpenAI Agents SDK do)."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Callable


class ToolError(Exception):
    pass


def tool(fn: Callable) -> Callable:
    """Decorator: attach fn.schema = {"name", "description", "parameters"} built from the signature:
       str -> "string", int -> "integer", float -> "number", bool -> "boolean",
       list[str] -> {"type": "array", "items": {"type": "string"}}, Literal["a", "b"] -> {"type": "string", "enum": [...]},
       Optional[X] / X | None -> X's schema (and NOT required). Params with defaults are not required either.
    description = first line of the docstring; each parameter's "description" comes from a Google-style
    "Args:" section ("    city: The city name."), if present.
    parameters = {"type": "object", "properties": {...}, "required": [...], "additionalProperties": False}"""
    # TODO: implement
    return fn


class Registry:
    def __init__(self) -> None:
        # TODO
        pass

    def register(self, fn: Callable) -> None:
        """Register a @tool function (one without .schema -> ToolError)."""
        # TODO: implement

    def schemas(self) -> list[dict]:
        """All tool schemas, sorted by name."""
        # TODO: implement
        return []

    def call(self, name: str, arguments: dict | str) -> str:
        """Run a tool. arguments may be a JSON string. Raise ToolError for an unknown tool, invalid JSON,
        a missing required argument, an unexpected argument, or a wrong basic type (bool is not int!).
        The result is returned as a string (dict/list results -> json.dumps)."""
        # TODO: implement
        return ""


@dataclass
class AgentResult:
    answer: str | None
    messages: list[dict]
    steps: int
    stopped: str | None = None  # None (finished), "max_steps" or "loop"
    tool_calls: list[tuple[str, dict]] = field(default_factory=list)


def run_agent(llm: Callable[[list[dict], list[dict]], dict], registry: Registry, user_message: str,
              system: str = "You are a helpful assistant.", max_steps: int = 5) -> AgentResult:
    """The loop. messages start as [system, user]. Each step: reply = llm(messages, registry.schemas()).
      reply = {"content": str | None, "tool_calls": [{"id": str, "name": str, "arguments": dict | str}, ...]}
    - Append {"role": "assistant", "content": ..., "tool_calls": [...]} to messages.
    - No tool calls -> finished: answer = content.
    - Otherwise run EVERY call in order; append {"role": "tool", "tool_call_id": id, "content": result}.
      A ToolError or any exception becomes content "error: <message>" (the model gets to fix it). Never raise.
    - The same (name, arguments) requested a 3rd time -> stop with stopped="loop", answer=None.
    - After max_steps LLM calls without a final answer -> stopped="max_steps", answer=None.
    steps = number of LLM calls made; tool_calls = every (name, parsed args) executed."""
    # TODO: implement
    return AgentResult(None, [], 0)
