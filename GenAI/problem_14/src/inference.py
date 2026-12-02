"""LLM inference engineering: the arithmetic and algorithms behind vLLM/TensorRT-LLM, in numpy.

Everything here is what decides cost and latency once you self-host (or pick an API tier).
"""
from __future__ import annotations

from dataclasses import dataclass

import numpy as np


# ---------- 1. Memory math ----------

def kv_cache_bytes(*, layers: int, kv_heads: int, head_dim: int, seq_len: int, batch: int = 1, bytes_per_elem: int = 2) -> int:
    """Bytes of K and V cache for `batch` sequences of `seq_len` tokens (GQA: kv_heads may be < query heads)."""
    raise NotImplementedError  # TODO


def max_concurrent_sequences(*, gpu_bytes: int, weight_bytes: int, kv_bytes_per_seq: int, overhead_frac: float = 0.1) -> int:
    """How many full-length sequences fit: (gpu_bytes·(1-overhead_frac) - weight_bytes) // kv_bytes_per_seq, never negative."""
    raise NotImplementedError  # TODO


# ---------- 2. Paged KV cache (vLLM's PagedAttention allocator) ----------

class OutOfBlocks(Exception):
    pass


class PagedKVCache:
    """Fixed pool of `num_blocks` physical blocks, each holding `block_size` tokens of KV.

    A sequence owns a list of block ids (its block table); blocks need not be contiguous.
    """

    def __init__(self, num_blocks: int, block_size: int):
        raise NotImplementedError  # TODO

    def add(self, seq_id: str, n_tokens: int) -> None:
        """Register a sequence with its prompt: allocate ceil(n_tokens/block_size) blocks.
        Not enough free blocks → OutOfBlocks and allocate NOTHING (no partial state)."""
        raise NotImplementedError  # TODO

    def append_token(self, seq_id: str) -> None:
        """One generated token; allocate a new block only if the last one is full (OutOfBlocks if none free)."""
        raise NotImplementedError  # TODO

    def free(self, seq_id: str) -> None:
        raise NotImplementedError  # TODO

    def block_table(self, seq_id: str) -> list[int]:
        raise NotImplementedError  # TODO

    @property
    def free_blocks(self) -> int:
        raise NotImplementedError  # TODO

    def wasted_slots(self) -> int:
        """Allocated token slots not holding a token (internal fragmentation), across all sequences."""
        raise NotImplementedError  # TODO


# ---------- 3. Static vs continuous batching ----------

@dataclass(frozen=True)
class Request:
    id: str
    arrival: int        # step at which it arrives
    output_tokens: int  # tokens to generate (>= 1)


def simulate(requests: list[Request], max_batch: int, policy: str) -> dict[str, tuple[int, int]]:
    """Discrete-time decode simulator. Returns {id: (first_token_step, finish_step)}.

    At the start of step t, admit waiting requests with arrival <= t in FIFO (arrival, then list) order into free slots:
      - policy "static":     only when NO request is running (then fill up to max_batch)
      - policy "continuous": whenever a slot is free
    During step t every running request produces one token; a request admitted at step t produces its first token at
    step t. A request with n output tokens finishes at admit + n - 1 and its slot is free from the next step.
    Steps with nothing running and nothing admittable simply pass.
    """
    raise NotImplementedError  # TODO


# ---------- 4. Quantization ----------

def quantize_int8(w: np.ndarray, per_channel: bool = True) -> tuple[np.ndarray, np.ndarray]:
    """Symmetric int8 for a weight matrix (out, in). Returns (q int8 in [-127, 127], scale float32).
    per_channel: one scale per output row, shape (out, 1); else a single scale, shape (1, 1).
    scale = max|w| / 127 (an all-zero row must not divide by zero)."""
    raise NotImplementedError  # TODO


def quantize_int4(w: np.ndarray, group_size: int = 32) -> tuple[np.ndarray, np.ndarray]:
    """Symmetric 4-bit with one scale per `group_size` consecutive weights in each row (GPTQ/AWQ-style groups).
    Returns (q int8 holding values in [-7, 7], scales float32 of shape (out, in // group_size)). in % group_size == 0."""
    raise NotImplementedError  # TODO


def dequantize(q: np.ndarray, scale: np.ndarray, group_size: int | None = None) -> np.ndarray:
    """Inverse of either quantizer (group_size given → int4 group scales)."""
    raise NotImplementedError  # TODO


# ---------- 5. Speculative decoding ----------

def speculative_step(target_probs: np.ndarray, draft_probs: np.ndarray, draft_tokens: list[int], rng: np.random.Generator) -> list[int]:
    """One verification step (Leviathan et al. 2023). draft_probs (k, V): the draft model's distributions that produced
    draft_tokens (k of them); target_probs (k+1, V): the target model's distributions at the same k+1 positions.
    For i in 0..k-1: accept x = draft_tokens[i] with probability min(1, p_i(x) / q_i(x)); on the first rejection sample a
    replacement from normalize(max(0, p_i - q_i)) and stop. If all k are accepted, sample a bonus token from p_k.
    Returns the emitted tokens (1..k+1). The output is distributed EXACTLY as sampling from the target."""
    raise NotImplementedError  # TODO


def expected_tokens_per_step(alpha: float, k: int) -> float:
    """Expected tokens emitted per verification step with per-token acceptance rate alpha: (1 - alpha^(k+1)) / (1 - alpha)."""
    raise NotImplementedError  # TODO


# ---------- 6. Cost ----------

def self_host_inr_per_million_tokens(*, gpu_inr_per_hour: float, tokens_per_second: float, utilization: float) -> float:
    """Cost of 1M generated tokens on one GPU busy `utilization` of the time."""
    raise NotImplementedError  # TODO
