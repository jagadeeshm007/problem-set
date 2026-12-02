---
title: "The Transformer (Google, 2017): \"Attention Is All You Need\""
description: "How the Transformer replaced recurrence with self-attention, trained faster on parallel hardware, beat translation benchmarks, and became the architecture behind every modern large language model."
lastReviewed: "2026-12-02"
sidebar:
  order: 2017.2
  label: "Transformer · 2017"
---

:::tip[At a glance]
**Google Brain / Google Research** · *Attention Is All You Need* (Vaswani, Shazeer, Parmar, Uszkoreit, Jones, Gomez, Kaiser, Polosukhin; June 2017, NeurIPS 2017)
:::

## The problem
State-of-the-art translation models were **recurrent** neural networks (RNNs/LSTMs) with attention bolted on. Recurrence
processes tokens one after another, so training **can't be parallelised across a sequence**, which made training slow on
GPUs and limited model size and data. Long-range dependencies were also hard to learn.

## The key idea
Drop recurrence and convolutions entirely and use **only attention**. In **self-attention**, every token computes a
weighted mix of every other token's representation, with weights from query-key similarity:

```text
Attention(Q, K, V) = softmax(Q·Kᵀ / √d) · V      — computed for all positions at once
```

Stack it with feed-forward layers, residual connections and layer norm, use **multiple heads** to attend to different
relationships, and add **positional encodings** so order isn't lost. Everything within a layer runs in parallel.

Results in the paper: **28.4 BLEU** on WMT 2014 English–German, more than 2 BLEU above previous best results including
ensembles, and **41.8 BLEU** on English–French as a single model after **3.5 days on eight GPUs**, a small fraction of
the training cost of the previous best models.

## Trade-offs
- **Quadratic cost** in sequence length: every token attends to every other. This drove later work on long context
  ([FlashAttention](/problem-set/stories/ai/flashattention/), sparse and linear attention, KV-cache engineering).
- **No built-in notion of order** without positional encodings.
- **Data and compute hungry** at large scale, which is exactly where it shines.

## What it changed
Almost everything that followed: BERT and GPT (2018), [scaling laws and GPT-3](/problem-set/stories/ai/scaling-gpt3/),
vision transformers, speech models, and the large language models behind today's assistants and coding agents.

## Build a toy version
- Scaled dot-product and multi-head attention with a causal mask and KV cache, in numpy: [GenAI 6](/problem-set/problems/genai/problem-6/).
- The tokenizer that feeds it: [GenAI 2](/problem-set/problems/genai/problem-2/).

## Sources
- Vaswani et al., [Attention Is All You Need](https://arxiv.org/abs/1706.03762) (2017).
