import math
import pathlib
import sys

import numpy as np
import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import inference as inf  # noqa: E402
from inference import Request  # noqa: E402

GiB = 1 << 30


def test_kv_cache_math():
    # Llama-3-8B-like: 32 layers, 8 KV heads (GQA), head_dim 128, fp16 → 128 KiB per token
    per_seq = inf.kv_cache_bytes(layers=32, kv_heads=8, head_dim=128, seq_len=8192)
    assert per_seq == 1 * GiB
    assert inf.kv_cache_bytes(layers=32, kv_heads=8, head_dim=128, seq_len=8192, batch=4, bytes_per_elem=1) == 2 * GiB
    # without GQA (32 KV heads) it is 4× bigger: the reason GQA exists
    assert inf.kv_cache_bytes(layers=32, kv_heads=32, head_dim=128, seq_len=8192) == 4 * GiB
    # 80 GB GPU, 16 GB of fp16 weights, 10% overhead
    assert inf.max_concurrent_sequences(gpu_bytes=80 * 10**9, weight_bytes=16 * 10**9, kv_bytes_per_seq=GiB) == 52
    assert inf.max_concurrent_sequences(gpu_bytes=24 * 10**9, weight_bytes=30 * 10**9, kv_bytes_per_seq=GiB) == 0


def test_paged_kv_allocator():
    c = inf.PagedKVCache(num_blocks=10, block_size=16)
    c.add("a", 20)  # 2 blocks
    c.add("b", 16)  # 1 block, full
    assert c.free_blocks == 7 and len(c.block_table("a")) == 2
    assert c.wasted_slots() == 12
    for _ in range(12):
        c.append_token("a")  # fills a's 2nd block exactly
    assert len(c.block_table("a")) == 2 and c.wasted_slots() == 0
    c.append_token("a")
    c.append_token("b")
    assert len(c.block_table("a")) == 3 and len(c.block_table("b")) == 2 and c.free_blocks == 5
    tables = c.block_table("a") + c.block_table("b")
    assert len(set(tables)) == len(tables), "a physical block was given to two sequences"
    with pytest.raises(inf.OutOfBlocks):
        c.add("big", 16 * 6)
    assert c.free_blocks == 5, "a failed add must not leak blocks"
    freed = set(c.block_table("a"))
    c.free("a")
    assert c.free_blocks == 8
    c.add("c", 48)
    assert set(c.block_table("c")) <= freed | set(range(10)) and c.free_blocks == 5


def test_simulate_tiny_by_hand():
    reqs = [Request("a", 0, 3), Request("b", 0, 1), Request("c", 1, 2)]
    # static, max_batch 2: a,b at 0; b done at 0, a at 2; c waits for the batch to drain → admitted at 3
    assert inf.simulate(reqs, 2, "static") == {"a": (0, 2), "b": (0, 0), "c": (3, 4)}
    # continuous: b's slot frees at step 1, c arrives at 1 → admitted at 1
    assert inf.simulate(reqs, 2, "continuous") == {"a": (0, 2), "b": (0, 0), "c": (1, 2)}
    # idle gap: nothing until step 5
    assert inf.simulate([Request("x", 5, 2)], 4, "continuous") == {"x": (5, 6)}


def test_continuous_batching_wins_on_skewed_lengths():
    reqs = [Request(f"r{i}", 0, 4 if i % 2 else 100) for i in range(32)]
    out = {p: inf.simulate(reqs, 8, p) for p in ("static", "continuous")}
    total = sum(r.output_tokens for r in reqs)
    span = {p: max(f for _, f in o.values()) + 1 for p, o in out.items()}
    tput = {p: total / s for p, s in span.items()}
    ttft = {p: np.mean([s for s, _ in o.values()]) for p, o in out.items()}
    assert span["static"] == 400
    assert tput["continuous"] >= 1.5 * tput["static"]
    assert ttft["continuous"] < ttft["static"]
    for p, o in out.items():
        assert all(f - s + 1 == next(r.output_tokens for r in reqs if r.id == i) for i, (s, f) in o.items()), p


def test_int8_per_channel_vs_per_tensor():
    rng = np.random.default_rng(0)
    w = rng.normal(0, 0.02, size=(64, 128)).astype(np.float32)
    w[7] *= 50  # one outlier output channel (common in real LLMs)
    w[9] = 0.0
    q, s = inf.quantize_int8(w, per_channel=True)
    assert q.dtype == np.int8 and s.shape == (64, 1) and np.abs(q).max() <= 127
    rec = inf.dequantize(q, s)
    assert np.all(np.abs(rec - w) <= s / 2 + 1e-7), "rounding error must be at most half a step per row"
    assert np.all(rec[9] == 0)
    qt, st = inf.quantize_int8(w, per_channel=False)
    assert st.shape == (1, 1)
    mse_c = np.mean((rec - w) ** 2)
    mse_t = np.mean((inf.dequantize(qt, st) - w) ** 2)
    assert mse_c * 20 < mse_t, "per-channel scales should crush the outlier problem"


def test_int4_groups():
    rng = np.random.default_rng(1)
    w = rng.normal(0, 0.02, size=(32, 256)).astype(np.float32)
    q, s = inf.quantize_int4(w, group_size=64)
    assert s.shape == (32, 4) and q.min() >= -7 and q.max() <= 7
    rec = inf.dequantize(q, s, group_size=64)
    rel = np.linalg.norm(rec - w) / np.linalg.norm(w)
    rel8 = np.linalg.norm(inf.dequantize(*inf.quantize_int8(w)) - w) / np.linalg.norm(w)
    assert 0.03 < rel < 0.2 and rel8 < rel


def test_speculative_preserves_target_distribution():
    rng = np.random.default_rng(42)
    p = np.array([[0.5, 0.2, 0.2, 0.1], [0.1, 0.1, 0.4, 0.4]])  # target at positions 0 and 1 (bonus)
    q = np.array([[0.1, 0.6, 0.2, 0.1]])  # a bad draft
    n = 40_000
    first = np.zeros(4)
    lengths = []
    for _ in range(n):
        x = int(rng.choice(4, p=q[0]))
        out = inf.speculative_step(p, q, [x], rng)
        assert 1 <= len(out) <= 2
        first[out[0]] += 1
        lengths.append(len(out))
    assert np.allclose(first / n, p[0], atol=0.012), f"first-token distribution {first / n} != target {p[0]}"
    accept = sum(min(p[0, i], q[0, i]) for i in range(4))  # theoretical acceptance rate = Σ min(p, q)
    assert abs((np.mean(lengths) - 1) - accept) < 0.015


def test_expected_tokens_and_cost():
    assert inf.expected_tokens_per_step(0.8, 4) == pytest.approx((1 - 0.8**5) / 0.2)
    assert inf.expected_tokens_per_step(1.0, 4) == pytest.approx(5)
    assert inf.expected_tokens_per_step(0.0, 4) == pytest.approx(1)
    c = inf.self_host_inr_per_million_tokens(gpu_inr_per_hour=250.0, tokens_per_second=2500.0, utilization=0.5)
    assert c == pytest.approx(250 / (2500 * 3600 * 0.5) * 1e6)
    assert math.isclose(c, 55.5555, rel_tol=1e-3)
