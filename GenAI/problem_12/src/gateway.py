"""An LLM gateway: the service between your apps and model providers.
Auth, per-key token budgets, rate limits, model aliases with provider fallback, a semantic cache,
and cost accounting. (LiteLLM, Portkey, Kong AI Gateway and Vercel AI Gateway are productized versions.)"""

from __future__ import annotations

import math
from dataclasses import dataclass, field
from typing import Callable, Protocol


class GatewayError(Exception):
    pass


class AuthError(GatewayError):
    pass


class BudgetExceeded(GatewayError):
    pass


class RateLimited(GatewayError):
    def __init__(self, retry_after: float) -> None:
        super().__init__(f"rate limited, retry after {retry_after:.2f}s")
        self.retry_after = retry_after


class ProviderError(Exception):
    def __init__(self, message: str, retryable: bool) -> None:
        super().__init__(message)
        self.retryable = retryable


@dataclass
class Request:
    api_key: str
    model: str          # an alias ("fast", "smart") or a concrete model name
    prompt: str
    max_tokens: int = 256


@dataclass
class Response:
    text: str
    model: str
    provider: str
    input_tokens: int
    output_tokens: int
    cost: float = 0.0
    cached: bool = False


class Provider(Protocol):
    name: str
    # model -> (USD per 1K input tokens, USD per 1K output tokens)
    prices: dict[str, tuple[float, float]]

    def complete(self, model: str, prompt: str, max_tokens: int) -> Response: ...


def estimate_tokens(text: str) -> int:
    """Cheap pre-call estimate: ceil(len(text) / 4), minimum 1."""
    # TODO: implement
    return 0


@dataclass
class KeyConfig:
    daily_token_budget: int
    requests_per_minute: int


@dataclass
class Usage:
    requests: int = 0
    tokens: int = 0
    cost: float = 0.0
    cache_hits: int = 0


class Gateway:
    """complete(req) pipeline, in this order:
      1. auth: unknown api_key -> AuthError
      2. rate limit: token bucket per key, capacity = requests_per_minute, refilling rpm/60 per second (clock() in
         seconds). Empty -> RateLimited(retry_after = seconds until 1 token is available)
      3. semantic cache: if `embed` is set and a previous prompt for the SAME resolved model has cosine >= cache_threshold
         (exact normalized match always counts), return the cached Response with cached=True, cost=0, consuming NO budget
         (but counting a request and a cache hit)
      4. budget: tokens_used_today + estimate_tokens(prompt) + max_tokens > daily_token_budget -> BudgetExceeded
      5. routing: resolve aliases (aliases[alias] = [model, model...] in preference order; a concrete name = [name]);
         try each (model, provider that has it in .prices) in order; ProviderError(retryable=True) -> try the next;
         retryable=False -> raise it. Nothing worked -> GatewayError
      6. accounting: cost = in/1000*price_in + out/1000*price_out (actual tokens from the Response);
         tokens_used += input+output; requests += 1. Store the response in the cache.
    Budgets reset when the UTC day of day_clock() changes."""

    def __init__(self, providers: list[Provider], keys: dict[str, KeyConfig], aliases: dict[str, list[str]],
                 clock: Callable[[], float], day_clock: Callable[[], str] = lambda: "day-1",
                 embed: Callable[[str], list[float]] | None = None, cache_threshold: float = 0.95) -> None:
        # TODO: implement
        pass

    def complete(self, req: Request) -> Response:
        # TODO: implement
        raise GatewayError("not implemented")

    def usage(self, api_key: str) -> Usage:
        # TODO: implement
        return Usage()
