import copy
import io
import json
import pathlib
import subprocess
import sys

import pytest

SRC = pathlib.Path(__file__).resolve().parents[1] / "src"
sys.path.insert(0, str(SRC))
import mcp_server as m  # noqa: E402

META = {"_meta": {m.META_VERSION: m.PROTOCOL_VERSION, m.META_CAPS: {}, m.META_CLIENT: {"name": "pytest", "version": "1"}}}


def req(method, id_=1, **params):
    return {"jsonrpc": "2.0", "id": id_, "method": method, "params": {**copy.deepcopy(META), **params}}


@pytest.fixture
def srv():
    return m.build_demo()


def test_discover(srv):
    r = srv.handle(req("server/discover", "d1"))
    assert r["id"] == "d1" and r["jsonrpc"] == "2.0"
    res = r["result"]
    assert res["resultType"] == "complete"
    assert res["supportedVersions"] == ["2026-07-28"]
    assert res["capabilities"] == {"tools": {}}
    assert res["_meta"][m.META_SERVER] == {"name": "goprep-demo", "version": "1.0.0"}
    assert res["instructions"] == "Toy analytics tools for practice."


def test_meta_required_and_version_checked(srv):
    r = srv.handle({"jsonrpc": "2.0", "id": 2, "method": "tools/list", "params": {}})
    assert r["error"]["code"] == m.INVALID_PARAMS
    bad = req("tools/list", 3)
    bad["params"]["_meta"][m.META_VERSION] = "1900-01-01"
    r = srv.handle(bad)
    assert r["error"]["code"] == -32022
    assert r["error"]["data"] == {"supported": ["2026-07-28"], "requested": "1900-01-01"}


def test_legacy_initialize_rejected_with_versions(srv):
    r = srv.handle({"jsonrpc": "2.0", "id": 0, "method": "initialize", "params": {"protocolVersion": "2025-06-18"}})
    assert r["error"]["code"] == -32022 and "2026-07-28" in r["error"]["data"]["supported"]


def test_invalid_requests(srv):
    assert srv.handle([1, 2])["error"]["code"] == m.INVALID_REQUEST
    r = srv.handle({"jsonrpc": "1.0", "id": 5, "method": "x"})
    assert r["error"]["code"] == m.INVALID_REQUEST and r["id"] == 5
    assert srv.handle({"jsonrpc": "2.0", "method": "notifications/cancelled", "params": {"requestId": 1}}) is None
    assert srv.handle(req("resources/list"))["error"]["code"] == m.METHOD_NOT_FOUND


def test_tools_list_pagination(srv):
    page1 = srv.handle(req("tools/list"))["result"]
    assert [t["name"] for t in page1["tools"]] == ["add", "divide"]
    assert page1["resultType"] == "complete" and "nextCursor" in page1
    add = page1["tools"][0]
    assert add["description"] == "Add two integers."
    assert add["inputSchema"] == {"type": "object", "properties": {"a": {"type": "integer"}, "b": {"type": "integer"}},
                                  "required": ["a", "b"], "additionalProperties": False}
    page2 = srv.handle(req("tools/list", 2, cursor=page1["nextCursor"]))["result"]
    assert [t["name"] for t in page2["tools"]] == ["word_count"]
    assert "nextCursor" not in page2
    assert srv.handle(req("tools/list", 3, cursor="garbage!!"))["error"]["code"] == m.INVALID_PARAMS


def test_tools_call(srv):
    r = srv.handle(req("tools/call", 7, name="add", arguments={"a": 2, "b": 40}))["result"]
    assert r == {"resultType": "complete", "content": [{"type": "text", "text": "42"}], "isError": False,
                 "_meta": {m.META_SERVER: {"name": "goprep-demo", "version": "1.0.0"}}}
    wc = srv.handle(req("tools/call", 8, name="word_count", arguments={"text": "hello mcp world"}))["result"]
    assert wc["structuredContent"] == {"words": 3, "chars": 15}
    assert json.loads(wc["content"][0]["text"]) == {"words": 3, "chars": 15}


def test_tool_errors_are_results_not_protocol_errors(srv):
    for args in [{"a": 1}, {"a": "1", "b": 2}, {"a": 1, "b": 2, "c": 3}, {"a": True, "b": 1}]:
        r = srv.handle(req("tools/call", 9, name="add", arguments=args))
        assert "result" in r and r["result"]["isError"] is True, args
        assert r["result"]["content"][0]["type"] == "text"
    boom = srv.handle(req("tools/call", 10, name="divide", arguments={"a": 1, "b": 0}))["result"]
    assert boom["isError"] is True and "division" in boom["content"][0]["text"].lower()
    unknown = srv.handle(req("tools/call", 11, name="rm_rf", arguments={}))
    assert unknown["error"]["code"] == m.INVALID_PARAMS


def test_serve_loop_in_memory(srv):
    lines = "\n".join([
        json.dumps(req("server/discover", 1)),
        "",
        "{not json",
        json.dumps({"jsonrpc": "2.0", "method": "notifications/cancelled", "params": {}}),
        json.dumps(req("tools/call", 2, name="add", arguments={"a": 1, "b": 1})),
    ]) + "\n"
    out = io.StringIO()
    srv.serve(io.StringIO(lines), out)
    resp = [json.loads(line) for line in out.getvalue().splitlines()]
    assert [r.get("id") for r in resp] == [1, None, 2]
    assert resp[1]["error"]["code"] == m.PARSE_ERROR
    assert all("\n" not in line for line in out.getvalue().splitlines())


def test_end_to_end_subprocess():
    """The real thing: spawn the server and talk to it over stdio like Claude Desktop/Claude Code would."""
    p = subprocess.Popen([sys.executable, "-u", str(SRC / "mcp_server.py")], stdin=subprocess.PIPE,
                         stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
    try:
        msgs = [req("server/discover", 1), req("tools/list", 2), req("tools/call", 3, name="add", arguments={"a": 20, "b": 22})]
        out, err = p.communicate("".join(json.dumps(x) + "\n" for x in msgs), timeout=10)
    finally:
        p.kill()
    resp = {r["id"]: r for r in map(json.loads, out.splitlines())}
    assert resp[1]["result"]["supportedVersions"] == ["2026-07-28"]
    assert len(resp[2]["result"]["tools"]) == 2
    assert resp[3]["result"]["content"][0]["text"] == "42"
    assert p.returncode == 0, "exit cleanly on stdin EOF"
    assert "MCP server" in err, "log to stderr, never stdout"
