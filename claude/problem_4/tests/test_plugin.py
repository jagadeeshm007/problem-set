import json
import pathlib
import re

import pytest

P = pathlib.Path(__file__).resolve().parents[1] / "src" / "goprep-coach"


def frontmatter(path):
    """Tiny YAML-frontmatter reader: scalars, booleans, inline [a, b] lists and '- item' lists."""
    text = path.read_text()
    assert text.startswith("---\n"), f"{path.name}: frontmatter must open with --- on line 1"
    head, body = text[4:].split("\n---\n", 1)
    out, key = {}, None
    for line in head.splitlines():
        if re.match(r"^\s+-\s", line) and key:
            out.setdefault(key, [])
            out[key] = (out[key] if isinstance(out[key], list) else []) + [line.split("-", 1)[1].strip()]
            continue
        m = re.match(r"^([A-Za-z][\w-]*):\s*(.*)$", line)
        if m:
            key, v = m.group(1), m.group(2).strip().strip('"').strip("'")
            if v.startswith("[") and v.endswith("]"):
                v = [x.strip().strip('"\'') for x in v[1:-1].split(",") if x.strip()]
            elif v in ("true", "false"):
                v = v == "true"
            out[key] = v
    return out, body


def as_list(v):
    return v if isinstance(v, list) else [x.strip() for x in re.split(r"[,\s]+", v or "") if x.strip()]


def test_manifest():
    m = json.loads((P / ".claude-plugin" / "plugin.json").read_text())
    assert m.get("name") == "goprep-coach"
    assert re.fullmatch(r"\d+\.\d+\.\d+", m.get("version", "")), "semver version"
    assert len(m.get("description", "")) >= 20


def test_hint_skill_auto_invocable_with_progressive_disclosure():
    d = P / "skills" / "hint"
    fm, body = frontmatter(d / "SKILL.md")
    assert fm.get("name") == "hint"
    desc = fm.get("description", "")
    assert len(desc) >= 60 and "hint" in desc.lower(), "the description is what makes Claude pick the skill: say WHEN"
    assert len(desc) + len(fm.get("when_to_use", "")) <= 1536
    assert fm.get("disable-model-invocation") is not True, "hints are safe: let Claude invoke it automatically"
    assert fm.get("argument-hint"), "e.g. [track] [problem-number]"
    assert "$ARGUMENTS" in body or re.search(r"\$\d|\$ARGUMENTS\[\d\]", body)
    assert len(body.splitlines()) < 500
    refs = re.findall(r"\$\{CLAUDE_SKILL_DIR\}/([\w./-]+)", body)
    assert refs, "move the long hint-ladder rules into a supporting file and reference it via ${CLAUDE_SKILL_DIR}/…"
    for r in (x.rstrip(".") for x in refs):
        assert (d / r).is_file(), f"referenced file {r} is missing"
    assert re.search(r"never|don't|do not", body, re.I) and "solution" in body.lower(), "encode the no-solutions rule"


def test_review_skill_is_user_only_and_injects_live_context():
    fm, body = frontmatter(P / "skills" / "review" / "SKILL.md")
    assert fm.get("name") == "review"
    assert fm.get("disable-model-invocation") is True, "it writes REVIEW.md/PROGRESS.md: only a human should trigger it"
    tools = " ".join(as_list(fm.get("allowed-tools")))
    assert "Bash(make test" in tools or "Bash(make" in tools, "pre-approve the test command the review needs"
    assert re.search(r"!`[^`]+`", body), "inject live context with !`command` (e.g. !`git status --short`)"
    assert "REVIEW.md" in body and "PROGRESS.md" in body and "rubric" in body.lower()


def test_reviewer_subagent_is_read_only():
    fm, body = frontmatter(P / "agents" / "go-reviewer.md")
    assert fm.get("name") == "go-reviewer" and ":" not in fm["name"]
    assert len(fm.get("description", "")) >= 40
    tools = as_list(fm.get("tools"))
    assert tools, "list tools explicitly; omitting means it inherits ALL tools"
    assert {"Read", "Grep", "Glob"} <= set(tools)
    assert not {"Edit", "Write", "MultiEdit", "NotebookEdit"} & set(tools), "a reviewer must not modify code"
    assert fm.get("model") in {"sonnet", "opus", "haiku", "fable", "inherit"} or str(fm.get("model", "")).startswith("claude-")
    assert len(body.split()) >= 100, "the body IS the system prompt: give it a role, a procedure and an output format"
    assert re.search(r"output|format|report", body, re.I)


def test_plugin_hooks():
    hj = json.loads((P / "hooks" / "hooks.json").read_text())
    groups = hj["hooks"]["PreToolUse"]
    cmds = [h["command"] for g in groups for h in g["hooks"] if h["type"] == "command"]
    assert any("${CLAUDE_PLUGIN_ROOT}" in c and "guard.py" in c for c in cmds), "plugins reference their files via ${CLAUDE_PLUGIN_ROOT}"
    assert (P / "hooks" / "guard.py").is_file(), "ship your lab 3 guard inside the plugin"


def test_mcp_servers():
    cfg = json.loads((P / ".mcp.json").read_text())
    servers = cfg["mcpServers"]
    assert servers, "register at least one server (e.g. your GenAI problem 10 MCP server over stdio)"
    raw = (P / ".mcp.json").read_text()
    assert not re.search(r"(sk-|ghp_|AKIA|xox[bp]-)[A-Za-z0-9]{8,}", raw), "no literal secrets: use ${VAR}"
    for name, s in servers.items():
        assert re.fullmatch(r"[a-z0-9-]+", name)
        if "url" in s:
            assert s.get("type") in ("http", "sse", "ws"), "an entry with url and no type is an error"
            assert s["url"].startswith("https://") or "localhost" in s["url"] or "127.0.0.1" in s["url"]
            for k, v in s.get("headers", {}).items():
                assert "${" in v, f"header {k} must come from an env var"
        else:
            assert s.get("type", "stdio") == "stdio" and s.get("command")
            assert any("${CLAUDE_PLUGIN_ROOT}" in a or "${" in a for a in s.get("args", []) + [s["command"]]), \
                "reference paths through ${CLAUDE_PLUGIN_ROOT} (or an env var), not your home directory"
        for k, v in s.get("env", {}).items():
            if re.search(r"KEY|TOKEN|SECRET|PASSWORD", k):
                assert v.startswith("${"), f"env {k} must be ${{{k}}}, not a literal"
