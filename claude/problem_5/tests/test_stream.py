import json
import pathlib
import sys

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import stream  # noqa: E402

FIX = pathlib.Path(__file__).parent / "fixtures"


def lines(name):
    return (FIX / name).read_text().splitlines()


def test_summarize_full_run():
    s = stream.summarize_stream(lines("run_ok.jsonl"))
    assert s == {
        "session_id": "sess-42", "model": "claude-sonnet-5-5", "failed_mcp_servers": ["jira"],
        "tools_used": ["Bash", "Agent", "Bash", "Edit"], "subagent_tools": ["Grep"],
        "failed_tools": ["Bash", "Bash"], "permission_denials": ["Bash"], "api_retries": 1,
        "final_text": "Fixed the off-by-one in lru.go; tests pass.", "is_error": False,
        "cost_usd": 0.0831, "num_turns": 5,
    }


def test_summarize_run_that_died_before_a_result():
    s = stream.summarize_stream(lines("run_crashed.jsonl"))
    assert s["is_error"] is True and s["final_text"] is None and s["cost_usd"] == 0.0 and s["num_turns"] == 0
    assert s["tools_used"] == ["Bash"] and s["failed_tools"] == ["Bash"]


def test_summarize_accepts_any_iterable_and_garbage():
    assert stream.summarize_stream(iter(["", "not json", "[1,2]", "42"]))["is_error"] is True


def test_build_ci_command():
    schema = {"type": "object", "properties": {"verdict": {"enum": ["pass", "fail"]}}, "required": ["verdict"]}
    prompt = "Review the diff; don't trust \"$USER\" input"
    argv = stream.build_ci_command(prompt, allowed_tools=["Read", "Grep", "Bash(go test *)"], max_budget_usd=0.5, json_schema=schema)
    assert argv[:3] == ["claude", "-p", prompt]

    def val(flag):
        assert flag in argv, flag
        return argv[argv.index(flag) + 1]

    assert val("--output-format") == "stream-json" and "--verbose" in argv
    assert val("--permission-mode") == "dontAsk"
    assert val("--allowedTools") == "Read,Grep,Bash(go test *)"
    assert float(val("--max-budget-usd")) == 0.5
    assert json.loads(val("--json-schema")) == schema
    assert "--dangerously-skip-permissions" not in argv
    no_schema = stream.build_ci_command("x", allowed_tools=["Read"], max_budget_usd=1)
    assert "--json-schema" not in no_schema
