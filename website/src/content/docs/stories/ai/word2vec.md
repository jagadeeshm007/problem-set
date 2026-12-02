---
title: "word2vec (Google, 2013): words as vectors you can do arithmetic with"
description: "How word2vec learned high-quality word embeddings from 1.6 billion words in under a day, made 'king − man + woman ≈ queen' famous, and started the embedding era behind today's semantic search and RAG."
lastReviewed: "2026-12-02"
sidebar:
  order: 2013
  label: "word2vec · 2013"
---

:::tip[At a glance]
**Google** · *Efficient Estimation of Word Representations in Vector Space* (Mikolov, Chen, Corrado, Dean; arXiv, January 2013)
:::

## The problem
Computers treated words as arbitrary symbols: "car" and "automobile" were as different as "car" and "banana". Neural
language models could learn richer representations, but training them on large text collections was slow, which limited
how much data they could learn from.

## The key idea
Use **very simple models trained on very large amounts of text**. word2vec trains a shallow network to predict a word
from its neighbours (CBOW) or neighbours from a word (skip-gram). The learned weights are dense vectors, **embeddings**,
where words used in similar contexts end up close together. The paper reports learning high-quality vectors from a
**1.6 billion word** dataset in **less than a day**, with state-of-the-art results on word-similarity tests.

The vectors capture relationships as directions: the famous example is
`vector("king") − vector("man") + vector("woman")` landing near `vector("queen")`.

## Trade-offs
- **One vector per word:** "bank" (river) and "bank" (money) share a vector. Contextual models (ELMo, BERT, Transformers) fixed this.
- **Biases in the data are learned too:** embeddings reproduce stereotypes present in the text.
- **Similarity ≠ correctness:** related isn't the same as relevant, a lesson that still applies to vector search.

## What it changed
"Represent things as vectors learned from data" spread from words to sentences, documents, images, products and users.
Today's **embedding models** and **vector search**, the retrieval half of RAG, descend from this idea.

## Build a toy version
- Embeddings, cosine similarity, ANN search and hybrid retrieval: [GenAI 5](/problem-set/problems/genai/problem-5/).
- Contrastive fine-tuning of embeddings: [GenAI 18](/problem-set/problems/genai/problem-18/).

## Sources
- Mikolov et al., [Efficient Estimation of Word Representations in Vector Space](https://arxiv.org/abs/1301.3781) (2013).
