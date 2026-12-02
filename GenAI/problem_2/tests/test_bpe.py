import json
import pathlib
import sys

import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
from bpe import BPETokenizer  # noqa: E402

CORPUS = ("the quick brown fox jumps over the lazy dog. " * 20 +
          "नमस्ते दुनिया! మీరు ఎలా ఉన్నారు? Go is fun 🚀🚀 ") * 3


def test_wikipedia_example():
    t = BPETokenizer()
    t.train("aaabdaaabac", 256 + 3)
    assert list(t.merges.items()) == [((97, 97), 256), ((256, 97), 257), ((257, 98), 258)]
    assert t.encode("aaabdaaabac") == [258, 100, 258, 97, 99]
    assert t.vocab[258] == b"aaab"


def test_roundtrip_unicode():
    t = BPETokenizer()
    t.train(CORPUS, 400)
    for s in ["hello world", "नमस्ते", "ఎలా ఉన్నారు", "🚀 rocket", "", "unseen ünïcødé text ✓"]:
        assert t.decode(t.encode(s)) == s


def test_compresses_seen_text():
    t = BPETokenizer()
    t.train(CORPUS, 500)
    sample = "the quick brown fox jumps over the lazy dog."
    ids = t.encode(sample)
    assert len(ids) < len(sample.encode()) / 3, f"{len(ids)} tokens for {len(sample)} bytes: merges not applied?"


def test_merges_apply_in_learned_order():
    t = BPETokenizer()
    t.train("abcabcabcabc", 256 + 2)  # ab -> 256, then (256,c) -> 257
    assert t.encode("abc") == [257]
    assert t.encode("abab") == [256, 256]
    assert t.encode("cab") == [99, 256]


def test_stops_when_nothing_repeats():
    t = BPETokenizer()
    t.train("abcdef", 300)
    assert t.merges == {}
    with pytest.raises(ValueError):
        t.train("x", 100)


def test_special_tokens():
    t = BPETokenizer()
    t.train(CORPUS, 300)
    eot = t.register_special("<|endoftext|>")
    assert eot == 300
    ids = t.encode("the dog<|endoftext|>the fox")
    assert ids.count(eot) == 1
    assert t.decode(ids) == "the dog<|endoftext|>the fox"
    assert t.encode("<|endoftext|>") == [eot]


def test_decode_invalid_utf8_is_safe():
    t = BPETokenizer()
    assert t.decode([0xE0, 0x41]) == "�A"


def test_save_and_load():
    t = BPETokenizer()
    t.train(CORPUS, 320)
    t.register_special("<|sep|>")
    blob = json.dumps(t.to_dict())
    t2 = BPETokenizer.from_dict(json.loads(blob))
    s = "the lazy dog <|sep|> नमस्ते"
    assert t2.encode(s) == t.encode(s)
    assert t2.decode(t.encode(s)) == s
