package logstat

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

func TestParseLine_Valid(t *testing.T) {
	got, err := ParseLine("2026-03-01T10:00:00Z level=INFO method=GET path=/api/users status=200 latency=120ms")
	if err != nil {
		t.Fatal(err)
	}
	want := Entry{
		Time:  time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC),
		Level: "INFO", Method: "GET", Path: "/api/users", Status: 200, Latency: 120 * time.Millisecond,
	}
	if !got.Time.Equal(want.Time) {
		t.Errorf("Time = %v, want %v", got.Time, want.Time)
	}
	got.Time = want.Time
	if got != want {
		t.Errorf("ParseLine = %+v\nwant %+v", got, want)
	}
}

func TestParseLine_AnyOrderOptionalAndUnknownKeys(t *testing.T) {
	got, err := ParseLine("2026-03-01T10:00:00+02:00 latency=1.5s status=500 user=7 path=/x level=ERROR")
	if err != nil {
		t.Fatal(err)
	}
	if got.Method != "" || got.Status != 500 || got.Latency != 1500*time.Millisecond || got.Path != "/x" {
		t.Errorf("got %+v", got)
	}
	if got.Time.UTC().Hour() != 8 {
		t.Errorf("timezone offset not honoured: %v", got.Time)
	}
}

func TestParseLine_Malformed(t *testing.T) {
	const ok = "2026-03-01T10:00:00Z level=INFO path=/ status=200 latency=1ms"
	tests := map[string]string{
		"empty":           "",
		"garbage":         "this line is garbage",
		"bad time":        strings.Replace(ok, "2026-03-01T10:00:00Z", "yesterday", 1),
		"missing level":   strings.Replace(ok, "level=INFO ", "", 1),
		"missing path":    strings.Replace(ok, "path=/ ", "", 1),
		"missing status":  strings.Replace(ok, "status=200 ", "", 1),
		"missing latency": strings.Replace(ok, " latency=1ms", "", 1),
		"status not int":  strings.Replace(ok, "status=200", "status=OK", 1),
		"bad latency":     strings.Replace(ok, "latency=1ms", "latency=fast", 1),
		"no equals sign":  ok + " oops",
	}
	for name, line := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := ParseLine(line)
			if !errors.Is(err, ErrMalformed) {
				t.Errorf("ParseLine(%q) err = %v, want ErrMalformed", line, err)
			}
		})
	}
}

func TestPercentile(t *testing.T) {
	ms := func(ns ...int) []time.Duration {
		out := make([]time.Duration, len(ns))
		for i, n := range ns {
			out[i] = time.Duration(n) * time.Millisecond
		}
		return out
	}
	tests := []struct {
		in   []time.Duration
		p    float64
		want time.Duration
	}{
		{nil, 50, 0},
		{ms(7), 50, 7 * time.Millisecond},
		{ms(80, 120, 300), 50, 120 * time.Millisecond},
		{ms(80, 120, 300), 95, 300 * time.Millisecond},
		{ms(1, 2, 3, 4, 5, 6, 7, 8, 9, 10), 50, 5 * time.Millisecond},
		{ms(1, 2, 3, 4, 5, 6, 7, 8, 9, 10), 95, 10 * time.Millisecond},
		{ms(1, 2, 3, 4, 5, 6, 7, 8, 9, 10), 100, 10 * time.Millisecond},
	}
	for _, tc := range tests {
		if got := Percentile(tc.in, tc.p); got != tc.want {
			t.Errorf("Percentile(%v, %v) = %v, want %v", tc.in, tc.p, got, tc.want)
		}
	}
}

const sampleLog = `2026-03-01T10:00:00Z level=INFO method=GET path=/api/users status=200 latency=120ms
2026-03-01T10:00:01Z level=INFO method=GET path=/api/users status=200 latency=80ms
2026-03-01T10:00:02Z level=ERROR method=POST path=/api/orders status=500 latency=1.5s
this line is garbage
2026-03-01T10:00:03Z level=INFO method=GET path=/api/users status=200 latency=300ms

2026-03-01T10:00:04Z level=WARN method=GET path=/health status=200 latency=2ms
2026-03-01T10:00:05Z level=INFO method=POST path=/api/orders status=201 latency=250ms
`

func TestAnalyze(t *testing.T) {
	got, err := Analyze(strings.NewReader(sampleLog), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	want := Report{
		Total: 6, Errors: 1, Malformed: 1,
		Paths: []PathStats{
			{Path: "/api/users", Count: 3, P50: 120 * time.Millisecond, P95: 300 * time.Millisecond, Max: 300 * time.Millisecond},
			{Path: "/api/orders", Count: 2, Errors: 1, P50: 250 * time.Millisecond, P95: 1500 * time.Millisecond, Max: 1500 * time.Millisecond},
			{Path: "/health", Count: 1, P50: 2 * time.Millisecond, P95: 2 * time.Millisecond, Max: 2 * time.Millisecond},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Analyze =\n%+v\nwant\n%+v", got, want)
	}
}

func TestAnalyze_Since(t *testing.T) {
	since := time.Date(2026, 3, 1, 10, 0, 3, 0, time.UTC)
	got, err := Analyze(strings.NewReader(sampleLog), since)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 3 || got.Errors != 0 || got.Malformed != 1 {
		t.Errorf("Total=%d Errors=%d Malformed=%d, want 3 0 1", got.Total, got.Errors, got.Malformed)
	}
	var paths []string
	for _, p := range got.Paths {
		paths = append(paths, p.Path)
	}
	if want := []string{"/api/orders", "/api/users", "/health"}; !reflect.DeepEqual(paths, want) {
		t.Errorf("paths = %v, want %v (equal counts sort by path)", paths, want)
	}
}

func TestAnalyze_ReadError(t *testing.T) {
	boom := errors.New("boom")
	if _, err := Analyze(iotest.ErrReader(boom), time.Time{}); !errors.Is(err, boom) {
		t.Errorf("err = %v, want boom", err)
	}
}

func BenchmarkParseLine(b *testing.B) {
	line := "2026-03-01T10:00:00Z level=INFO method=GET path=/api/users status=200 latency=120ms"
	for b.Loop() {
		if _, err := ParseLine(line); err != nil {
			b.Fatal(err)
		}
	}
}
