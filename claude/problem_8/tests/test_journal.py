"""Structure lint for the field journal; Claude grades the thinking ("review claude problem 8")."""
import pathlib
import re

J = pathlib.Path(__file__).resolve().parents[1] / "src" / "JOURNAL.md"
MIN_WORDS = {"Task": 40, "Run A: AI-DLC": 120, "Run B: Claude Code, plan mode + worktree": 100, "Comparison": 30,
             "When I'd use which": 60, "Prompts that worked and failed": 60, "Changes to my setup": 50}


def sections():
    text = re.sub(r"<!--.*?-->", "", J.read_text(), flags=re.S)
    parts = re.split(r"^## (.+)$", text, flags=re.M)
    return {parts[i].strip(): parts[i + 1] for i in range(1, len(parts), 2)}


def test_sections_filled():
    s = sections()
    for name, n in MIN_WORDS.items():
        assert name in s, f"missing section '## {name}'"
        assert len(s[name].split()) >= n, f"'{name}': {len(s[name].split())} words, need {n}"


def test_ai_dlc_vocabulary_and_gates():
    a = sections()["Run A: AI-DLC"].lower()
    terms = [t for t in ["intent", "scope", "stage", "phase", "gate", "inception", "construction", "unit", "bolt", "audit"] if t in a]
    assert len(terms) >= 4, f"describe the run in AI-DLC's own terms (found {terms})"
    assert re.search(r"(approv|reject|gate)", a), "what happened at the approval gates?"


def test_plain_run_used_plan_mode_and_worktree():
    b = sections()["Run B: Claude Code, plan mode + worktree"].lower()
    assert "plan" in b and "worktree" in b


def test_comparison_has_numbers():
    rows = [r for r in sections()["Comparison"].splitlines() if r.strip().startswith("|") and not re.match(r"^\|\s*-", r.strip())]
    data = rows[1:]
    assert len(data) >= 4, "at least 4 metric rows"
    assert sum(bool(re.search(r"\d", r)) for r in data) >= 4, "measure, don't guess: put numbers in the rows"
