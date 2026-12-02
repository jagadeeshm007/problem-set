# Problem 2 — Byte-Pair Encoding Tokenizer from Scratch

**GenAI Day 1 · Medium · ~1h30m**

## Why
Tokens are the unit of LLM cost, context limits, latency and many weird bugs: why is "strawberry" hard to spell,
why do Telugu/Hindi cost 3–5× more tokens than English (relevant to your 10-Indian-language pipeline), why do
token caps in your model gateway need an estimate *before* you call the model? Building BPE once (like Karpathy's
`minbpe`) makes all of that click.

## What you implement — `src/bpe.py`
`train`, `encode`, `decode`, `register_special`, `to_dict`/`from_dict`. The tie-break rule matters (the tests use the
classic Wikipedia example `aaabdaaabac`): **highest count, then first occurrence**.

## Concepts
UTF-8 bytes vs characters · pair statistics · greedy merging · merge ranks at encode time · special tokens ·
`bytes.decode(errors="replace")` · why GPT tokenizers pre-split with a regex (stretch)

<details><summary>Hint — encode</summary>

```
ids = list(text.encode())
while len(ids) >= 2:
    pairs = set(zip(ids, ids[1:]))
    pair = min(pairs, key=lambda p: self.merges.get(p, inf))   # lowest learned id
    if pair not in self.merges: break
    ids = merge(ids, pair, self.merges[pair])
```
</details>

<details><summary>Hint — special tokens</summary>

`re.split("(" + "|".join(map(re.escape, specials)) + ")", text)` keeps the delimiters. Encode the normal chunks
with BPE and map each special chunk to its id.
</details>

## Interview drill
1. Why byte-level instead of character-level? (no unknown tokens, any language, emojis)
2. How do vocab size choices trade off sequence length vs embedding-table size?
3. Why does "ఎలా ఉన్నారు" take more tokens than "How are you"? What does that mean for cost and context in multilingual apps?
4. How would you estimate tokens without the real tokenizer? (chars/4 heuristic; its error by language)
5. What is tokenizer "glitch token" behavior (e.g. SolidGoldMagikarp)?

## Stretch
- Add the GPT-4 pre-tokenization regex (split into words/numbers/punctuation before BPE) and compare compression.
- Compare your token counts with `tiktoken` (`uvx --with tiktoken python`) on English vs Telugu text.
