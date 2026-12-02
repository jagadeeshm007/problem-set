"""An evals harness you can put in CI: agreement, uncertainty, regression gates, synthetic data, judge bias.

"We ran 50 examples and the new prompt scored 0.78 vs 0.76" is not evidence. This is the statistics and plumbing
that turn eval numbers into decisions.
"""
from __future__ import annotations

import json
from dataclasses import dataclass
from typing import Callable, Hashable, Sequence


def cohen_kappa(a: Sequence[Hashable], b: Sequence[Hashable]) -> float:
    """Agreement between two raters beyond chance: (p_o - p_e) / (1 - p_e). Works for any number of classes.
    Different lengths → ValueError. If p_e == 1 (both raters always used the same single label) return 1.0."""
    raise NotImplementedError  # TODO


def bootstrap_ci(scores: Sequence[float], *, n_resamples: int = 2000, alpha: float = 0.05, seed: int = 0) -> tuple[float, float]:
    """Percentile bootstrap confidence interval for the MEAN of scores (numpy Generator with `seed`)."""
    raise NotImplementedError  # TODO


@dataclass
class GateResult:
    passed: bool
    delta: float               # mean(candidate - baseline)
    ci: tuple[float, float]    # bootstrap CI of the paired mean difference
    reason: str


def regression_gate(baseline: Sequence[float], candidate: Sequence[float], *, max_drop: float = 0.02,
                    n_resamples: int = 2000, seed: int = 0) -> GateResult:
    """Per-example PAIRED comparison of the same eval set scored under baseline and candidate.
    Fail if delta < -max_drop (too big a drop) OR ci[1] < 0 (a statistically significant drop, however small).
    Different lengths → ValueError."""
    raise NotImplementedError  # TODO


@dataclass(frozen=True)
class EvalItem:
    question: str
    answer: str
    chunk_id: str


def generate_questions(chunks: dict[str, str], llm: Callable[[str], str], n_per_chunk: int = 3) -> list[EvalItem]:
    """Synthetic QA for retrieval evals. For each chunk (in dict order) prompt `llm` with a prompt that CONTAINS the
    chunk id and text and asks for n_per_chunk {"question", "answer"} pairs as a JSON list. Then keep only good items:
      - unparseable output / wrong shape → skip that chunk (never crash the pipeline)
      - grounded: the answer appears in the chunk text (case-insensitive)
      - no leakage: the question doesn't contain the answer (case-insensitive)
      - no near-duplicates: drop a question whose word-set Jaccard similarity with an already kept one is >= 0.8
    """
    raise NotImplementedError  # TODO


def pairwise_judge(judge: Callable[[str, str, str], str], items: Sequence[tuple[str, str, str]]) -> dict[str, float]:
    """items: (question, baseline_answer, candidate_answer). judge(q, first, second) returns "A" (first wins) or "B".
    Ask twice per item, in both orders. Consistent verdicts count as a win/loss for the candidate; inconsistent ones
    (position bias) count as a tie = 0.5. Returns {"candidate_win_rate": …, "consistency": fraction consistent}."""
    raise NotImplementedError  # TODO
