# Problem 16 — Evals Harness: Agreement, Confidence Intervals, Paired Regression Gates, Synthetic QA, Judge Bias

**Week 10 · Medium-Hard · ~2.5h**

## Why it matters
Teams gate prompt and model changes on evals, and the interview follow-up is statistical: "how many examples do you
need?", "is a 2-point drop real?", "how do you know the LLM judge agrees with humans?" Most teams get this wrong and
ship regressions (or block good changes) on noise. This problem is the toolkit that makes eval numbers trustworthy.

## What you implement — `src/evals.py`
1. `cohen_kappa`: judge ↔ human agreement beyond chance (what you report when calibrating an LLM judge)
2. `bootstrap_ci`: uncertainty of a mean score (why 50 examples is rarely enough)
3. `regression_gate`: a PAIRED bootstrap on per-example deltas, failing on big drops or significant small ones
4. `generate_questions`: synthetic retrieval eval data with grounding, leakage and near-duplicate filters, robust to bad LLM output
5. `pairwise_judge`: A/B judging in both orders; position-inconsistent verdicts become ties

## Concepts
Inter-rater agreement (kappa vs raw accuracy) · bootstrap · paired vs unpaired tests (variance reduction) · statistical
vs practical significance · CI width ∝ 1/√n · synthetic data and its biases · answer leakage · position, verbosity and
self-preference bias in LLM judges · eval sets as code (versioned, reviewed)

<details><summary>Hint 1 — kappa</summary>

p_o = fraction of positions where the raters agree. p_e = Σ over labels of P(a=label)·P(b=label) from each rater's own
marginal counts (`collections.Counter`).
</details>

<details><summary>Hint 2 — bootstrap, vectorized</summary>

`idx = rng.integers(0, n, size=(n_resamples, n)); means = x[idx].mean(axis=1)`, then `np.quantile(means, [α/2, 1−α/2])`.
For the gate, bootstrap the per-example differences `candidate − baseline`, not the two means separately.
</details>

<details><summary>Hint 3 — judge bias</summary>

Order 1: (baseline, candidate), so the candidate wins if "B". Order 2: (candidate, baseline), so the candidate wins if "A".
Same winner both times = consistent.
</details>

## Interview drill
1. Your eval set has 200 items; the new prompt scores +1.5 points. Ship it? What would you compute first?
2. Why is a paired comparison more powerful here? When can't you pair?
3. Judge ↔ human kappa is 0.45. What does that mean, and what do you change (rubric, examples, model, pairwise)?
4. What goes wrong with purely synthetic eval sets, and how do you mix in production data safely (PII!)?
5. Design eval-gated CI for a prompt change: datasets, metrics, thresholds, cost, flakiness.

## Stretch
- A minimum-detectable-effect calculator: given baseline variance and n, which delta can you detect?
- Stratified reporting: per-language CIs (your 10 Indian languages) so a Telugu regression can't hide in the average.
- Run `generate_questions` against Ollama (`qwen3:4b`) on your GenAI 3 chunks and measure the filter's rejection rates.
