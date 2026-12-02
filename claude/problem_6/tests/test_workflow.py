import json
import pathlib
import shutil
import subprocess

import pytest

HERE = pathlib.Path(__file__).parent
SCRIPT = HERE.parent / "src" / "review-track.js"
pytestmark = pytest.mark.skipif(shutil.which("node") is None, reason="needs node (the react track installs it)")

FILES = ["src/lru.go", "src/cache.go", "src/main.go", "src/a.go", "src/util/strings.go"]


def run(files, fail=""):
    p = subprocess.run(["node", str(HERE / "run_workflow.mjs"), str(SCRIPT), json.dumps({"track": "goLang", "files": files}), fail],
                       capture_output=True, text=True, timeout=30)
    assert p.returncode == 0, p.stderr
    out = json.loads(p.stdout.strip().splitlines()[-1])
    assert "error" not in out or out["error"] is None, out.get("error")
    return out


def expected_issues(files):
    return sum(len(f) % 3 for f in files)


def test_meta_literal():
    out = run(FILES)
    meta = out["meta"]
    assert meta["name"] == "review-track" and len(meta["description"]) >= 20
    assert [p["title"] for p in meta["phases"]] == ["Review", "Summarize"]


def test_fan_out_then_summarize():
    out = run(FILES)
    reviews = [c for c in out["calls"] if (c["label"] or "").startswith("review:")]
    assert sorted(c["label"] for c in reviews) == sorted(f"review:{f}" for f in FILES), "one reviewer per file, labelled review:<file>"
    assert all(c["phase"] == "Review" and c["schema"] and "issues" in json.dumps(c["schema"]) for c in reviews)
    assert all(f in c["prompt"] for c, f in ((c, c["label"][7:]) for c in reviews)), "tell each reviewer which file"
    assert out["peak"] > 1, "reviews must run concurrently (pipeline/parallel), not one after another"
    summary = [c for c in out["calls"] if c["label"] == "summary"]
    assert len(summary) == 1 and summary[0]["phase"] == "Summarize"
    assert "markdown" in json.dumps(summary[0]["schema"])
    for f in FILES:
        if len(f) % 3:
            assert f in summary[0]["prompt"], "the summarizer needs the findings (file names + issues) in its prompt"
    r = out["result"]
    assert r["issues"] == expected_issues(FILES) and r["report"].startswith("# Report") and r["failed"] == []


def test_failed_reviews_are_reported_not_fatal():
    out = run(FILES, fail="src/cache.go")
    r = out["result"]
    assert r["failed"] == ["src/cache.go"]
    assert r["issues"] == expected_issues([f for f in FILES if f != "src/cache.go"])


def test_clean_run_skips_the_summarizer():
    clean = ["abc.go", "lib/abcde.go"]  # lengths divisible by 3 → no issues in the mock
    out = run(clean)
    assert not [c for c in out["calls"] if c["label"] == "summary"], "don't pay for a summary of nothing"
    assert out["result"] == {"issues": 0, "report": "clean", "failed": []}
