import operator
import pathlib
import sys

import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
from graph import END, GraphError, GraphRecursionError, MemoryCheckpointer, StateGraph  # noqa: E402


def linear():
    g = StateGraph(reducers={"log": operator.add})
    g.add_node("a", lambda s: {"x": s["x"] + 1, "log": ["a"]})
    g.add_node("b", lambda s: {"x": s["x"] * 10, "log": ["b"]})
    g.add_edge("a", "b")
    g.add_edge("b", END)
    g.set_entry("a")
    return g


def test_linear_with_reducer():
    out = linear().compile().invoke({"x": 1, "log": []})
    assert out == {"x": 20, "log": ["a", "b"]}


def test_input_not_mutated():
    inp = {"x": 1, "log": []}
    linear().compile().invoke(inp)
    assert inp == {"x": 1, "log": []}


def test_conditional_loop():
    g = StateGraph(reducers={"tries": operator.add})
    g.add_node("attempt", lambda s: {"tries": 1})
    g.add_node("done", lambda s: {"status": "ok"})
    g.add_conditional_edges("attempt", lambda s: "again" if s["tries"] < 3 else "finish",
                            {"again": "attempt", "finish": "done"})
    g.add_edge("done", END)
    g.set_entry("attempt")
    assert g.compile().invoke({"tries": 0}) == {"tries": 3, "status": "ok"}


def test_router_can_return_end_and_nodes_can_return_none():
    g = StateGraph()
    g.add_node("check", lambda s: None)
    g.add_conditional_edges("check", lambda s: END)
    g.set_entry("check")
    assert g.compile().invoke({"k": 1}) == {"k": 1}


def test_stream():
    events = list(linear().compile().stream({"x": 1, "log": []}))
    assert events == [("a", {"x": 2, "log": ["a"]}), ("b", {"x": 20, "log": ["b"]})]


def test_recursion_limit():
    g = StateGraph()
    g.add_node("spin", lambda s: {})
    g.add_edge("spin", "spin")
    g.set_entry("spin")
    with pytest.raises(GraphRecursionError):
        g.compile().invoke({}, max_steps=10)


@pytest.mark.parametrize("build", [
    lambda g: (g.add_node("a", dict), g.add_edge("a", "ghost"), g.set_entry("a")),             # unknown target
    lambda g: (g.add_node("a", dict), g.set_entry("a")),                                       # no way out
    lambda g: (g.add_node("a", dict), g.add_edge("a", END)),                                   # no entry
    lambda g: (g.add_node("a", dict), g.add_edge("a", END), g.add_conditional_edges("a", lambda s: END), g.set_entry("a")),
])
def test_compile_validation(build):
    g = StateGraph()
    build(g)
    with pytest.raises(GraphError):
        g.compile()


def test_duplicate_or_reserved_node():
    g = StateGraph()
    g.add_node("a", dict)
    with pytest.raises(GraphError):
        g.add_node("a", dict)
    with pytest.raises(GraphError):
        g.add_node(END, dict)


def approval_graph():
    g = StateGraph(reducers={"messages": operator.add})
    g.add_node("draft", lambda s: {"messages": ["draft: refund 5000 INR"], "amount": 5000})
    g.add_node("execute", lambda s: {"messages": [f"executed refund {s['amount']} approved={s.get('approved')}"]})
    g.add_edge("draft", "execute")
    g.add_edge("execute", END)
    g.set_entry("draft")
    return g


def test_human_in_the_loop_interrupt_and_resume():
    cp = MemoryCheckpointer()
    app = approval_graph().compile(checkpointer=cp, interrupt_before=["execute"])
    state = app.invoke({"messages": []}, thread_id="t1")
    assert state == {"messages": ["draft: refund 5000 INR"], "amount": 5000}
    assert app.next_node("t1") == "execute"

    final = app.resume("t1", update={"approved": True, "messages": ["human: approved"]})
    assert final["messages"] == ["draft: refund 5000 INR", "human: approved", "executed refund 5000 approved=True"]
    assert app.next_node("t1") is None
    with pytest.raises(GraphError):
        app.resume("t1")
    with pytest.raises(GraphError):
        app.resume("never-started")


def test_threads_are_isolated_and_history_is_kept():
    cp = MemoryCheckpointer()
    app = approval_graph().compile(checkpointer=cp, interrupt_before=["execute"])
    app.invoke({"messages": []}, thread_id="a")
    app.invoke({"messages": ["other"]}, thread_id="b")
    app.resume("a")
    assert app.next_node("b") == "execute"
    hist = cp.history("a")
    assert [h["next"] for h in hist] == ["execute", END]
    assert [h["step"] for h in hist] == [1, 2]
    hist[0]["state"]["messages"].append("tamper")
    assert "tamper" not in cp.history("a")[0]["state"]["messages"], "snapshots must be deep copies"


def test_interrupt_requires_checkpointer():
    app = approval_graph().compile(interrupt_before=["execute"])
    with pytest.raises(GraphError):
        app.invoke({"messages": []})
