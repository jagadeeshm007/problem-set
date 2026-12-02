---
title: "FlashAttention (Stanford, 2022): faster attention by respecting the GPU memory hierarchy"
description: "How FlashAttention computed exact attention without materialising the huge attention matrix, by tiling work into fast on-chip SRAM and cutting slow GPU memory traffic, speeding up training and enabling longer contexts."
lastReviewed: "2026-12-02"
sidebar:
  order: 2022.5
  label: "FlashAttention · 2022"
---

:::tip[At a glance]
**Stanford** · *FlashAttention: Fast and Memory-Efficient Exact Attention with IO-Awareness* (Tri Dao, Daniel Y. Fu,
Stefano Ermon, Atri Rudra, Christopher Ré; May 2022)
:::

## The problem
Self-attention's time and memory grow **quadratically** with sequence length. Many approximate methods reduced the
arithmetic, but often didn't make training faster in practice. The reason: on GPUs the bottleneck was usually **memory
traffic**, not arithmetic. Standard attention writes the full N × N score matrix to the GPU's large but slow
high-bandwidth memory (HBM) and reads it back several times.

## The key idea
Make attention **IO-aware**. Split Q, K and V into blocks that fit in the GPU's small, very fast on-chip **SRAM**, compute
attention block by block with an online (running) softmax, and **never write the full N × N matrix to HBM**. In the
backward pass, recompute what's needed instead of storing it. The result is **exact** attention, not an approximation, with
far fewer slow memory reads and writes.

```text
standard:  Q·Kᵀ → HBM → softmax → HBM → ·V → HBM          (N² intermediate in slow memory)
flash:     for each block in SRAM: partial scores → running softmax → accumulate output   (no N² in HBM)
```

Reported results: a **15%** end-to-end speedup on BERT-large (sequence length 512) over the MLPerf 1.1 training record,
**3×** on GPT-2 (sequence length 1K), and **2.4×** on Long Range Arena. Its efficiency allowed the first Transformers to do
better than chance on Path-X (16K) and Path-256 (64K) sequence tasks.

## Trade-offs
- **Hardware-specific engineering:** custom GPU kernels that must be rewritten for new architectures (FlashAttention-2 and -3 followed).
- **Complexity** moves from the model into the kernel.

## What it changed
FlashAttention was integrated into the major frameworks and inference engines, and made **long context windows**
practical. More broadly, it showed that in modern ML systems, **data movement often matters more than FLOPs**.

## Build a toy version
- Attention, masks and the KV cache in numpy: [GenAI 6](/problem-set/problems/genai/problem-6/).
- Memory math for serving: [GenAI 14](/problem-set/problems/genai/problem-14/).

## Sources
- Dao et al., [FlashAttention: Fast and Memory-Efficient Exact Attention with IO-Awareness](https://arxiv.org/abs/2205.14135) (2022).
