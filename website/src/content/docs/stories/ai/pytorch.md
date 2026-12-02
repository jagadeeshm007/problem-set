---
title: "PyTorch (Meta AI, 2016–2017): deep learning that feels like normal Python"
description: "How PyTorch's define-by-run (eager) execution made deep learning models ordinary Python programs that are easy to write and debug, and why it became the dominant framework for AI research and LLMs."
lastReviewed: "2026-12-02"
sidebar:
  order: 2017.1
  label: "PyTorch · 2017"
---

:::tip[At a glance]
**Facebook AI Research (now Meta AI)** · public release January 2017 · *PyTorch: An Imperative Style, High-Performance Deep
Learning Library* (NeurIPS 2019, Paszke et al., including Soumith Chintala)
:::

## The problem
Popular frameworks of the mid-2010s asked you to first **build a static computation graph** and then run it. That was good
for optimisation but painful for research: debugging meant inspecting a graph rather than your code, and models with
dynamic structure (variable-length sequences, data-dependent control flow) were awkward to express.

## The key idea
**Define-by-run.** Build the graph implicitly as ordinary Python executes, and record operations for automatic
differentiation on the fly. The paper's summary: every aspect of PyTorch is a regular Python program, while still running
efficiently on GPUs. You can use `if`, loops, a debugger and `print` like in any other code.

```python
for x, y in data:
    loss = loss_fn(model(x), y)   # the graph is built as this line runs
    loss.backward()               # gradients via autograd
    opt.step(); opt.zero_grad()
```

## Trade-offs
- **Python overhead** and harder whole-program optimisation, later addressed with tracing and compilers (TorchScript, `torch.compile`).
- **Deployment** to non-Python environments needed extra tooling.

## What it changed
Researchers moved to PyTorch quickly because experiments became easier; most influential models since, including the large
language models behind today's AI products, have been built with it. Other frameworks adopted eager execution by default.
In 2022 PyTorch moved to the vendor-neutral **PyTorch Foundation** under the Linux Foundation.

## Build a toy version
- Write the gradients by hand once, to appreciate autograd: [GenAI 18](/problem-set/problems/genai/problem-18/) (LoRA and InfoNCE in numpy).
- Attention in numpy: [GenAI 6](/problem-set/problems/genai/problem-6/).

## Sources
- Paszke et al., [PyTorch: An Imperative Style, High-Performance Deep Learning Library](https://arxiv.org/abs/1912.01703) (NeurIPS 2019).
