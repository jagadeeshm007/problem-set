# Problem 4 — RAG Without AI: BM25 from Scratch + Retrieval Metrics

**GenAI Day 2 · Medium · ~1h15m**

## Why this one is for you
Your assistant maps natural language to 500+ event types. Queries like `user_signup` or `E5003` are **exact
identifiers**, where BM25 often beats embeddings. "Hybrid search" (problem 5) only works if you understand the lexical
half. And you can't improve a retriever you don't measure: recall@k, MRR and nDCG are what you report when someone
asks "how good is your RAG?".

## What you implement — `src/retrieval.py`
`tokenize`, a `BM25` index (add/replace, metadata filters, deterministic ordering), and `precision_at_k`, `recall_at_k`,
`mrr`, `ndcg_at_k`. The formulas are in the docstrings; one test re-derives a score independently.

## Concepts
Inverted index (`term -> {doc: tf}`) · document frequency · IDF · TF saturation (k1) · length normalization (b) ·
metadata pre-filtering · offline retrieval evaluation · graded relevance

<details><summary>Hint — data structures</summary>

`postings: dict[str, dict[str, int]]`, `doc_len: dict[str, int]`, `meta: dict[str, dict]`. On replace, remove the old
doc's postings first. Compute `avgdl` at query time (or maintain a running total).
</details>

## Interview drill
1. When does BM25 beat dense retrieval, and when does it lose? (synonyms/paraphrase vs identifiers/rare terms)
2. What do k1 and b control? What would b = 0 mean?
3. Pre-filtering vs post-filtering with metadata: why can post-filtering return fewer than k results?
4. Recall@k vs MRR vs nDCG: which do you optimize for RAG, given the LLM reads all k chunks?
5. How do you build an eval set for retrieval with no labels? (LLM-generated questions per chunk, then human review)

## Stretch
- Add BM25F (field weights: title × 2), or phrase/proximity boosts.
- Evaluate this BM25 vs problem 5's vector search vs hybrid RRF on a small labeled set and report recall@5.
