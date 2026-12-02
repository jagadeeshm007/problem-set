package tests

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"devops/internal/check"
	obs "devops/problem_13/src"
)

const day = 24 * time.Hour

func TestErrorBudget(t *testing.T) {
	tests := []struct {
		target float64
		window time.Duration
		want   time.Duration
	}{
		{0.999, 30 * day, 43*time.Minute + 12*time.Second},
		{0.99, 30 * day, 7*time.Hour + 12*time.Minute},
		{0.9999, 30 * day, 4*time.Minute + 19*time.Second + 200*time.Millisecond},
		{0.995, 7 * day, 50*time.Minute + 24*time.Second},
	}
	for _, tc := range tests {
		got := obs.ErrorBudget(tc.target, tc.window)
		if d := got - tc.want; d > time.Millisecond || d < -time.Millisecond {
			t.Errorf("ErrorBudget(%v, %v) = %v, want %v", tc.target, tc.window, got, tc.want)
		}
	}
}

func TestBurnRateAndRemaining(t *testing.T) {
	if got := obs.BurnRate(0.0144, 0.999); math.Abs(got-14.4) > 1e-9 {
		t.Errorf("BurnRate(1.44%%, 99.9%%) = %v, want 14.4", got)
	}
	if got := obs.BurnRate(0, 0.999); got != 0 {
		t.Errorf("BurnRate(0) = %v", got)
	}
	if got := obs.BudgetRemaining(0.999, 500, 1_000_000); math.Abs(got-0.5) > 1e-9 {
		t.Errorf("remaining = %v, want 0.5", got)
	}
	if got := obs.BudgetRemaining(0.999, 3000, 1_000_000); math.Abs(got-(-2)) > 1e-9 {
		t.Errorf("remaining = %v, want -2 (blown 3x)", got)
	}
	if got := obs.BudgetRemaining(0.999, 0, 0); got != 1 {
		t.Errorf("no traffic: remaining = %v, want 1", got)
	}
}

func TestEvaluate(t *testing.T) {
	const target = 0.999
	h := time.Hour
	tests := []struct {
		name   string
		ratios map[time.Duration]float64
		want   obs.Severity
	}{
		{"healthy", map[time.Duration]float64{h: 0.0001, 5 * time.Minute: 0.0002}, obs.None},
		{"fast burn pages", map[time.Duration]float64{h: 0.02, 5 * time.Minute: 0.03}, obs.Page},
		{"fast burn already recovered: no page", map[time.Duration]float64{h: 0.02, 5 * time.Minute: 0.0001}, obs.None},
		{"slow 6h burn pages", map[time.Duration]float64{6 * h: 0.007, 30 * time.Minute: 0.008}, obs.Page},
		{"3x over a day: ticket", map[time.Duration]float64{24 * h: 0.0035, 2 * h: 0.004}, obs.Ticket},
		{"1x over 3 days: ticket", map[time.Duration]float64{72 * h: 0.0011, 6 * h: 0.0012}, obs.Ticket},
		{"page beats ticket", map[time.Duration]float64{h: 0.02, 5 * time.Minute: 0.02, 72 * h: 0.002, 6 * h: 0.002}, obs.Page},
		{"exactly at threshold doesn't fire", map[time.Duration]float64{h: 0.0144, 5 * time.Minute: 0.0144}, obs.None},
	}
	for _, tc := range tests {
		if got := obs.Evaluate(tc.ratios, target); got != tc.want {
			t.Errorf("%s: Evaluate = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestExposition(t *testing.T) {
	r := obs.NewRegistry()
	reqs := r.Counter("http_requests_total", "Total HTTP requests.", "method", "code")
	reqs.Inc("GET", "200")
	reqs.Inc("GET", "200")
	reqs.Add(3, "POST", "500")
	reqs.Inc("GET", "404")
	inflight := r.Gauge("http_inflight_requests", "Requests being served.")
	inflight.Set(7)
	lat := r.Histogram("http_request_duration_seconds", "Request latency.", []float64{0.05, 0.1, 0.5})
	for _, v := range []float64{0.01, 0.07, 0.07, 0.3, 2} {
		lat.Observe(v)
	}
	odd := r.Counter("weird_total", `Has "quotes".`, "path")
	odd.Inc("a\"b\\c\nd")

	var sb strings.Builder
	if err := r.WriteText(&sb); err != nil {
		t.Fatal(err)
	}
	want := `# HELP http_inflight_requests Requests being served.
# TYPE http_inflight_requests gauge
http_inflight_requests 7
# HELP http_request_duration_seconds Request latency.
# TYPE http_request_duration_seconds histogram
http_request_duration_seconds_bucket{le="0.05"} 1
http_request_duration_seconds_bucket{le="0.1"} 3
http_request_duration_seconds_bucket{le="0.5"} 4
http_request_duration_seconds_bucket{le="+Inf"} 5
http_request_duration_seconds_sum 2.45
http_request_duration_seconds_count 5
# HELP http_requests_total Total HTTP requests.
# TYPE http_requests_total counter
http_requests_total{method="GET",code="200"} 2
http_requests_total{method="GET",code="404"} 1
http_requests_total{method="POST",code="500"} 3
# HELP weird_total Has "quotes".
# TYPE weird_total counter
weird_total{path="a\"b\\c\nd"} 1
`
	if sb.String() != want {
		t.Errorf("exposition mismatch.\n--- got ---\n%s--- want ---\n%s", sb.String(), want)
	}
}

func TestMetricsMisuse(t *testing.T) {
	r := obs.NewRegistry()
	c := r.Counter("x_total", "x", "a")
	mustPanic(t, "wrong label count", func() { c.Inc() })
	mustPanic(t, "negative counter add", func() { c.Add(-1, "v") })
	mustPanic(t, "duplicate registration", func() { r.Counter("x_total", "again") })
}

func mustPanic(t *testing.T, what string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s should panic", what)
		}
	}()
	f()
}

func TestMetricsConcurrent(t *testing.T) {
	r := obs.NewRegistry()
	c := r.Counter("c_total", "c", "k")
	h := r.Histogram("h", "h", []float64{1})
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			for range 500 {
				c.Inc(fmt.Sprint(i % 2))
				h.Observe(0.5)
			}
		})
	}
	wg.Go(func() {
		for range 50 {
			r.WriteText(&strings.Builder{})
		}
	})
	wg.Wait()
	var sb strings.Builder
	r.WriteText(&sb)
	if !strings.Contains(sb.String(), `c_total{k="0"} 5000`) || !strings.Contains(sb.String(), "h_count 10000") {
		t.Errorf("lost updates under concurrency:\n%s", sb.String())
	}
}

