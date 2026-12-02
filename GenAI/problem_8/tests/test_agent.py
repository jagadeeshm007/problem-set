import json
import pathlib
import sys
from typing import Literal, Optional

import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import agent as ag  # noqa: E402


@ag.tool
def get_weather(city: str, unit: Literal["c", "f"] = "c") -> dict:
    """Get the current weather for a city.

    Args:
        city: The city name, e.g. Hyderabad.
        unit: Temperature unit.
    """
    return {"city": city, "temp": 31 if unit == "c" else 88, "unit": unit}


@ag.tool
def count_events(events: list[str], days: int, dedupe: bool = False, segment: Optional[str] = None) -> int:
    """Count analytics events over the last N days."""
    if days > 365:
        raise ValueError("days must be <= 365")
    return len(set(events) if dedupe else events) * days


@ag.tool
def ratio(a: float, b: float) -> float:
    """Divide a by b."""
    return a / b


def registry():
    r = ag.Registry()
    for f in (get_weather, count_events, ratio):
        r.register(f)
    return r


def test_schema_generation():
    assert get_weather.schema == {
        "name": "get_weather",
        "description": "Get the current weather for a city.",
        "parameters": {
            "type": "object",
            "properties": {
                "city": {"type": "string", "description": "The city name, e.g. Hyderabad."},
                "unit": {"type": "string", "enum": ["c", "f"], "description": "Temperature unit."},
            },
            "required": ["city"],
            "additionalProperties": False,
        },
    }
    p = count_events.schema["parameters"]
    assert p["properties"]["events"] == {"type": "array", "items": {"type": "string"}}
    assert p["properties"]["days"] == {"type": "integer"}
    assert p["properties"]["dedupe"] == {"type": "boolean"}
    assert p["properties"]["segment"] == {"type": "string"}
    assert p["required"] == ["events", "days"]
    assert ratio.schema["parameters"]["properties"]["a"] == {"type": "number"}
    assert get_weather("Pune")["city"] == "Pune", "the decorator must keep the function callable"


def test_registry():
    r = registry()
    assert [s["name"] for s in r.schemas()] == ["count_events", "get_weather", "ratio"]
    assert json.loads(r.call("get_weather", {"city": "Hyderabad"})) == {"city": "Hyderabad", "temp": 31, "unit": "c"}
    assert r.call("count_events", '{"events": ["a", "a", "b"], "days": 2, "dedupe": true}') == "4"
    assert r.call("ratio", {"a": 1, "b": 4}) == "0.25"  # an int is acceptable for a number
    for name, args in [("nope", {}), ("get_weather", {}), ("get_weather", {"city": "x", "zip": 1}),
                       ("count_events", {"events": ["a"], "days": True}), ("get_weather", "{bad json"),
                       ("count_events", {"events": "a", "days": 1})]:
        with pytest.raises(ag.ToolError):
            r.call(name, args)
    with pytest.raises(ag.ToolError):
        r.register(lambda x: x)


class ScriptedLLM:
    def __init__(self, replies):
        self.replies, self.seen = list(replies), []

    def __call__(self, messages, tools):
        self.seen.append((json.loads(json.dumps(messages)), tools))
        return self.replies.pop(0)


def call(id_, name, **args):
    return {"id": id_, "name": name, "arguments": args}


def test_agent_parallel_tools_then_answer():
    llm = ScriptedLLM([
        {"content": None, "tool_calls": [call("c1", "get_weather", city="Hyderabad"), call("c2", "get_weather", city="Pune", unit="f")]},
        {"content": "Hyderabad is 31C, Pune is 88F.", "tool_calls": []},
    ])
    res = ag.run_agent(llm, registry(), "weather in hyd and pune?")
    assert res.answer == "Hyderabad is 31C, Pune is 88F." and res.stopped is None and res.steps == 2
    assert [m["role"] for m in res.messages] == ["system", "user", "assistant", "tool", "tool", "assistant"]
    assert res.messages[3]["tool_call_id"] == "c1" and json.loads(res.messages[4]["content"])["unit"] == "f"
    assert res.tool_calls == [("get_weather", {"city": "Hyderabad"}), ("get_weather", {"city": "Pune", "unit": "f"})]
    assert [t["name"] for t in llm.seen[0][1]] == ["count_events", "get_weather", "ratio"]


def test_agent_feeds_errors_back():
    llm = ScriptedLLM([
        {"content": None, "tool_calls": [call("c1", "count_events", events=["signup"], days=999)]},
        {"content": None, "tool_calls": [call("c2", "ratio", a=1, b=0)]},
        {"content": None, "tool_calls": [{"id": "c3", "name": "count_events", "arguments": '{"events": ["signup"], "days": 30}'}]},
        {"content": "30 signups.", "tool_calls": []},
    ])
    res = ag.run_agent(llm, registry(), "signups last 30 days")
    tool_msgs = [m for m in res.messages if m["role"] == "tool"]
    assert tool_msgs[0]["content"].startswith("error:") and "365" in tool_msgs[0]["content"]
    assert tool_msgs[1]["content"].startswith("error:")
    assert tool_msgs[2]["content"] == "30"
    assert res.answer == "30 signups."


def test_agent_loop_detection():
    same = {"content": None, "tool_calls": [call("x", "get_weather", city="Pune")]}
    llm = ScriptedLLM([same, same, same, same])
    res = ag.run_agent(llm, registry(), "loop", max_steps=10)
    assert res.stopped == "loop" and res.answer is None
    assert len(res.tool_calls) == 2, "the 3rd identical call must not execute"


def test_agent_max_steps():
    llm = ScriptedLLM([{"content": None, "tool_calls": [call(str(i), "count_events", events=["a"], days=i + 1)]} for i in range(10)])
    res = ag.run_agent(llm, registry(), "go", max_steps=3)
    assert res.stopped == "max_steps" and res.steps == 3 and res.answer is None
