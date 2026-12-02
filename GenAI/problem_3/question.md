# Problem 3 — Chunking Strategies for RAG

**GenAI Day 2 · Medium · ~1h15m**

## Why
"How did you choose the chunk size?" is the most common RAG interview question after "what is RAG". In your analytics
assistant, chunking event-type docs decides whether the retriever can find the right event at all. Implement the four
strategies people actually use and you'll be able to argue the trade-offs concretely.

## What you implement — `src/chunking.py`
| Function | Strategy | When it shines |
|---|---|---|
| `fixed_chunks` | sliding character window + overlap | logs, uniform text, baselines |
| `recursive_split` | split on the biggest natural boundary that fits (paragraph → line → sentence → word → char) | general prose (LangChain's default) |
| `markdown_sections` | structure-aware: each heading becomes a chunk with its header path as metadata | docs, READMEs, runbooks |
| `sentence_windows` | small units to embed, wider window to send | precise retrieval with enough context |

The docstrings and tests define the exact behavior (the overlap rules, merging, code fences, header paths).

## Concepts
Overlap & boundary effects · recursion with fallbacks · greedy packing · stateful line parsing (code fences) ·
metadata for filtering/citations · parent-child (small-to-big) retrieval

<details><summary>Hint — recursive_split</summary>

```
def split(text, seps):
    sep = first s in seps that is "" or in text
    pieces = list(text) if sep == "" else text.split(sep)
    out, cur = [], ""
    for p in pieces:
        if len(p) > size: flush cur; out += split(p, seps after sep); continue
        cand = p if not cur else cur + sep + p
        if len(cand) <= size: cur = cand  else: flush cur; cur = p
    flush cur
```
</details>

## Interview drill
1. Small vs large chunks: what happens to recall, precision, and answer quality?
2. Why add overlap? When is overlap a waste?
3. How do you chunk tables, code, and PDFs with columns?
4. What are semantic chunking, late chunking, and contextual retrieval (prepending a doc summary to each chunk)?
5. How would you *measure* which chunking is best? (retrieval eval set: recall@k / MRR, problem 4)

## Stretch
- Token-based sizes using your BPE tokenizer from problem 2 instead of characters.
- Semantic chunking: split where the embedding similarity of consecutive sentences drops (problem 5's embedder).
