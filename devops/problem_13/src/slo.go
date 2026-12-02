// Package obs: SLO math, multi-window multi-burn-rate alerting (Google SRE Workbook ch. 5),
// and a tiny Prometheus metrics registry that writes the text exposition format.
package obs

import "time"

// ErrorBudget is the allowed "bad time" in a window: (1 - target) * window.
// ErrorBudget(0.999, 30 days) = 43m12s.
func ErrorBudget(target float64, window time.Duration) time.Duration {
	// TODO: implement
	return 0
}

// BurnRate is how fast the budget is being spent: errorRatio / (1 - target).
// A burn rate of 1 spends exactly the whole budget over the SLO window.
func BurnRate(errorRatio, target float64) float64 {
	// TODO: implement
	return 0
}

// BudgetRemaining returns the fraction of the error budget left after `bad` of `total` requests failed:
// 1 - (bad/total)/(1-target). It can be negative (budget blown). total == 0 → 1.
func BudgetRemaining(target float64, bad, total float64) float64 {
	// TODO: implement
	return 0
}

// Severity of an alert decision.
type Severity int

const (
	None Severity = iota
	Ticket
	Page
)

func (s Severity) String() string { return [...]string{"none", "ticket", "page"}[s] }

// Window is one multi-window burn-rate rule: alert if the burn rate over BOTH the long and the
// short window exceeds Burn.
type Window struct {
	Long, Short time.Duration
	Burn        float64
	Severity    Severity
}

// Policy is the SRE Workbook's recommended table for a 30-day SLO.
var Policy = []Window{
	{Long: time.Hour, Short: 5 * time.Minute, Burn: 14.4, Severity: Page},
	{Long: 6 * time.Hour, Short: 30 * time.Minute, Burn: 6, Severity: Page},
	{Long: 24 * time.Hour, Short: 2 * time.Hour, Burn: 3, Severity: Ticket},
	{Long: 72 * time.Hour, Short: 6 * time.Hour, Burn: 1, Severity: Ticket},
}

// Evaluate returns the highest severity whose rule fires. errorRatios maps a window length to the
// observed error ratio over that window (missing windows count as 0).
func Evaluate(errorRatios map[time.Duration]float64, target float64) Severity {
	// TODO: implement
	return None
}
