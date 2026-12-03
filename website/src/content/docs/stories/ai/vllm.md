---
title: "vLLM and PagedAttention (UC Berkeley, 2023): virtual memory for the KV cache"
description: "How PagedAttention borrowed paging from operating systems to manage LLM KV-cache memory in fixed-size blocks, nearly eliminating waste and raising serving throughput 2–4×, and how vLLM became a standard inference engine."
lastReviewed: "2026-12-02"
sidebar:
  order: 2023
  label: "vLLM & PagedAttention · 2023"
---

:::tip[At a glance]
**UC Berkeley and collaborators** · *Efficient Memory Management for Large Language Model Serving with PagedAttention*
(Kwon et al., SOSP 2023)
:::

## The problem
To generate text efficiently, an LLM server keeps each request's **key-value (KV) cache** in GPU memory. That memory is
large, grows token by token, and its final size is unknown in advance. Systems of the time reserved contiguous memory for
the maximum possible length, wasting most of it through fragmentation and over-reservation. Wasted memory means **smaller
batches**, and smaller batches mean lower throughput and higher cost per token.

## The key idea
Apply the operating-system idea of **virtual memory and paging**. Split each sequence's KV cache into fixed-size **blocks**
that can live anywhere in GPU memory, track them with a per-sequence **block table**, and allocate a new block only when the
last one fills. Waste is limited to part of one block per sequence, and blocks can be **shared** between sequences (for
example a common system prompt, or parallel samples) with copy-on-write.

```mermaid
flowchart LR
  subgraph A["Sequence A: logical blocks"]
    a0[0] --- a1[1] --- a2[2]
  end
  subgraph B["Sequence B: logical blocks"]
    b0[0] --- b1[1]
  end
  subgraph G["GPU memory: physical blocks"]
    p7[7]
    p2[2]
    p9[9]
    p4[4]
  end
  a0 --> p7
  a1 --> p2
  a2 --> p9
  b0 -- "shared prefix" --> p7
  b1 --> p4
```

The paper reports near-zero KV-cache waste and **2–4× higher throughput** than FasterTransformer and Orca at the same
latency, with bigger gains for longer sequences, larger models and more complex decoding. vLLM combines this with
**continuous batching** (adding new requests to the running batch every step).

## Trade-offs
- **Attention kernels must handle non-contiguous memory**, which adds engineering complexity.
- **Block size** trades internal fragmentation against bookkeeping overhead.

## What it changed
vLLM became one of the most widely used open-source inference engines, and paged KV caches, prefix caching and continuous
batching became standard features of LLM serving systems.

## Build a toy version
- A paged KV allocator, continuous-batching simulator, quantisation and speculative decoding: [GenAI 14](/problem-set/problems/genai/problem-14/).

## Sources
- Kwon et al., [Efficient Memory Management for Large Language Model Serving with PagedAttention](https://arxiv.org/abs/2309.06180) (SOSP 2023).
