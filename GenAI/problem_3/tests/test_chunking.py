import pathlib
import sys

import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import chunking as c  # noqa: E402


def test_fixed_chunks():
    assert c.fixed_chunks("abcdefghij", 4) == ["abcd", "efgh", "ij"]
    assert c.fixed_chunks("abcdefghij", 4, overlap=2) == ["abcd", "cdef", "efgh", "ghij"]
    assert c.fixed_chunks("abcdefgh", 4, overlap=1) == ["abcd", "defg", "gh"]
    assert c.fixed_chunks("", 4) == []
    assert c.fixed_chunks("abc", 10, overlap=5) == ["abc"]
    for bad in [(0, 0), (4, 4), (4, -1)]:
        with pytest.raises(ValueError):
            c.fixed_chunks("abc", *bad)


def test_fixed_chunks_reconstructs():
    text = "The quick brown fox jumps over the lazy dog. " * 7
    chunks = c.fixed_chunks(text, 50, overlap=10)
    rebuilt = chunks[0] + "".join(ch[10:] for ch in chunks[1:])
    assert rebuilt == text


DOC = """Kafka consumers.

Consumers read partitions. Each partition is read by one consumer in a group.

Offsets are committed after processing. This gives at-least-once delivery.
Idempotent sinks make it effectively once."""


def test_recursive_split_respects_size_and_structure():
    chunks = c.recursive_split(DOC, 80)
    assert all(len(ch) <= 80 for ch in chunks), chunks
    assert chunks[0] == "Kafka consumers."
    assert chunks[1] == "Consumers read partitions. Each partition is read by one consumer in a group."
    assert "Offsets are committed after processing. This gives at-least-once delivery." in chunks


def test_recursive_split_merges_small_pieces():
    assert c.recursive_split("a b c d e f", 5) == ["a b c", "d e f"]
    assert c.recursive_split("one\n\ntwo\n\nthree", 100) == ["one\n\ntwo\n\nthree"]


def test_recursive_split_falls_back_to_characters():
    chunks = c.recursive_split("x" * 25, 10)
    assert chunks == ["x" * 10, "x" * 10, "x" * 5]


MD = """Intro text.

# Install
General steps.

## Linux
```bash
# this is a comment, not a heading
apt install foo
```

## Windows

# Usage
Run it.
### Flags
Use --verbose.
"""


def test_markdown_sections():
    got = c.markdown_sections(MD)
    assert got == [
        {"headers": [], "content": "Intro text."},
        {"headers": ["Install"], "content": "General steps."},
        {"headers": ["Install", "Linux"], "content": "```bash\n# this is a comment, not a heading\napt install foo\n```"},
        {"headers": ["Usage"], "content": "Run it."},
        {"headers": ["Usage", "Flags"], "content": "Use --verbose."},
    ]


def test_sentence_windows():
    text = "Redis is fast. It is single threaded! Why? Because of the event loop."
    got = c.sentence_windows(text, window=1)
    assert [g["sentence"] for g in got] == ["Redis is fast.", "It is single threaded!", "Why?", "Because of the event loop."]
    assert got[0]["context"] == "Redis is fast. It is single threaded!"
    assert got[2]["context"] == "It is single threaded! Why? Because of the event loop."
    assert c.sentence_windows("Only one sentence.", 2) == [{"sentence": "Only one sentence.", "context": "Only one sentence."}]
