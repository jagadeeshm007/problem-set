---
title: "LoRA (Microsoft, 2021): fine-tune a giant model by training a tiny one"
description: "How Low-Rank Adaptation froze a pre-trained model's weights and trained small low-rank matrices instead, cutting trainable parameters by 10,000× and GPU memory by 3× for GPT-3, and made fine-tuning accessible."
lastReviewed: "2026-12-02"
sidebar:
  order: 2021
  label: "LoRA · 2021"
---

:::tip[At a glance]
**Microsoft** · *LoRA: Low-Rank Adaptation of Large Language Models* (Hu et al., June 2021)
:::

## The problem
Fine-tuning updates **every** weight of a model. For a 175-billion-parameter model, that means storing a full copy of the
model per task and needing enormous GPU memory for optimizer state. Deploying many fine-tuned variants was prohibitively
expensive.

## The key idea
**Freeze** the pre-trained weights and learn only a **low-rank update** for selected weight matrices. Instead of learning a
full change ΔW (d × d), learn two small matrices B (d × r) and A (r × d) with a small rank r, so ΔW = B·A:

```text
y = W·x  +  (α / r) · B·(A·x)        W frozen · A, B trained · r ≪ d
```

B starts at zero, so training begins exactly at the original model. After training, B·A can be **merged** into W, so
inference has **no extra latency**. Compared with fully fine-tuning GPT-3 175B, the paper reports **10,000× fewer trainable
parameters** and **3× less GPU memory**, with quality on par with or better than full fine-tuning on RoBERTa, DeBERTa,
GPT-2 and GPT-3.

## Trade-offs
- **Capacity:** a low-rank update can't express every change; rank and which layers to adapt matter.
- **Not a knowledge-update tool:** fine-tuning teaches style, format and task behaviour well; for fresh facts,
  [RAG](/problem-set/stories/ai/rag/) is usually better.

## What it changed
LoRA (and QLoRA, which adds a 4-bit quantised base model) made fine-tuning possible on a single GPU, created a culture of
sharing small adapters, and enabled serving **many adapters on one base model** for different customers or tasks.

## Build a toy version
- LoRA forward/backward with hand-derived gradients, plus contrastive embedding fine-tuning: [GenAI 18](/problem-set/problems/genai/problem-18/).
- Quantisation: [GenAI 14](/problem-set/problems/genai/problem-14/).

## Sources
- Hu et al., [LoRA: Low-Rank Adaptation of Large Language Models](https://arxiv.org/abs/2106.09685) (2021).
