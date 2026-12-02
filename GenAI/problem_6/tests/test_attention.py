import pathlib
import sys

import numpy as np
import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import attention as A  # noqa: E402

rng = np.random.default_rng(42)


def test_softmax_stable():
    x = np.array([[1000.0, 1000.0, -np.inf], [1.0, 2.0, 3.0]])
    s = A.softmax(x)
    assert not np.isnan(s).any()
    assert np.allclose(s.sum(axis=-1), 1)
    assert np.allclose(s[0], [0.5, 0.5, 0.0])
    e = np.exp([1.0, 2.0, 3.0])
    assert np.allclose(s[1], e / e.sum())


def test_causal_mask():
    m = A.causal_mask(3)
    assert m.dtype == bool
    assert (m == np.array([[1, 0, 0], [1, 1, 0], [1, 1, 1]], dtype=bool)).all()


def loop_attention(Q, K, V, mask=None):
    d = Q.shape[-1]
    out = np.zeros((Q.shape[0], V.shape[1]))
    for i in range(Q.shape[0]):
        scores = np.array([Q[i] @ K[j] / np.sqrt(d) for j in range(K.shape[0])])
        if mask is not None:
            scores = np.where(mask[i], scores, -np.inf)
        w = np.exp(scores - scores.max())
        w /= w.sum()
        out[i] = w @ V
    return out


def test_attention_matches_loops():
    Q, K, V = rng.normal(size=(4, 8)), rng.normal(size=(6, 8)), rng.normal(size=(6, 5))
    out, w = A.attention(Q, K, V)
    assert out.shape == (4, 5) and w.shape == (4, 6)
    assert np.allclose(out, loop_attention(Q, K, V))
    assert np.allclose(w.sum(-1), 1)


def test_attention_batched_and_masked():
    Q = rng.normal(size=(2, 3, 5, 4))  # (batch, heads, seq, d)
    out, w = A.attention(Q, Q, Q, A.causal_mask(5))
    assert out.shape == (2, 3, 5, 4)
    assert np.allclose(np.triu(w[1, 2], k=1), 0), "no weight on future positions"
    assert np.allclose(out[0, 0], loop_attention(Q[0, 0], Q[0, 0], Q[0, 0], A.causal_mask(5)))


def test_mha_shapes_and_causality():
    mha = A.MultiHeadAttention(d_model=16, n_heads=4, rng=np.random.default_rng(0))
    x = rng.normal(size=(6, 16))
    y = mha.forward(x, causal=True)
    assert y.shape == (6, 16)
    x2 = x.copy()
    x2[4:] += 10.0  # change the future
    y2 = mha.forward(x2, causal=True)
    assert np.allclose(y[:4], y2[:4]), "causal outputs must not depend on later tokens"
    assert not np.allclose(mha.forward(x2, causal=False)[:4], mha.forward(x, causal=False)[:4])
    with pytest.raises(ValueError):
        A.MultiHeadAttention(d_model=10, n_heads=4, rng=np.random.default_rng(0))


def test_mha_single_head_equals_plain_attention():
    mha = A.MultiHeadAttention(d_model=8, n_heads=1, rng=np.random.default_rng(1))
    x = rng.normal(size=(5, 8))
    got = mha.forward(x)
    q, k, vv = x @ mha.Wq, x @ mha.Wk, x @ mha.Wv
    want = A.attention(q, k, vv)[0] @ mha.Wo
    assert np.allclose(got, want)


def test_positions():
    pe = A.sinusoidal_positions(50, 8)
    assert pe.shape == (50, 8)
    assert np.allclose(pe[0], [0, 1, 0, 1, 0, 1, 0, 1])
    assert np.isclose(pe[1, 0], np.sin(1.0)) and np.isclose(pe[1, 1], np.cos(1.0))
    assert np.isclose(pe[3, 2], np.sin(3 / 10000 ** (2 / 8)))


def test_layer_norm():
    x = rng.normal(5, 3, size=(4, 32))
    y = A.layer_norm(x)
    assert np.allclose(y.mean(-1), 0, atol=1e-7)
    assert np.allclose(y.var(-1), 1, atol=1e-3)
