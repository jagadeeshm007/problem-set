# Problem 14 — LLM Inference Engineering: KV Cache, Paged Attention, Continuous Batching, Quantization, Speculative Decoding

**Week 9 · Hard · ~3h**

## Why it matters
"Why is our self-hosted model slow and expensive?" is an AI-infra interview staple, and the answer is arithmetic
plus four ideas that vLLM, TensorRT-LLM and SGLang are built on. Any gateway that routes between hosted APIs and
self-hosted models depends on these numbers. After this you can say *why* a 70B model needs 2 GPUs at 8k context, and
what batching buys.

## What you implement — `src/inference.py`
1. `kv_cache_bytes`, `max_concurrent_sequences`: the memory budget that caps your batch size
2. `PagedKVCache`: vLLM's block allocator (no contiguous reservation, near-zero fragmentation)
3. `simulate`: static vs continuous (iteration-level) batching on a decode-step clock
4. `quantize_int8` (per-tensor vs per-channel), `quantize_int4` (group-wise), `dequantize`
5. `speculative_step`: the accept/reject rule that keeps the target distribution exact; `expected_tokens_per_step`
6. `self_host_inr_per_million_tokens`: compare it with an API price per 1M tokens

## Concepts
Prefill (compute-bound) vs decode (memory-bandwidth-bound) · KV cache size = 2·layers·kv_heads·head_dim·bytes per
token · GQA/MQA · PagedAttention · continuous batching (Orca) · TTFT vs TPOT vs throughput · symmetric quantization,
outlier channels, group-wise int4 (GPTQ/AWQ) · speculative decoding (draft + verify, rejection sampling) · GPU cost
per token vs utilization

<details><summary>Hint 1 — paged cache</summary>

A free list (`list` of ids) + `dict[seq_id, list[int]]` + `dict[seq_id, n_tokens]`. Waste = Σ(blocks·block_size − tokens).
Check availability BEFORE popping blocks in `add`.
</details>

<details><summary>Hint 2 — simulator</summary>

Loop over `t` while anything is waiting or running. Keep `running: dict[id, finish_step]`. At the top of each step,
drop entries with finish < t, then admit per the policy and record (t, t + n − 1). Stop when all requests are done.
</details>

<details><summary>Hint 3 — speculative sampling</summary>

`r = rng.random(); if r < min(1, p[i][x] / q[i][x]): accept`. On reject: `resid = np.maximum(p[i] - q[i], 0);
resid /= resid.sum(); return out + [rng.choice(V, p=resid)]`. The proof that this is exact fits in 5 lines. Learn it.
</details>

## Interview drill
1. Why is decode memory-bound? What does that imply for batch size and for which GPU you buy?
2. Your p99 TTFT spikes when long prompts arrive. Why? (Prefill blocks decode; chunked prefill.)
3. Per-channel vs per-tensor quantization: what breaks with outliers, and why do LLMs have them?
4. When does speculative decoding NOT help? (Low acceptance, large batches already saturating compute.)
5. Self-host vs API: at what monthly token volume does a GPU pay off? Show the formula with your numbers.

## Stretch
- Add prefill cost to the simulator (prompt_tokens / chunk per step) and implement chunked prefill.
- Prefix caching: share blocks between sequences with the same system prompt (refcounts, copy-on-write).
- Run Ollama with `OLLAMA_NUM_PARALLEL=1` vs `4` and measure tokens/s, TTFT, and VRAM (`nvidia-smi`) with real models.
