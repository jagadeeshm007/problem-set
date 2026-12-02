"""A durable agent runtime: Temporal-style event sourcing in ~150 lines, plus a permission gate for tools.

Agents crash mid-task, wait days for a human, and call tools with side effects. Durable execution means: record
every non-deterministic thing a workflow does (activity results, the time, timers, signals) in an append-only log, and
on restart REPLAY the workflow function from the top, feeding it recorded results instead of re-running side effects.
"""
from __future__ import annotations

import json
import pathlib
from dataclasses import dataclass
from typing import Any, Callable

# ---------------- PROVIDED (don't edit) ----------------


class Crash(BaseException):
    """Simulates the process being killed (OOM, node drain). Never catch it: it must propagate out of run()."""


class EventLog:
    """Append-only JSON-lines file. Each event is a dict with at least a "type" key. Survives "restarts"
    (a new EventLog on the same path sees everything written before)."""

    def __init__(self, path: str | pathlib.Path):
        self.path = pathlib.Path(path)
        self.path.touch()

    def events(self) -> list[dict]:
        return [json.loads(line) for line in self.path.read_text().splitlines() if line.strip()]

    def append(self, event: dict) -> None:
        with self.path.open("a") as f:
            f.write(json.dumps(event) + "\n")
            f.flush()


@dataclass
class Result:
    status: str  # "completed" | "waiting"
    value: Any = None
    waiting_for: str | None = None  # "timer" or the signal name


class NonDeterminismError(Exception):
    """Replay saw the workflow do something different from what the history says it did."""


class ActivityFailed(Exception):
    """An activity failed after all retries. Raised inside the workflow (which may catch it), and again on replay."""


class PermissionDenied(Exception):
    pass


# ---------------- YOUR CODE ----------------


class Context:
    """Passed to workflow functions. Everything non-deterministic must go through it."""

    def activity(self, name: str, *args: Any, retries: int = 0) -> Any:
        """Run activity `name(*args)` (at most 1 + retries attempts on Exception), record the outcome, return the result.
        Replaying: return/raise the RECORDED outcome without running it; if the recorded event is for a different
        name/args → NonDeterminismError. A Crash propagates and records nothing (so the activity re-runs after restart:
        at-least-once)."""
        raise NotImplementedError  # TODO

    def now(self) -> float:
        """The runtime clock, recorded on first execution and replayed afterwards (never call time.time() in workflows)."""
        raise NotImplementedError  # TODO

    def sleep(self, seconds: float) -> None:
        """Durable timer: record fire_at = now + seconds. If the clock hasn't reached it, suspend the workflow
        (run() returns Result("waiting", waiting_for="timer")). A later run() continues once clock() >= fire_at."""
        raise NotImplementedError  # TODO

    def wait_signal(self, name: str) -> Any:
        """Return the payload of the next unconsumed signal `name` (sent with Runtime.signal, possibly BEFORE the
        workflow got here), or suspend with waiting_for=name. Each signal is consumed once."""
        raise NotImplementedError  # TODO


class Runtime:
    def __init__(self, activities: dict[str, Callable[..., Any]], clock: Callable[[], float]):
        raise NotImplementedError  # TODO

    def run(self, workflow: Callable[..., Any], log: EventLog, *args: Any) -> Result:
        """Run (or resume, by replaying `log`) workflow(ctx, *args) until it returns or suspends."""
        raise NotImplementedError  # TODO

    def signal(self, log: EventLog, name: str, payload: Any) -> None:
        """Deliver an external event (a human approval, a webhook) to the workflow's log."""
        raise NotImplementedError  # TODO


class ToolGate:
    """Least-privilege checks before an agent's tool call runs.

    - tool not in `allowed` → PermissionDenied
    - every argument whose key is "path" or ends with "_path" must resolve INSIDE `workspace`
      (reject "..", absolute paths elsewhere, and symlinks that point outside) → PermissionDenied
    - returns True if the tool is in `needs_approval` (the caller must then wait for a human), else False
    """

    def __init__(self, workspace: str | pathlib.Path, allowed: set[str], needs_approval: set[str]):
        raise NotImplementedError  # TODO

    def check(self, tool: str, args: dict[str, Any]) -> bool:
        raise NotImplementedError  # TODO
