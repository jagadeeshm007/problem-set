"""Structure lint for the rewritten prompts. It checks the techniques are PRESENT; Claude grades whether they're GOOD
("review claude problem 7"). Techniques: platform.claude.com → Prompt engineering → Prompting best practices."""
import pathlib
import re

import pytest

P = pathlib.Path(__file__).resolve().parents[1] / "src" / "prompts"
FILES = ["code_review_system.md", "extract_call.md", "long_doc_qa.md", "CLAUDE.md"]


def read(name):
    return re.sub(r"<!--.*?-->", "", (P / name).read_text(), flags=re.S).strip()


def tags(text):
    return set(re.findall(r"<([a-z_]+)(?:\s[^>]*)?>", text)) & set(re.findall(r"</([a-z_]+)>", text))


@pytest.mark.parametrize("name", FILES)
def test_no_shouting_and_not_empty(name):
    t = read(name)
    assert len(t.split()) >= 60, "too short to be a real prompt"
    shouts = re.findall(r"\b(CRITICAL|IMPORTANT|MUST|NEVER|ALWAYS)\b|!!+", t)
    assert len(shouts) <= 1, f"aggressive emphasis overtriggers current models; explain WHY instead ({shouts})"
    assert "as an ai" not in t.lower()


def test_code_review_system_prompt():
    t = read("code_review_system.md")
    assert re.search(r"\byou are\b", t, re.I), "give Claude a role"
    assert len(tags(t)) >= 3, "structure the prompt with XML tags (context, checks, output format, examples…)"
    assert re.search(r"severity", t, re.I) and re.search(r"\bline\b", t, re.I)
    assert "example" in tags(t) or "examples" in tags(t), "show one well-formed finding"
    assert re.search(r"(not sure|uncertain|unsure|confidence)", t, re.I), "tell it what to do when it isn't sure"
    assert re.search(r"(why|because|so that)", t, re.I), "add context: why the review exists and who reads it"


def test_extraction_prompt():
    t = read("extract_call.md")
    assert re.search(r"<transcript>\s*\{\{transcript\}\}\s*</transcript>", t), "wrap the variable input in its own tag"
    assert len(re.findall(r"<example>", t)) >= 2, "3–5 diverse examples is the guidance; at least 2 here"
    for key in ["verdict", "evidence"]:
        assert f'"{key}"' in t, f"specify the output JSON shape including {key!r}"
    assert re.search(r"(quote|verbatim)", t, re.I), "ground the verdict in quoted evidence"
    assert re.search(r"(not_found|null|insufficient|cannot determine)", t, re.I), "say what to output when evidence is missing"
    assert t.index("{{transcript}}") < t.rindex("JSON"), "put the data first, the output instruction after it"


def test_long_document_prompt():
    t = read("long_doc_qa.md")
    assert "{{documents}}" in t and "{{question}}" in t
    assert re.search(r"<document\s+index=", t) or "<documents>" in t, "wrap each document with index + source metadata"
    assert t.index("{{documents}}") < t.index("{{question}}"), "long data at the top, the query at the end"
    assert t.index("{{question}}") > len(t) * 0.6, "the question belongs near the end"
    assert "quotes" in tags(t) or "<quotes>" in t, "ask for relevant quotes first"
    assert "answer" in tags(t) or "<answer>" in t


def test_claude_md():
    t = read("CLAUDE.md")
    assert len(t.splitlines()) < 200, "CLAUDE.md loads into EVERY session: keep it under 200 lines"
    assert "hunter2" not in t and not re.search(r"password\s*[:=]\s*\S+", t, re.I), "never put secrets in CLAUDE.md"
    assert re.search(r"```", t) and re.search(r"(make|go) test", t), "give exact commands in code blocks"
    heads = [h.lower() for h in re.findall(r"^#+\s*(.+)$", t, re.M)]
    for need in ["command", "architecture", "convention", "verif"]:
        assert any(need in h for h in heads), f"add a section about {need}"
    assert re.search(r"(before|after) (you )?(commit|finish|claim|say)", t, re.I), "define 'done': how to verify before claiming success"
