import json
import pathlib
import sys

import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import structured as s  # noqa: E402


@pytest.mark.parametrize("text,want", [
    ('{"a": 1}', {"a": 1}),
    ('Sure! Here you go:\n```json\n{"chart": "bar", "events": ["signup"]}\n```\nAnything else?', {"chart": "bar", "events": ["signup"]}),
    ('prefix [1, 2, {"x": "}"}] suffix', [1, 2, {"x": "}"}]),
    ('The answer is {"msg": "use {braces} and \\"quotes\\""} done', {"msg": 'use {braces} and "quotes"'}),
    ('not json {oops} then {"ok": true}', {"ok": True}),
])
def test_extract_json(text, want):
    assert s.extract_json(text) == want


def test_extract_json_none():
    with pytest.raises(ValueError):
        s.extract_json("I cannot help with that.")


SCHEMA = {
    "type": "object",
    "required": ["chart", "events", "limit"],
    "additionalProperties": False,
    "properties": {
        "chart": {"type": "string", "enum": ["bar", "line", "funnel"]},
        "events": {"type": "array", "minItems": 1, "items": {"type": "string", "minLength": 2}},
        "limit": {"type": "integer", "minimum": 1, "maximum": 1000},
        "title": {"type": ["string", "null"]},
        "score": {"type": "number"},
    },
}


def test_validate_ok():
    assert s.validate({"chart": "bar", "events": ["signup"], "limit": 10, "title": None, "score": 3}, SCHEMA) == []


def test_validate_errors():
    errs = s.validate({"chart": "pie", "events": ["ok", "x", 3], "limit": True, "extra": 1}, SCHEMA)
    joined = "\n".join(errs)
    for frag in ["$.chart", "$.events[1]", "$.events[2]", "$.limit", "$.extra"]:
        assert frag in joined, (frag, errs)
    assert len(errs) == 5
    assert any("required" in e or "missing" in e for e in s.validate({}, SCHEMA))
    assert s.validate(5, {"type": "number"}) == []
    assert s.validate(True, {"type": "number"}) != []
    assert s.validate({"limit": 0, "chart": "bar", "events": ["ab"]}, SCHEMA) != []
    assert s.validate({"chart": "bar", "events": [], "limit": 5}, SCHEMA) != []


class ScriptedLLM:
    def __init__(self, replies):
        self.replies, self.calls = list(replies), []

    def __call__(self, messages):
        self.calls.append(json.loads(json.dumps(messages)))
        return self.replies.pop(0)


def test_generate_structured_repairs():
    llm = ScriptedLLM([
        "Here's the chart config: {chart: bar}",                     # not JSON
        '```json\n{"chart": "pie", "events": ["signup"], "limit": 5}\n```',  # invalid enum
        '{"chart": "funnel", "events": ["signup", "purchase"], "limit": 5}',
    ])
    out = s.generate_structured(llm, "funnel from signup to purchase", SCHEMA, max_retries=2)
    assert out == {"chart": "funnel", "events": ["signup", "purchase"], "limit": 5}
    assert len(llm.calls) == 3
    first = llm.calls[0]
    assert first[0]["role"] == "system" and "JSON" in first[0]["content"] and '"funnel"' in first[0]["content"]
    assert first[1] == {"role": "user", "content": "funnel from signup to purchase"}
    third = llm.calls[2]
    assert third[-2]["role"] == "assistant" and "pie" in third[-2]["content"]
    assert third[-1]["role"] == "user" and "$.chart" in third[-1]["content"]


def test_generate_structured_gives_up():
    llm = ScriptedLLM(["nope"] * 5)
    with pytest.raises(s.StructuredOutputError) as ei:
        s.generate_structured(llm, "x", SCHEMA, max_retries=1)
    assert ei.value.attempts == 2 and len(llm.calls) == 2


def test_parse_sse():
    lines = [
        ": keep-alive comment",
        'data: {"a": 1}',
        "",
        "event: message",
        'data: {"multi":',
        'data:  "line"}',
        "",
        "",
        "data:[1,2]",
        "",
        "data: [DONE]",
        "",
        'data: {"after": "done"}',
    ]
    assert list(s.parse_sse(lines)) == [{"a": 1}, {"multi": "line"}, [1, 2]]
    assert list(s.parse_sse(['data: {"x": 1}'])) == [{"x": 1}]  # no trailing blank line


def test_accumulate():
    chunks = [
        {"choices": [{"delta": {"content": "Let me "}}]},
        {"choices": [{"delta": {"content": "check."}}]},
        {"choices": [{"delta": {"tool_calls": [{"index": 1, "id": "call_b", "function": {"name": "get_time", "arguments": ""}}]}}]},
        {"choices": [{"delta": {"tool_calls": [{"index": 0, "id": "call_a", "function": {"name": "get_weather", "arguments": '{"ci'}}]}}]},
        {"choices": [{"delta": {"tool_calls": [{"index": 0, "function": {"arguments": 'ty": "Pune"}'}}]}}]},
        {"choices": [{"delta": {"tool_calls": [{"index": 1, "function": {"arguments": '{"tz": "IST"}'}}]}}]},
        {"choices": [{"delta": {}, "finish_reason": "tool_calls"}]},
    ]
    assert s.accumulate(chunks) == {
        "content": "Let me check.",
        "tool_calls": [
            {"id": "call_a", "name": "get_weather", "arguments": {"city": "Pune"}},
            {"id": "call_b", "name": "get_time", "arguments": {"tz": "IST"}},
        ],
    }
    assert s.accumulate([{"choices": [{"delta": {"content": "hi"}}]}]) == {"content": "hi", "tool_calls": []}
