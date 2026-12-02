# Problem 13 — Observability & SLOs: Error Budgets, Burn-Rate Alerts, Prometheus Exposition

**DevOps Day 7 · Hard · ~2h**

## Why this one is for you
You keep golden-signal dashboards in Grafana and handle on-call. The step from on-call engineer to SRE is
**SLO-based alerting**: alerting on how fast the error budget burns instead of on CPU > 80%. Then you page on what
users feel, and you stop the 3am false alarms. Interviewers ask for the math ("99.9% over 30 days = how many minutes?",
"why 14.4?"). This problem drills it, then has you build the metrics side by hand so the Prometheus data model sticks.

## Part A — `src/slo.go`
`ErrorBudget`, `BurnRate`, `BudgetRemaining`, `Evaluate` (multi-window multi-burn-rate: a rule fires only when **both**
windows burn faster than its threshold, *strictly greater*).

## Part B — `src/metrics.go`
A mini Prometheus client: Counter (with labels), Gauge, Histogram, and `WriteText` in the exact exposition
format (sorting, escaping, cumulative buckets, `+Inf`). Concurrency-safe.

## Part C — `src/alerts.yaml`
A Prometheus rule file for the `orders` service with SLO 99.9%. Assume the counters
`http_requests_total{job="orders",code=~"5.."}` and `http_requests_total{job="orders"}`.
- Recording rules for the error ratio over **5m, 30m, 1h, 2h, 6h, 1d, 3d**, named exactly `job:slo_errors_per_request:ratio_rate<window>`
- 4 alerts implementing the policy table (14.4 & 6 → `severity: page`, 3 & 1 → `severity: ticket`), each `long and short`
- every alert has `annotations.summary` and `annotations.runbook_url`
(If you install `promtool`, the tests also run `promtool check rules`.)

## Concepts
SLI/SLO/SLA · error budgets & policies · burn rate · multi-window multi-burn-rate alerting · golden signals / RED / USE ·
Prometheus data model (metric names, labels, cardinality) · counter vs gauge vs histogram vs summary · `rate()` vs `irate()` ·
recording rules · histogram quantiles (`histogram_quantile`) and their error

<details><summary>Hint — why 14.4?</summary>

Spending 2% of a 30-day budget in 1 hour means burning 0.02 × 720h / 1h = **14.4×** the sustainable rate.
6× = 5% of the budget in 6h. The short window (1/12 of the long one) makes the alert reset quickly after recovery.
</details>

<details><summary>Hint — alert expression shape</summary>

```yaml
- alert: OrdersErrorBudgetBurnFast
  expr: |
    job:slo_errors_per_request:ratio_rate1h{job="orders"} > (14.4 * 0.001)
    and
    job:slo_errors_per_request:ratio_rate5m{job="orders"} > (14.4 * 0.001)
  for: 2m
  labels: {severity: page}
```
</details>

## Interview drill
1. Why are histograms usually better than summaries for latency SLOs across many pods?
2. What's high cardinality, and why does putting `user_id` in a label take Prometheus down?
3. Your p99 latency alert fires but the SLO burn alert doesn't. Who's right?
4. Logs vs metrics vs traces: what goes where? How do Loki and Tempo complement Prometheus?
5. The error budget is exhausted. What changes in how the team works this week? (error budget policy)
