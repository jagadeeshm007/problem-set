"""Text chunking strategies for RAG. Chunking decides what the retriever can ever find,
so it matters more than which vector DB you pick."""

from __future__ import annotations


def fixed_chunks(text: str, size: int, overlap: int = 0) -> list[str]:
    """Character windows of `size`, each starting `size - overlap` after the previous one.
    The last chunk may be shorter, but a chunk entirely contained in the previous one is not emitted.
    size <= 0, overlap < 0 or overlap >= size -> ValueError. Empty text -> []."""
    # TODO: implement
    return []


def recursive_split(text: str, chunk_size: int, separators: tuple[str, ...] = ("\n\n", "\n", ". ", " ", "")) -> list[str]:
    """Like LangChain's RecursiveCharacterTextSplitter (no overlap):
    1. pick the first separator that occurs in text ("" = split into characters)
    2. split on it; any piece longer than chunk_size is split recursively with the REMAINING separators
    3. greedily merge consecutive pieces (re-joined with that separator) while the result fits chunk_size
    Chunks are stripped of surrounding whitespace; empty chunks dropped. Every chunk is <= chunk_size."""
    # TODO: implement
    return []


def markdown_sections(md: str) -> list[dict]:
    """Split Markdown by ATX headings (#, ##, ###...). Each section:
        {"headers": ["Install", "Linux"], "content": "..."}
    where "headers" is the path of enclosing headings (a level-2 heading under a level-1 one, etc.)
    and "content" is the stripped body text under that heading (until the next heading of any level).
    Text before the first heading has headers []. Sections with empty content are skipped.
    Lines inside ``` fenced code blocks are NEVER headings ("# comment" in bash code stays content)."""
    # TODO: implement
    return []


def sentence_windows(text: str, window: int = 1) -> list[dict]:
    """Split into sentences (ending in . ! or ? followed by whitespace or end of text), then return
    [{"sentence": s, "context": "<up to `window` sentences before> s <up to `window` after>"}, ...]
    joined with single spaces. (Index small sentences, but send the wider context to the LLM.)"""
    # TODO: implement
    return []
