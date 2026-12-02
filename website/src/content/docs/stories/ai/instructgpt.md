---
title: "InstructGPT and RLHF (OpenAI, 2022): teaching models to follow intent"
description: "How OpenAI used supervised fine-tuning and reinforcement learning from human feedback so a 1.3B-parameter model's answers were preferred over the 175B GPT-3's, and how that recipe led to chat assistants."
lastReviewed: "2026-12-02"
sidebar:
  order: 2022
  label: "InstructGPT & RLHF · 2022"
---

:::tip[At a glance]
**OpenAI** · *Training language models to follow instructions with human feedback* (Ouyang et al., March 2022)
:::

## The problem
Bigger language models were better at predicting text, **not** at doing what users asked. A model trained to continue
web text might ignore the instruction, make things up, or produce toxic output, because none of that conflicts with
"predict the next token". Scale alone did not produce helpfulness.

## The key idea
**Align the model with human preferences** in three steps:
1. **Supervised fine-tuning (SFT):** train on demonstrations of good responses written by labellers.
2. **Reward model:** labellers rank several model outputs for the same prompt; train a model to predict those rankings.
3. **Reinforcement learning from human feedback (RLHF):** optimise the language model against the reward model (with PPO),
   keeping it close to the original to avoid degenerate outputs.

The headline result: outputs from the **1.3B-parameter InstructGPT** were preferred by people over outputs from the
**175B GPT-3**, despite having **100× fewer parameters**. It also improved truthfulness and reduced toxic output.

## Trade-offs
- **Expensive human labelling** and an imperfect reward model that the policy can learn to exploit ("reward hacking").
- **Whose preferences?** Alignment reflects the labellers and guidelines chosen.
- An "alignment tax" on some benchmarks, which the paper mitigates by mixing in pre-training data.

## What it changed
The SFT → preference-tuning recipe made **chat assistants** possible: ChatGPT launched in November 2022, and every major
assistant since uses some form of preference tuning (RLHF, Constitutional AI / RLAIF, DPO and successors). It also made
**evaluation by human or model judges** a core engineering discipline.

## Build a toy version
- Judges, agreement (Cohen's kappa) and position bias: [GenAI 11](/problem-set/problems/genai/problem-11/), [GenAI 16](/problem-set/problems/genai/problem-16/).

## Sources
- Ouyang et al., [Training language models to follow instructions with human feedback](https://arxiv.org/abs/2203.02155) (2022).
