import json
import pathlib
import sys

import numpy as np
import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import evals as ev  # noqa: E402


def test_cohen_kappa():
    # textbook 2×2: yes/yes 20, yes/no 5, no/yes 10, no/no 15 → p_o 0.7, p_e 0.5, κ 0.4
    a = ["y"] * 25 + ["n"] * 25
    b = ["y"] * 20 + ["n"] * 5 + ["y"] * 10 + ["n"] * 15
    assert ev.cohen_kappa(a, b) == pytest.approx(0.4)
    assert ev.cohen_kappa(["pass", "fail", "pass"], ["pass", "fail", "pass"]) == pytest.approx(1.0)
    assert ev.cohen_kappa(["x"] * 5, ["x"] * 5) == 1.0
    # 3 classes; raters systematically disagree → negative kappa
    assert ev.cohen_kappa([0, 1, 2, 0, 1, 2], [1, 2, 0, 1, 2, 0]) < 0
    with pytest.raises(ValueError):
        ev.cohen_kappa([1, 2], [1])


def test_bootstrap_ci():
    rng = np.random.default_rng(3)
    small = rng.binomial(1, 0.7, 50).astype(float)
    big = rng.binomial(1, 0.7, 2000).astype(float)
    lo, hi = ev.bootstrap_ci(small, seed=1)
    assert lo < small.mean() < hi
    assert (lo, hi) == ev.bootstrap_ci(small, seed=1), "must be reproducible for a fixed seed"
    blo, bhi = ev.bootstrap_ci(big, seed=1)
    assert (bhi - blo) < (hi - lo) / 3, "the CI must shrink with more data"
    assert 0.15 < hi - lo < 0.35, "50 binary examples have a wide CI: that's the lesson"


def test_regression_gate():
    rng = np.random.default_rng(7)
    base = rng.uniform(0.3, 1.0, 300)
    e = rng.normal(0, 0.05, 300)
    noise = base + (e - e.mean())  # pure noise, zero net change
    r = ev.regression_gate(base, noise, seed=1)
    assert r.passed and abs(r.delta) < 0.02 and r.ci[0] < 0 < r.ci[1], r
    big_drop = base - 0.1
    r = ev.regression_gate(base, big_drop, seed=1)
    assert not r.passed and r.delta == pytest.approx(-0.1) and r.reason
    # a small but CONSISTENT drop: within max_drop, yet clearly real; only a paired test catches it
    subtle = base - 0.01 + rng.normal(0, 0.002, 300)
    r = ev.regression_gate(base, subtle, seed=1)
    assert not r.passed and r.ci[1] < 0, r
    with pytest.raises(ValueError):
        ev.regression_gate([1.0, 0.5], [1.0])


CHUNKS = {
    "c1": "Kafka consumer groups rebalance when a member joins or leaves. Offsets are committed to __consumer_offsets.",
    "c2": "The KV cache stores keys and values for past tokens so decoding is O(n) per step.",
    "c3": "Raft elects a leader using randomized election timeouts.",
}


def fake_llm(prompt):
    if "c1" in prompt and CHUNKS["c1"] in prompt:
        return json.dumps([
            {"question": "Where are Kafka consumer offsets committed?", "answer": "__consumer_offsets"},
            {"question": "Where are the Kafka consumer offsets committed?", "answer": "__consumer_offsets"},  # near-dup
            {"question": "When do consumer groups rebalance?", "answer": "when a member joins or leaves"},
            {"question": "What is Kafka's default retention?", "answer": "7 days"},  # not grounded
        ])
    if "c2" in prompt:
        return "Sure! Here are some questions: ..."  # not JSON
    if "c3" in prompt:
        return json.dumps([
            {"question": "Does Raft use randomized election timeouts?", "answer": "randomized election timeouts"},  # leak
            {"question": "How does Raft avoid split votes when electing a leader?", "answer": "randomized election timeouts"},
            {"q": "wrong shape"},
        ])
    raise AssertionError("prompt must include the chunk id and text")


def test_generate_questions():
    items = ev.generate_questions(CHUNKS, fake_llm, n_per_chunk=4)
    assert [(i.chunk_id, i.answer) for i in items] == [
        ("c1", "__consumer_offsets"),
        ("c1", "when a member joins or leaves"),
        ("c3", "randomized election timeouts"),
    ]
    assert items[2].question.startswith("How does Raft")


def test_pairwise_judge_handles_position_bias():
    items = [(f"q{i}", f"base{i}", f"cand{i}") for i in range(10)]

    def always_first(q, x, y):
        return "A"

    r = ev.pairwise_judge(always_first, items)
    assert r == {"candidate_win_rate": 0.5, "consistency": 0.0}

    def prefers_candidate(q, x, y):
        return "A" if x.startswith("cand") else "B"

    assert ev.pairwise_judge(prefers_candidate, items) == {"candidate_win_rate": 1.0, "consistency": 1.0}

    def mixed(q, x, y):  # honest on even questions, biased to the first slot on odd ones
        i = int(q[1:])
        return ("A" if x.startswith("base") else "B") if i % 2 == 0 else "A"

    assert ev.pairwise_judge(mixed, items) == {"candidate_win_rate": 0.25, "consistency": 0.5}
