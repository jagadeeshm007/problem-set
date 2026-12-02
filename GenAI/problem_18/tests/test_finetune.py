import pathlib
import sys

import numpy as np
import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import finetune as ft  # noqa: E402


def numeric_grad(f, x, eps=1e-6):
    g = np.zeros_like(x)
    it = np.nditer(x, flags=["multi_index"])
    for _ in it:
        i = it.multi_index
        old = x[i]
        x[i] = old + eps
        hi = f()
        x[i] = old - eps
        lo = f()
        x[i] = old
        g[i] = (hi - lo) / (2 * eps)
    return g


def test_lora_shapes_init_and_params():
    rng = np.random.default_rng(0)
    W = rng.normal(0, 0.1, (64, 128))
    layer = ft.LoRALinear(W.copy(), r=4, alpha=8, rng=rng)
    x = rng.normal(size=(5, 128))
    assert np.allclose(layer.forward(x), x @ W.T), "B starts at zero, so the adapter must be a no-op at init"
    assert layer.trainable_params() == 4 * (64 + 128)
    assert layer.trainable_params() / W.size < 0.1


def test_lora_backward_matches_finite_differences():
    rng = np.random.default_rng(1)
    layer = ft.LoRALinear(rng.normal(size=(5, 7)), r=2, alpha=4, rng=rng)
    layer.B = rng.normal(size=layer.B.shape)  # non-zero so both gradients are informative
    x, target = rng.normal(size=(3, 7)), rng.normal(size=(3, 5))

    def loss():
        return float(np.sum((layer.forward(x) - target) ** 2))

    dA, dB = layer.backward(x, 2 * (layer.forward(x) - target))
    assert np.allclose(dA, numeric_grad(loss, layer.A), atol=1e-5)
    assert np.allclose(dB, numeric_grad(loss, layer.B), atol=1e-5)


def test_lora_learns_a_low_rank_update_without_touching_W():
    rng = np.random.default_rng(0)
    W = rng.normal(0, 0.1, (64, 128))
    delta = rng.normal(0, 0.1, (64, 4)) @ rng.normal(0, 0.1, (4, 128))  # the "task" is a rank-4 change
    X = rng.normal(size=(512, 128))
    Y = X @ (W + delta).T
    layer = ft.LoRALinear(W.copy(), r=4, alpha=8, rng=np.random.default_rng(1))
    losses = ft.train_lora(layer, X, Y, lr=2.0, steps=300)
    assert len(losses) == 300 and losses[-1] < 0.01 * losses[0]
    assert np.array_equal(layer.W, W), "W must stay frozen"
    assert np.allclose(X[:10] @ layer.merged().T, layer.forward(X[:10]))
    assert np.allclose(layer.merged(), W + delta, atol=0.02)


def test_info_nce_value_and_gradients():
    rng = np.random.default_rng(2)
    q, d = rng.normal(size=(4, 3)), rng.normal(size=(4, 3))
    loss, gq, gd = ft.info_nce(q, d, 0.7)
    logits = q @ d.T / 0.7
    ref = -np.mean(np.diag(logits) - np.log(np.exp(logits).sum(axis=1)))
    assert loss == pytest.approx(ref)
    assert np.allclose(gq, numeric_grad(lambda: ft.info_nce(q, d, 0.7)[0], q), atol=1e-6)
    assert np.allclose(gd, numeric_grad(lambda: ft.info_nce(q, d, 0.7)[0], d), atol=1e-6)
    big = ft.info_nce(q * 1e3, d * 1e3, 0.05)[0]
    assert np.isfinite(big), "use a numerically stable softmax (subtract the row max)"
    assert ft.info_nce(np.eye(3) * 10, np.eye(3) * 10, 1.0)[0] < 1e-6


def test_contrastive_finetune_improves_held_out_retrieval():
    rng = np.random.default_rng(0)
    meaning = rng.normal(size=(1200, 16))

    def embed(m):  # weak signal + strong nuisance dims (formatting, language noise) that differ per text
        return np.hstack([0.5 * m, rng.normal(0, 1.5, (len(m), 24))])

    Q, D = embed(meaning), embed(meaning)
    train, test = slice(0, 1000), slice(1000, 1200)
    before = ft.recall_at_1(Q[test], D[test])
    P = ft.train_projection(Q[train], D[train], steps=60, lr=0.1, temperature=0.5)
    after = ft.recall_at_1(Q[test] @ P, D[test] @ P)
    assert P.shape == (40, 40)
    assert before < 0.1 and after > 0.75, f"recall@1 on held-out pairs: {before:.2f} → {after:.2f}"
    assert ft.recall_at_1(np.eye(5), np.eye(5)) == 1.0 and ft.recall_at_1(np.eye(3), np.eye(3)[::-1]) == pytest.approx(1 / 3)
