"""A LangGraph-style state machine runtime from scratch: nodes, edges, conditional routing,
per-key state reducers, checkpoints per thread, human-in-the-loop interrupts, recursion limits."""

from __future__ import annotations

from typing import Any, Callable, Iterator

END = "__end__"


class GraphError(Exception):
    """Invalid graph definition (raised by compile)."""


class GraphRecursionError(Exception):
    """More than max_steps node executions in one invoke/resume."""


class MemoryCheckpointer:
    """Stores a snapshot after every node execution, per thread_id."""

    def __init__(self) -> None:
        # TODO
        pass

    def put(self, thread_id: str, snapshot: dict) -> None:
        """snapshot = {"state": <deep copy of state>, "next": <node name or END>, "step": <int>}"""
        # TODO: implement

    def latest(self, thread_id: str) -> dict | None:
        # TODO: implement
        return None

    def history(self, thread_id: str) -> list[dict]:
        """All snapshots, oldest first."""
        # TODO: implement
        return []


class StateGraph:
    def __init__(self, reducers: dict[str, Callable[[Any, Any], Any]] | None = None) -> None:
        """reducers: per-key merge functions, e.g. {"messages": operator.add}.
        Keys without a reducer are overwritten by node updates."""
        # TODO
        pass

    def add_node(self, name: str, fn: Callable[[dict], dict | None]) -> None:
        """fn(state) returns a partial update dict (or None). Name END or a duplicate -> GraphError."""
        # TODO: implement

    def add_edge(self, src: str, dst: str) -> None:
        # TODO: implement
        pass

    def add_conditional_edges(self, src: str, router: Callable[[dict], str], mapping: dict[str, str] | None = None) -> None:
        """After src, call router(state); the result (mapped through `mapping` if given) is the next node or END."""
        # TODO: implement

    def set_entry(self, name: str) -> None:
        # TODO: implement
        pass

    def compile(self, checkpointer: MemoryCheckpointer | None = None, interrupt_before: list[str] | tuple = ()) -> "CompiledGraph":
        """Validate: an entry is set; every edge endpoint is a known node (or END); every node has
        exactly one way out (an edge OR conditional edges, not both, not neither); interrupt_before names exist."""
        # TODO: implement
        return CompiledGraph()


class CompiledGraph:
    def invoke(self, state: dict, thread_id: str | None = None, max_steps: int = 25) -> dict:
        """Run from the entry with a copy of `state` until END or an interrupt. Returns the current state.
        With interrupt_before=[X]: stop BEFORE executing X and return the state; the latest checkpoint must say
        next=X (it already does if a node just ran, so don't write a duplicate). One snapshot per executed node.
        Interrupts need a checkpointer and a thread_id (else GraphError)."""
        # TODO: implement
        return state

    def resume(self, thread_id: str, update: dict | None = None, max_steps: int = 25) -> dict:
        """Continue an interrupted thread from its latest checkpoint: apply `update` (through the
        reducers), then execute the pending node (it is NOT interrupted again for this resume) and go on.
        Nothing pending (finished thread or unknown thread) -> GraphError."""
        # TODO: implement
        return {}

    def next_node(self, thread_id: str) -> str | None:
        """The pending node of an interrupted thread, or None."""
        # TODO: implement
        return None

    def stream(self, state: dict, thread_id: str | None = None, max_steps: int = 25) -> Iterator[tuple[str, dict]]:
        """Like invoke, but yield (node_name, update) after each node runs."""
        # TODO: implement
        return iter(())
