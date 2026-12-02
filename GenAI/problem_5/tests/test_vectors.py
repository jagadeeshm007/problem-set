import pathlib
import subprocess
import sys

import numpy as np
import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import vectors as v  # noqa: E402


def test_normalize():
    X = np.array([[3.0, 4.0], [0.0, 0.0], [1.0, 0.0]])
    N = v.normalize(X)
    assert np.allclose(N, [[0.6, 0.8], [0, 0], [1, 0]])
    assert not np.isnan(N).any()
    assert np.allclose(v.normalize(np.array([0.0, 2.0])), [0, 1])


def test_cosine_topk_matches_bruteforce():
    rng = np.random.default_rng(1)
    X, q = rng.normal(size=(500, 32)), rng.normal(size=32)
    idx, scores = v.cosine_topk(q, X, 7)
    sims = v.normalize(X) @ v.normalize(q)
    assert list(idx) == list(np.argsort(-sims)[:7])
    assert np.allclose(scores, np.sort(sims)[::-1][:7])
    idx_all, _ = v.cosine_topk(q, X[:3], 10)
    assert len(idx_all) == 3


def test_hashing_embedder_deterministic_and_semantic():
    e = v.HashingEmbedder(dim=512)
    a = e.embed(["payment gateway timeout error", "payments gateway timed out", "user signed up for newsletter"])
    assert a.shape == (3, 512)
    assert np.allclose(np.linalg.norm(a, axis=1), 1)
    assert a[0] @ a[1] > a[0] @ a[2] + 0.2, "texts sharing words/trigrams must be closer"
    # stable across processes (Python's hash() is salted per process!)
    code = ("import sys; sys.path.insert(0, %r); import vectors; "
            "print(vectors.HashingEmbedder(64).embed(['hello world'])[0][:8].round(6).tolist())") % str(
        pathlib.Path(v.__file__).parent)
    runs = {subprocess.run([sys.executable, "-c", code], capture_output=True, text=True, check=True).stdout for _ in range(2)}
    assert len(runs) == 1


def clustered(n=3000, d=64, clusters=30, seed=7):
    rng = np.random.default_rng(seed)
    centers = rng.normal(size=(clusters, d))
    labels = rng.integers(clusters, size=n)
    return centers[labels] + 0.25 * rng.normal(size=(n, d)), centers


def test_lsh_recall():
    X, centers = clustered()
    idx = v.LSHIndex(dim=64, n_planes=10, n_tables=12, seed=3)
    idx.add(X[:1500])
    idx.add(X[1500:])  # ids continue
    rng = np.random.default_rng(0)
    recalls = []
    for c in centers[:15]:
        q = c + 0.1 * rng.normal(size=64)
        exact, _ = v.cosine_topk(q, X, 10)
        approx = idx.query(q, 10)
        assert len(approx) <= 10
        recalls.append(len(set(exact) & set(approx)) / 10)
    assert np.mean(recalls) >= 0.8, f"recall@10 = {np.mean(recalls):.2f}"


def test_rrf():
    fused = v.rrf([["a", "b", "c"], ["c", "a", "d"]], k=60)
    scores = dict(fused)
    assert scores["a"] == pytest.approx(1 / 61 + 1 / 62)
    assert scores["d"] == pytest.approx(1 / 63)
    assert [d for d, _ in fused] == ["a", "c", "b", "d"]


def test_mmr_diversifies():
    X = np.array([[1.0, 0.0], [0.99, 0.01], [0.7, 0.7], [0.0, 1.0]])
    q = np.array([1.0, 0.0])
    assert v.mmr(q, X, 2, lambda_=1.0) == [0, 1]  # pure relevance: two near-duplicates
    assert v.mmr(q, X, 2, lambda_=0.3) == [0, 3]  # diversity: the duplicate is penalized
    assert len(v.mmr(q, X, 10)) == 4
