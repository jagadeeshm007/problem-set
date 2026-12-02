"""Vector search from scratch with numpy: what Chroma/pgvector/FAISS do underneath."""

from __future__ import annotations

import numpy as np


def normalize(X: np.ndarray) -> np.ndarray:
    """L2-normalize rows (1-D input = one vector). Zero vectors stay zero (no NaNs)."""
    # TODO: implement
    return X


def cosine_topk(q: np.ndarray, X: np.ndarray, k: int) -> tuple[np.ndarray, np.ndarray]:
    """Exact top-k by cosine similarity. Returns (indices, scores), best first.
    Use np.argpartition, not a full sort, so it's O(n) and not O(n log n). k > n -> all n."""
    # TODO: implement
    return np.array([], dtype=int), np.array([])


class HashingEmbedder:
    """A deterministic, model-free embedder (the "hashing trick"): each lowercase word token and
    each character trigram of each word (with boundary markers, "^go$" -> "^go", "go$") adds +1 or -1
    (by a second hash bit) to bucket hash(feature) % dim. Output rows are L2-normalized.
    Use hashlib (md5/blake2b), NOT Python's hash(): that one is salted per process."""

    def __init__(self, dim: int = 256) -> None:
        self.dim = dim

    def embed(self, texts: list[str]) -> np.ndarray:
        # TODO: implement
        return np.zeros((len(texts), self.dim))


class LSHIndex:
    """Approximate nearest neighbours with random-hyperplane LSH (SimHash) for cosine similarity.
    n_tables independent tables, each hashing a vector to n_planes sign bits. query() gathers
    candidates from the matching bucket in every table, then re-ranks them by exact cosine."""

    def __init__(self, dim: int, n_planes: int = 12, n_tables: int = 10, seed: int = 0) -> None:
        # TODO: implement (np.random.default_rng(seed))
        pass

    def add(self, X: np.ndarray) -> None:
        """Add rows; their ids continue from the current size (0, 1, 2, ...)."""
        # TODO: implement

    def query(self, q: np.ndarray, k: int) -> list[int]:
        """Ids of up to k approximate nearest neighbours, best first."""
        # TODO: implement
        return []


def rrf(rankings: list[list[str]], k: int = 60) -> list[tuple[str, float]]:
    """Reciprocal Rank Fusion: score(d) = sum over rankings of 1 / (k + rank), rank starting at 1.
    Returns (id, score) sorted by score desc, then id asc."""
    # TODO: implement
    return []


def mmr(q: np.ndarray, X: np.ndarray, k: int, lambda_: float = 0.5) -> list[int]:
    """Maximal Marginal Relevance: greedily pick the index maximizing
    lambda * cos(q, x) - (1 - lambda) * max(cos(x, already_picked)).
    The first pick is simply the most similar. Returns k indices (or all, if fewer)."""
    # TODO: implement
    return []
