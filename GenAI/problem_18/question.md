# Problem 18 — Fine-Tuning from First Principles: LoRA and Contrastive Embedding Training (numpy, hand-derived gradients)

**Week 10 · Medium-Hard · ~2.5h**

## Why it matters
"RAG vs fine-tuning?" comes up in every AI-engineer loop, and the strong answer knows what fine-tuning actually
changes. LoRA is how almost everyone fine-tunes now. Contrastive training is how retrieval models (the embedders behind
a vector index) are made and adapted to a domain: product vocabulary, internal jargon, Indian-language queries.
You'll derive both sets of gradients by hand and check them numerically, so you can explain backprop on a whiteboard.

## What you implement — `src/finetune.py`
1. `LoRALinear`: forward, backward (dA, dB only), step, merge, parameter count
2. `train_lora`: gradient descent on MSE; learns a rank-4 task update with ~9% of the parameters
3. `info_nce`: in-batch-negatives contrastive loss + gradients, numerically stable
4. `recall_at_1`, `train_projection`: train a linear adapter on frozen embeddings and lift held-out recall@1 from ~0.02 to ~0.9

## Concepts
Low-rank updates (why ΔW is low-rank in practice) · alpha/r scaling · B=0 init · merging adapters (no inference
cost) vs keeping them separate (multi-tenant adapters, S-LoRA) · QLoRA (4-bit base from GenAI 14 + LoRA) · chain rule
through matrix products · finite-difference gradient checking · InfoNCE / in-batch negatives · temperature · hard
negatives · overfitting with few pairs (train vs held-out)

<details><summary>Hint 1 — LoRA gradients</summary>

Let h = x Aᵀ (n, r), s = alpha/r, y = x Wᵀ + s·h Bᵀ, G = dL/dy (n, d_out).
dL/dB = s·Gᵀ h. dL/dh = s·G B, so dL/dA = (s·G B)ᵀ x. Check the shapes: (d_out, r) and (r, d_in).
</details>

<details><summary>Hint 2 — InfoNCE gradient</summary>

With p = softmax(logits) per row and labels I: dL/dlogits = (p − I)/n. Then logits = q dᵀ/T gives
dL/dq = (dL/dlogits) d / T and dL/dd = (dL/dlogits)ᵀ q / T.
</details>

<details><summary>Hint 3 — MSE gradient for train_lora</summary>

loss = mean((pred − Y)²) over ALL elements ⇒ G = 2(pred − Y)/pred.size.
</details>

## Interview drill
1. RAG vs fine-tuning vs prompting: decision table, with an LLM compliance judge as the example.
2. Why does LoRA work? What rank would you start with, and what does alpha do?
3. How do you serve 200 customer-specific LoRA adapters on one GPU?
4. Your domain embedder improves recall on the training queries but not on new ones. Diagnose.
5. Where do contrastive training pairs come from in production (click logs, synthetic questions from GenAI 16, hard-negative mining)?

## Stretch
- Add L2 normalization (cosine similarity) inside `train_projection` and derive its gradient.
- Symmetric InfoNCE (q→d and d→q), as CLIP does. Does held-out recall change?
- Hard-negative mining: for each query, add the top wrong document from the current model to the batch.
- Real thing: LoRA-tune a small model with Hugging Face PEFT on a free Colab GPU and compare to your numpy version.
