# Problem 6 — Attention from Scratch (numpy)

**GenAI Day 3 · Medium · ~1h15m**

## Why
"Explain self-attention" / "why divide by √d" / "what's a KV cache" / "why is context length quadratic" come up even in
applied GenAI interviews. Writing attention once with numpy makes them easy to answer, and it explains real
behaviors: long-context cost, causal decoding, and why the KV cache exists.

## What you implement — `src/attention.py`
`softmax` (stable, handles `-inf`), `causal_mask`, `attention` (batched, masked), `MultiHeadAttention`
(project → split heads → attend → merge → output projection), `sinusoidal_positions`, `layer_norm`.

## Concepts
Broadcasting & batched matmul (`@` on 4-D arrays) · `np.swapaxes` / `reshape` for heads · numerical stability ·
masking with `np.where(mask, scores, -inf)` · O(n²) memory/time · positional encodings (sinusoidal vs RoPE)

<details><summary>Hint — splitting heads</summary>

`(seq, d_model) → reshape(seq, h, d_head) → transpose(1, 0, 2)` gives `(h, seq, d_head)`.
Merge with the inverse: `transpose(1, 0, 2).reshape(seq, d_model)`.
</details>

## Interview drill
1. Why scale by √d_k? (dot-product variance grows with d → softmax saturates → vanishing gradients)
2. What does the KV cache store during generation, and how does it change per-token cost?
3. Multi-head vs multi-query vs grouped-query attention: what do MQA and GQA save?
4. Why is attention O(n²)? Name two ideas that reduce it (FlashAttention: same math, IO-aware; sparse/sliding window).
5. RoPE vs sinusoidal absolute positions: why do most modern LLMs use RoPE?

## Stretch
- Add a KV cache: generate token by token and check the outputs match the full causal forward pass.
- Implement grouped-query attention (n_kv_heads < n_heads).
