---
title: "Scaling laws and GPT-3 (OpenAI, 2020): bigger, predictably better, and learning from examples in the prompt"
description: "How OpenAI found that language-model loss follows smooth power laws in model size, data and compute, then trained the 175-billion-parameter GPT-3, which could perform new tasks from a few examples in its prompt."
lastReviewed: "2026-12-02"
sidebar:
  order: 2020
  label: "Scaling laws & GPT-3 · 2020"
---

:::tip[At a glance]
**OpenAI** · *Scaling Laws for Neural Language Models* (Kaplan et al., January 2020) · *Language Models are Few-Shot
Learners* (Brown et al., May 2020)
:::

## The problem
Training large models is expensive, and before 2020 it was unclear how much better a model would get with more parameters,
more data or more compute, or how to split a fixed budget between them. Using a model for a new task also meant collecting
labelled data and fine-tuning it.

## Idea 1: scaling laws
Kaplan et al. measured language-model loss across many sizes and found it follows **smooth power laws** in model size,
dataset size and compute, with trends spanning **more than seven orders of magnitude**. Architectural details like width
vs depth mattered little within a wide range. A practical conclusion: for a fixed compute budget, train **very large
models** on a modest amount of data and stop before convergence. Performance became **predictable** from small experiments,
which made it rational to invest in much larger training runs. (Later work, notably DeepMind's "Chinchilla" study in 2022,
revised the optimal balance toward more data per parameter.)

## Idea 2: in-context learning (GPT-3)
GPT-3 scaled a Transformer language model to **175 billion parameters**, about 10× any previous non-sparse language model.
Its surprising ability: performing new tasks **from instructions and a few examples in the prompt**, with **no gradient
updates**, including translation, question answering and 3-digit arithmetic. "Prompting" became a way to program a model.

```text
Translate English to French:
sea otter => loutre de mer
cheese => fromage
peppermint =>            ← the model continues the pattern
```

## Trade-offs
- **Huge training and serving cost**, which concentrated frontier model building in a few organisations.
- **Fluent but unreliable:** confident errors, sensitivity to prompt wording, and biases from web-scale data.
- **Following the pattern ≠ following intent:** raw models complete text rather than help users, which led to
  [instruction tuning and RLHF](/problem-set/stories/ai/instructgpt/).

## What it changed
The industry bet on scale. Prompt engineering, few-shot examples, API-based LLM products, and the economics of tokens all
start here.

## Build a toy version
- Tokens and why they cost what they do: [GenAI 2](/problem-set/problems/genai/problem-2/).
- Serving economics (KV cache, batching, quantisation): [GenAI 14](/problem-set/problems/genai/problem-14/).

## Sources
- Kaplan et al., [Scaling Laws for Neural Language Models](https://arxiv.org/abs/2001.08361) (2020).
- Brown et al., [Language Models are Few-Shot Learners](https://arxiv.org/abs/2005.14165) (2020).
