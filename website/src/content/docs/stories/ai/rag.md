---
title: "Retrieval-augmented generation (Facebook AI, 2020): give the model a library card"
description: "How the RAG paper combined a generator with a dense retriever over Wikipedia so models could use and update knowledge without retraining, and how that became the standard pattern for LLM apps on private data."
lastReviewed: "2026-12-02"
sidebar:
  order: 2020.5
  label: "RAG · 2020"
---

:::tip[At a glance]
**Facebook AI Research, UCL, NYU** · *Retrieval-Augmented Generation for Knowledge-Intensive NLP Tasks* (Lewis et al., May 2020; NeurIPS 2020)
:::

## The problem
Language models store knowledge **in their parameters**. That knowledge is hard to inspect, impossible to update without
retraining, and goes stale. Models also can't show where an answer came from, and they "hallucinate" plausible facts.

## The key idea
Combine **parametric memory** (a pre-trained sequence-to-sequence generator) with **non-parametric memory** (a dense vector
index of Wikipedia, searched by a learned retriever). For each question, retrieve relevant passages and condition generation
on them. The paper compares two variants, RAG-Sequence (same passages for the whole answer) and RAG-Token (can draw on
different passages per token), and reports state-of-the-art results on three open-domain question-answering tasks.

```mermaid
flowchart LR
  Q[Question] --> E[Embed] --> I[(Vector index)]
  I -- top-k passages --> G[Generator]
  Q --> G
  G --> A[Answer + sources]
```

Updating knowledge means **updating the index**, not retraining the model.

## Trade-offs
- **Quality is capped by retrieval:** wrong or missing passages mean wrong answers, so retrieval must be measured on its own.
- **More moving parts:** chunking, embedding, indexing, freshness, permissions.
- **New attack surface:** retrieved documents can carry prompt injections.

## What it changed
"RAG" became the default way to build LLM applications over private or fast-changing data: enterprise search, support
assistants, documentation chat. Most production systems today add hybrid lexical + vector search, re-ranking, citations and
evaluation on top of the original idea.

## Build a toy version
- Chunking: [GenAI 3](/problem-set/problems/genai/problem-3/). BM25 and retrieval metrics: [GenAI 4](/problem-set/problems/genai/problem-4/).
- Vector search, RRF fusion and MMR: [GenAI 5](/problem-set/problems/genai/problem-5/). Evals: [GenAI 16](/problem-set/problems/genai/problem-16/).
- Design one for 10,000 tenants: [system design 7](/problem-set/problems/system-design/problem-7/).

## Sources
- Lewis et al., [Retrieval-Augmented Generation for Knowledge-Intensive NLP Tasks](https://arxiv.org/abs/2005.11401) (2020).
