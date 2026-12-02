import pathlib
import sys

import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import gateway as gw  # noqa: E402


class FakeProvider:
    def __init__(self, name, prices, fail=None):
        self.name, self.prices, self.fail, self.calls = name, prices, list(fail or []), []

    def complete(self, model, prompt, max_tokens):
        self.calls.append((model, prompt))
        if self.fail:
            err = self.fail.pop(0)
            if err:
                raise err
        return gw.Response(text=f"{self.name}:{model}:{prompt[:10]}", model=model, provider=self.name,
                           input_tokens=gw.estimate_tokens(prompt), output_tokens=50)


class Clock:
    def __init__(self):
        self.t = 1000.0

    def __call__(self):
        return self.t


def make(providers=None, rpm=60, budget=10_000, embed=None, day=None):
    openai = FakeProvider("openai", {"gpt-small": (0.15, 0.60), "gpt-big": (2.5, 10.0)})
    claude = FakeProvider("anthropic", {"claude-haiku": (1.0, 5.0), "claude-sonnet": (3.0, 15.0)})
    provs = providers or [openai, claude]
    clock = Clock()
    g = gw.Gateway(provs, keys={"k1": gw.KeyConfig(budget, rpm), "k2": gw.KeyConfig(budget, rpm)},
                   aliases={"fast": ["gpt-small", "claude-haiku"], "smart": ["claude-sonnet", "gpt-big"]},
                   clock=clock, day_clock=day or (lambda: "2026-12-02"), embed=embed)
    return g, clock, openai, claude


def test_estimate_tokens():
    assert gw.estimate_tokens("") == 1
    assert gw.estimate_tokens("abcd") == 1
    assert gw.estimate_tokens("abcde") == 2


def test_auth():
    g, *_ = make()
    with pytest.raises(gw.AuthError):
        g.complete(gw.Request("nope", "fast", "hi"))


def test_routing_and_cost():
    g, _, openai, claude = make()
    r = g.complete(gw.Request("k1", "fast", "x" * 400, max_tokens=100))
    assert (r.provider, r.model) == ("openai", "gpt-small")
    assert r.cost == pytest.approx(100 / 1000 * 0.15 + 50 / 1000 * 0.60)
    r2 = g.complete(gw.Request("k1", "claude-sonnet", "hello"))
    assert r2.provider == "anthropic"
    u = g.usage("k1")
    assert u.requests == 2 and u.tokens == 100 + 50 + 2 + 50
    assert u.cost == pytest.approx(r.cost + r2.cost)
    assert g.usage("k2").requests == 0


def test_fallback_on_retryable_errors():
    openai = FakeProvider("openai", {"gpt-small": (0.15, 0.6)}, fail=[gw.ProviderError("429 overloaded", retryable=True)])
    claude = FakeProvider("anthropic", {"claude-haiku": (1.0, 5.0)})
    g, *_ = make(providers=[openai, claude])
    r = g.complete(gw.Request("k1", "fast", "hello"))
    assert r.provider == "anthropic" and len(openai.calls) == 1


def test_non_retryable_error_is_raised():
    openai = FakeProvider("openai", {"gpt-small": (0.15, 0.6)}, fail=[gw.ProviderError("400 bad request", retryable=False)])
    claude = FakeProvider("anthropic", {"claude-haiku": (1.0, 5.0)})
    g, *_ = make(providers=[openai, claude])
    with pytest.raises(gw.ProviderError):
        g.complete(gw.Request("k1", "fast", "hello"))
    assert claude.calls == []


def test_all_providers_down():
    down = gw.ProviderError("503", retryable=True)
    openai = FakeProvider("openai", {"gpt-small": (0.15, 0.6)}, fail=[down])
    claude = FakeProvider("anthropic", {"claude-haiku": (1.0, 5.0)}, fail=[down])
    g, *_ = make(providers=[openai, claude])
    with pytest.raises(gw.GatewayError):
        g.complete(gw.Request("k1", "fast", "hello"))
    with pytest.raises(gw.GatewayError):
        g.complete(gw.Request("k1", "no-such-model", "hello"))


def test_budget():
    g, *_ = make(budget=500)
    g.complete(gw.Request("k1", "fast", "x" * 400, max_tokens=200))  # est 100+200 <= 500; actual 150 used
    with pytest.raises(gw.BudgetExceeded):
        g.complete(gw.Request("k1", "fast", "x" * 400, max_tokens=300))  # 150 + 100 + 300 > 500
    g.complete(gw.Request("k2", "fast", "x" * 400, max_tokens=300))       # other keys unaffected


def test_budget_resets_daily():
    day = {"d": "2026-12-02"}
    g, *_ = make(budget=300, day=lambda: day["d"])
    g.complete(gw.Request("k1", "fast", "x" * 400, max_tokens=150))
    with pytest.raises(gw.BudgetExceeded):
        g.complete(gw.Request("k1", "fast", "x" * 400, max_tokens=150))
    day["d"] = "2026-12-03"
    g.complete(gw.Request("k1", "fast", "x" * 400, max_tokens=150))


def test_rate_limit():
    g, clock, *_ = make(rpm=3)
    for _ in range(3):
        g.complete(gw.Request("k1", "fast", "hi"))
    with pytest.raises(gw.RateLimited) as ei:
        g.complete(gw.Request("k1", "fast", "hi"))
    assert ei.value.retry_after == pytest.approx(20.0)
    g.complete(gw.Request("k2", "fast", "hi"))  # per-key buckets
    clock.t += 20
    g.complete(gw.Request("k1", "fast", "hi"))


def bag_embed(text):
    vocab = ["show", "daily", "active", "users", "chart", "revenue", "weekly", "by", "city"]
    words = text.lower().replace("?", "").split()
    return [float(words.count(v)) for v in vocab]


def test_semantic_cache():
    g, _, openai, _ = make(embed=bag_embed)
    a = g.complete(gw.Request("k1", "fast", "show daily active users chart"))
    b = g.complete(gw.Request("k1", "fast", "Show  daily active users chart?"))  # same meaning
    assert b.cached and b.cost == 0 and b.text == a.text
    c = g.complete(gw.Request("k1", "fast", "weekly revenue by city"))
    assert not c.cached
    d = g.complete(gw.Request("k1", "smart", "show daily active users chart"))  # different model: no hit
    assert not d.cached
    assert len(openai.calls) == 2
    u = g.usage("k1")
    assert u.cache_hits == 1 and u.requests == 4
