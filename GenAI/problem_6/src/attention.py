"""The core of a transformer, from scratch in numpy: stable softmax, scaled dot-product attention,
causal masking, multi-head attention, sinusoidal positions, layer norm."""

from __future__ import annotations

import numpy as np


def softmax(x: np.ndarray, axis: int = -1) -> np.ndarray:
    """Numerically stable softmax (subtract the max). Must not overflow for inputs like 1000.
    Positions that are -inf get probability 0."""
    # TODO: implement
    return x


def causal_mask(n: int) -> np.ndarray:
    """Boolean (n, n) mask: True where attention is ALLOWED (position i may look at j <= i)."""
    # TODO: implement
    return np.ones((n, n), dtype=bool)


def attention(Q: np.ndarray, K: np.ndarray, V: np.ndarray, mask: np.ndarray | None = None) -> tuple[np.ndarray, np.ndarray]:
    """Scaled dot-product attention: softmax(Q K^T / sqrt(d_k)) V.
    Q: (..., n_q, d_k), K: (..., n_k, d_k), V: (..., n_k, d_v); mask broadcastable to (..., n_q, n_k), True = keep.
    Returns (output (..., n_q, d_v), weights (..., n_q, n_k))."""
    # TODO: implement
    return Q, Q


class MultiHeadAttention:
    """Self-attention with n_heads heads. Weights Wq, Wk, Wv, Wo are (d_model, d_model),
    initialized with rng.normal(0, 1/sqrt(d_model)). forward(x) for x of shape (seq, d_model):
      project -> split into heads (n_heads, seq, d_head) -> attention per head -> concat -> @ Wo."""

    def __init__(self, d_model: int, n_heads: int, rng: np.random.Generator) -> None:
        # TODO: implement (d_model % n_heads != 0 -> ValueError)
        pass

    def forward(self, x: np.ndarray, causal: bool = False) -> np.ndarray:
        # TODO: implement
        return x


def sinusoidal_positions(seq_len: int, d_model: int) -> np.ndarray:
    """PE[pos, 2i] = sin(pos / 10000^(2i/d)), PE[pos, 2i+1] = cos(pos / 10000^(2i/d))."""
    # TODO: implement
    return np.zeros((seq_len, d_model))


def layer_norm(x: np.ndarray, eps: float = 1e-5) -> np.ndarray:
    """Normalize the last axis to mean 0, variance 1 (no learned scale/shift)."""
    # TODO: implement
    return x
