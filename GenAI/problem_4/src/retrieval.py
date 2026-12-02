"""RAG without AI: lexical retrieval (BM25 from scratch) and the metrics used to evaluate retrievers.
Still the strongest baseline for exact identifiers (error codes, event names, SKUs) where embeddings struggle."""

from __future__ import annotations

STOPWORDS = frozenset("a an and are as at be by for from has in is it of on or that the to was were will with".split())


def tokenize(text: str) -> list[str]:
    """Lowercase, split into runs of [a-z0-9] (e.g. "user_signup-v2" -> user, signup, v2), drop STOPWORDS."""
    # TODO: implement
    return []


class BM25:
    """Okapi BM25 with the Lucene IDF:  idf(t) = ln(1 + (N - n_t + 0.5) / (n_t + 0.5))
    score(d, q) = sum over query terms t in d of  idf(t) * tf * (k1 + 1) / (tf + k1 * (1 - b + b * |d| / avgdl))
    where tf = count of t in d, |d| = number of tokens in d, avgdl = mean |d| over the corpus.
    Repeated query terms count once."""

    def __init__(self, k1: float = 1.5, b: float = 0.75) -> None:
        # TODO: your state
        pass

    def add(self, doc_id: str, text: str, metadata: dict | None = None) -> None:
        """Index a document. Adding an existing doc_id replaces it."""
        # TODO: implement

    def search(self, query: str, k: int = 5, where: dict | None = None) -> list[tuple[str, float]]:
        """Top-k (doc_id, score) with score > 0, highest first; ties by doc_id ascending.
        `where` keeps only docs whose metadata contains all those key/value pairs."""
        # TODO: implement
        return []


def precision_at_k(ranked: list[str], relevant: set[str], k: int) -> float:
    # TODO: implement
    return 0.0


def recall_at_k(ranked: list[str], relevant: set[str], k: int) -> float:
    """Fraction of the relevant docs found in the top k (0.0 if there are no relevant docs)."""
    # TODO: implement
    return 0.0


def mrr(results: list[tuple[list[str], set[str]]]) -> float:
    """Mean Reciprocal Rank over queries: mean of 1/rank of the first relevant doc (0 if none)."""
    # TODO: implement
    return 0.0


def ndcg_at_k(ranked: list[str], grades: dict[str, int], k: int) -> float:
    """nDCG with gain (2^grade - 1) and discount log2(position + 1), position starting at 1.
    Normalized by the ideal ordering of `grades`. No positive grades -> 0.0."""
    # TODO: implement
    return 0.0
