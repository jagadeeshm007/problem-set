# Problem 5 — Vector Search from Scratch: Embeddings, LSH, Hybrid RRF, MMR

**GenAI Day 3 · Medium-Hard · ~1h45m**

## Why it matters
Vector databases (Chroma, pgvector, Qdrant) are black boxes until you build the pieces. Interviewers ask: "Cosine vs dot
product? How does ANN trade recall for speed? HNSW vs IVF vs LSH? How do you fuse BM25 and vectors? Why are my top-5
chunks all near-duplicates?" Build each piece in numpy and you can answer from first principles.

## What you implement — `src/vectors.py`
- `normalize`, `cosine_topk` (vectorized, `argpartition`)
- `HashingEmbedder`: a deterministic, model-free embedding (words + char trigrams, signed feature hashing). It's surprisingly
  decent for typos and identifiers, and makes tests reproducible.
- `LSHIndex`: random-hyperplane LSH with multiple tables + exact re-ranking. Target **recall@10 ≥ 0.8**.
- `rrf`: Reciprocal Rank Fusion (combine BM25 from problem 4 with vectors)
- `mmr`: Maximal Marginal Relevance (diversify the context you send to the LLM)

## Concepts
Vector norms & cosine · broadcasting & vectorization · `argpartition` · feature hashing · locality-sensitive hashing
(bits per table vs number of tables = precision vs recall) · ANN recall measurement · rank fusion · diversity re-ranking

<details><summary>Hint — LSH</summary>

Each table has planes `P` of shape `(n_planes, dim)`. Key = `tuple((P @ x) > 0)` (or pack the bits into an int).
Store `dict[key, list[id]]` per table. Query: union of the matching buckets across tables → exact cosine on the candidates → top k.
More planes = smaller buckets (faster, lower recall); more tables = higher recall.
</details>

## Interview drill
1. Why normalize embeddings? When are cosine, dot product and L2 equivalent?
2. HNSW vs IVF-PQ vs LSH: memory, build time, recall, update cost.
3. What's the "lost in the middle" problem, and how do MMR and re-ranking help?
4. Hybrid search: why fuse ranks (RRF) instead of raw scores?
5. How would you pick an embedding model for Indian-language queries? (MTEB/MIRACL benchmarks, your own eval set)

## Stretch
- Implement a tiny IVF index (k-means with 32 centroids, probe the nearest 4 lists) and compare recall vs latency.
- Plug in a real embedding model via Ollama (`ollama pull nomic-embed-text`) and compare with HashingEmbedder on your eval set.
