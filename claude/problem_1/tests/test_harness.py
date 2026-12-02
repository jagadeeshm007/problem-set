import pathlib
import sys

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import harness as h  # noqa: E402
from harness import ModelTurn, ToolCall  # noqa: E402


class Script:
    """A fake model that plays back turns and records what it was shown."""

    def __init__(self, *turns):
        self.turns = list(turns)
        self.seen = []

    def __call__(self, system, messages):
        self.seen.append((system, [dict(m) for m in messages]))
        return self.turns.pop(0) if self.turns else ModelTurn("done")


def tool_results(msg):
    return [b for b in msg["content"] if b["type"] == "tool_result"]


def test_simple_answer_no_tools():
    m = Script(ModelTurn("Paris."))
    r = h.run_agent(m, {}, "Capital of France?", system="be brief")
    assert r.final_text == "Paris." and r.stop_reason == "end_turn" and r.turns == 1
    assert m.seen[0][0] == "be brief"
    assert r.messages == [{"role": "user", "content": "Capital of France?"},
                          {"role": "assistant", "content": [{"type": "text", "text": "Paris."}]}]


def test_parallel_tool_calls_and_result_order():
    m = Script(
        ModelTurn("Reading both.", [ToolCall("t1", "read", {"path": "a.go"}), ToolCall("t2", "read", {"path": "b.go"})]),
        ModelTurn("Both files define main."),
    )
    r = h.run_agent(m, {"read": lambda i: f"package main // {i['path']}"}, "compare a.go and b.go")
    assistant, results = r.messages[1], r.messages[2]
    assert [b["type"] for b in assistant["content"]] == ["text", "tool_use", "tool_use"]
    assert assistant["content"][1] == {"type": "tool_use", "id": "t1", "name": "read", "input": {"path": "a.go"}}
    assert results["role"] == "user"
    assert [(b["tool_use_id"], b["content"], b["is_error"]) for b in tool_results(results)] == [
        ("t1", "package main // a.go", False), ("t2", "package main // b.go", False)]
    assert r.turns == 2 and r.final_text == "Both files define main."


def test_errors_are_observations():
    def boom(_):
        raise RuntimeError("disk full")

    m = Script(ModelTurn("", [ToolCall("a", "nope", {}), ToolCall("b", "write", {"path": "x"})]), ModelTurn("Sorry."))
    r = h.run_agent(m, {"write": boom}, "write x")
    res = tool_results(r.messages[2])
    assert res[0]["is_error"] and "Unknown tool: nope" in res[0]["content"]
    assert res[1]["is_error"] and "disk full" in res[1]["content"]
    assert r.messages[1]["content"][0]["type"] == "tool_use", "no empty text block when the model said nothing"


def test_permissions_allow_ask_deny():
    ran = []
    tools = {n: (lambda n: lambda i: ran.append(n) or "ok")(n) for n in ["read", "edit", "bash"]}
    policy = {"read": "allow", "edit": "ask", "bash": "deny"}
    asked = []
    m = Script(ModelTurn("", [ToolCall("1", "read", {}), ToolCall("2", "edit", {"f": 1}), ToolCall("3", "bash", {"cmd": "rm -rf /"})]))
    r = h.run_agent(m, tools, "go", permission=lambda n, i: policy[n], ask_user=lambda n, i: asked.append((n, i)) or False)
    res = tool_results(r.messages[2])
    assert ran == ["read"] and asked == [("edit", {"f": 1})]
    assert [x["is_error"] for x in res] == [False, True, True]
    assert all("Permission denied" in x["content"] for x in res[1:])
    m2 = Script(ModelTurn("", [ToolCall("1", "edit", {})]))
    h.run_agent(m2, tools, "go", permission=lambda n, i: "ask", ask_user=lambda n, i: True)
    assert ran[-1] == "edit"


def test_truncation():
    m = Script(ModelTurn("", [ToolCall("1", "cat", {})]))
    r = h.run_agent(m, {"cat": lambda i: "x" * 5000}, "cat big", max_tool_output=100)
    c = tool_results(r.messages[2])[0]["content"]
    assert c == "x" * 100 + "\n…[truncated 4900 chars]"


def test_max_turns():
    m = Script(*[ModelTurn("again", [ToolCall(str(i), "ls", {"n": i})]) for i in range(10)])
    r = h.run_agent(m, {"ls": lambda i: "."}, "loop", max_turns=3)
    assert r.stop_reason == "max_turns" and r.turns == 3 and r.final_text == "again"


def test_loop_guard():
    calls = []
    m = Script(*[ModelTurn("", [ToolCall(f"c{i}", "test", {"pkg": "./..."})]) for i in range(4)], ModelTurn("giving up"))
    r = h.run_agent(m, {"test": lambda i: calls.append(1) or "FAIL"}, "fix tests")
    assert len(calls) == 2, "the 3rd and later identical calls must not run"
    third = tool_results(r.messages[6])[0]
    assert third["is_error"] and "Repeated identical call" in third["content"]


def test_compaction():
    summaries = []

    def compact(messages):
        summaries.append(len(messages))
        return "read 3 files; bug is in parser.go line 42"

    turns = [ModelTurn(f"step {i}", [ToolCall(f"t{i}", "read", {"i": i})]) for i in range(4)] + [ModelTurn("fixed")]
    m = Script(*turns)
    r = h.run_agent(m, {"read": lambda i: "y" * 400}, "fix the parser", context_budget=250, compact=compact)
    assert r.compactions >= 1 and summaries
    after = next(msgs for _, msgs in m.seen if "<summary_of_previous_work>" in str(msgs[0]["content"]))
    assert after[0]["role"] == "user" and after[0]["content"].startswith("fix the parser\n\n<summary_of_previous_work>\n")
    assert "parser.go line 42" in after[0]["content"]
    assert r.final_text == "fixed" and r.stop_reason == "end_turn"
