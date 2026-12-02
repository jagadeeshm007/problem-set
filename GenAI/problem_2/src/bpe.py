"""Byte-level BPE tokenizer from scratch: the algorithm behind GPT-2/GPT-4 style tokenizers.

Token ids 0..255 are the raw bytes. Training repeatedly merges the most frequent adjacent pair
into a new id (256, 257, ...).
"""

from __future__ import annotations


class BPETokenizer:
    def __init__(self) -> None:
        self.merges: dict[tuple[int, int], int] = {}  # (a, b) -> new id, in creation order
        self.vocab: dict[int, bytes] = {i: bytes([i]) for i in range(256)}
        self.special: dict[str, int] = {}

    def train(self, text: str, vocab_size: int) -> None:
        """Learn vocab_size - 256 merges from text (UTF-8 bytes).
        Each round: count adjacent pairs; pick the highest count; ties -> the pair that occurs FIRST
        in the current sequence. Replace every occurrence (left to right, non-overlapping).
        Stop early if no pair occurs at least twice. vocab_size < 256 -> ValueError."""
        # TODO: implement
        pass

    def register_special(self, token: str) -> int:
        """Add a special token (e.g. "<|endoftext|>") that is never split. Returns its id
        (the next id after all merges and earlier specials)."""
        # TODO: implement
        return -1

    def encode(self, text: str) -> list[int]:
        """Bytes -> ids, applying merges in the order they were learned (lowest new id first).
        Special tokens are matched first and emitted as their single id."""
        # TODO: implement
        return []

    def decode(self, ids: list[int]) -> str:
        """ids -> text (invalid UTF-8 sequences are replaced with U+FFFD)."""
        # TODO: implement
        return ""

    def to_dict(self) -> dict:
        """JSON-serializable state: {"merges": [[a, b, id], ...], "special": {token: id}}."""
        # TODO: implement
        return {}

    @classmethod
    def from_dict(cls, d: dict) -> "BPETokenizer":
        # TODO: implement
        return cls()
