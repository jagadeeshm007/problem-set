"""Fine-tuning from first principles in numpy: LoRA adapters and contrastive embedding fine-tuning.

No autograd: you derive and implement the gradients yourself, then prove them right with a finite-difference check.
"""
from __future__ import annotations

import numpy as np


class LoRALinear:
    """y = x Wᵀ + (alpha/r) · (x Aᵀ) Bᵀ, with W (d_out, d_in) FROZEN and only A (r, d_in), B (d_out, r) trained.

    Init like the paper: A ~ N(0, 1/d_in), B = 0, so the adapter starts as a no-op.
    """

    def __init__(self, W: np.ndarray, r: int, alpha: float, rng: np.random.Generator):
        raise NotImplementedError  # TODO

    def forward(self, x: np.ndarray) -> np.ndarray:
        raise NotImplementedError  # TODO

    def backward(self, x: np.ndarray, grad_out: np.ndarray) -> tuple[np.ndarray, np.ndarray]:
        """Given dL/dy (same shape as y), return (dL/dA, dL/dB). Never a gradient for W."""
        raise NotImplementedError  # TODO

    def step(self, dA: np.ndarray, dB: np.ndarray, lr: float) -> None:
        raise NotImplementedError  # TODO

    def merged(self) -> np.ndarray:
        """W + (alpha/r)·B A: fold the adapter into the weights for zero-overhead inference."""
        raise NotImplementedError  # TODO

    def trainable_params(self) -> int:
        raise NotImplementedError  # TODO


def train_lora(layer: LoRALinear, X: np.ndarray, Y: np.ndarray, *, lr: float, steps: int) -> list[float]:
    """Full-batch gradient descent on MSE = mean((y_pred - Y)²). Returns the loss BEFORE each step."""
    raise NotImplementedError  # TODO


def info_nce(q: np.ndarray, d: np.ndarray, temperature: float) -> tuple[float, np.ndarray, np.ndarray]:
    """In-batch-negatives contrastive loss (query→document direction). Row i of q matches row i of d; every other
    row of d is a negative. logits = q dᵀ / temperature; loss = mean cross-entropy with the diagonal as labels.
    Returns (loss, dL/dq, dL/dd). Use a numerically stable softmax."""
    raise NotImplementedError  # TODO


def recall_at_1(Q: np.ndarray, D: np.ndarray) -> float:
    """Fraction of queries whose highest dot-product document is their own (row i ↔ row i)."""
    raise NotImplementedError  # TODO


def train_projection(Q: np.ndarray, D: np.ndarray, *, steps: int, lr: float, temperature: float) -> np.ndarray:
    """Learn a shared linear map P (dim, dim), initialised to the identity, minimising info_nce(Q P, D P).
    dL/dP = Qᵀ dL/dq + Dᵀ dL/dd (chain rule through both towers). Return P."""
    raise NotImplementedError  # TODO