func TestAlertRules(t *testing.T) {
	doc := check.LoadYAML(t, "../src/alerts.yaml")[0]
	var records, alerts []check.Obj
	for _, g := range check.List(doc, "groups") {
		for _, r := range check.List(g, "rules") {
			if check.Str(r, "record") != "" {
				records = append(records, r.(check.Obj))
			}
			if check.Str(r, "alert") != "" {
				alerts = append(alerts, r.(check.Obj))
			}
		}
	}
	recorded := map[string]bool{}
	for _, r := range records {
		recorded[check.Str(r, "expr")] = true
		if !strings.Contains(check.Str(r, "record"), ":") {
			t.Errorf("recording rule %q should follow level:metric:operations naming", check.Str(r, "record"))
		}
	}
	for _, w := range []string{"5m", "30m", "1h", "2h", "6h", "1d", "3d"} {
		found := false
		for e := range recorded {
			if strings.Contains(e, "["+w+"]") {
				found = true
			}
		}
		if !found {
			t.Errorf("no recording rule computes the error ratio over [%s]", w)
		}
	}
	// each policy row = (long window, short window, burn factor, severity)
	need := []struct{ long, short, burn, sev string }{
		{"1h", "5m", "14.4", "page"}, {"6h", "30m", "6", "page"}, {"1d", "2h", "3", "ticket"}, {"3d", "6h", "1", "ticket"},
	}
	for _, n := range need {
		ok := false
		for _, a := range alerts {
			e := check.Str(a, "expr")
			if strings.Contains(e, "ratio_rate"+n.long) && strings.Contains(e, "ratio_rate"+n.short) &&
				strings.Contains(e, n.burn) && check.Str(a, "labels.severity") == n.sev {
				ok = true
			}
		}
		if !ok {
			t.Errorf("missing alert: burn %s over ratio_rate%s AND ratio_rate%s with severity %s", n.burn, n.long, n.short, n.sev)
		}
	}
	for _, a := range alerts {
		if !strings.Contains(check.Str(a, "expr"), " and ") {
			t.Errorf("alert %s: multi-window rules combine long AND short windows with `and`", check.Str(a, "alert"))
		}
		if check.Str(a, "annotations.summary") == "" || check.Str(a, "annotations.runbook_url") == "" {
			t.Errorf("alert %s needs annotations.summary and annotations.runbook_url", check.Str(a, "alert"))
		}
	}
}

func TestPromtool(t *testing.T) {
	pt := check.Tool(t, "promtool")
	if r := check.Run(t, ".", nil, pt, "check", "rules", "../src/alerts.yaml"); r.Code != 0 {
		t.Errorf("promtool check rules:\n%s%s", r.Stdout, r.Stderr)
	}
}
