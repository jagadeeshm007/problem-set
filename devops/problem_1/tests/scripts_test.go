package tests

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"devops/internal/check"
)

func script(t *testing.T, name string) string {
	p, _ := filepath.Abs(filepath.Join("..", "src", name))
	if err := os.Chmod(p, 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestTriage_Output(t *testing.T) {
	r := check.Run(t, ".", nil, script(t, "triage.sh"), "access.log")
	if r.Code != 0 {
		t.Fatalf("exit %d, stderr: %s", r.Code, r.Stderr)
	}
	want := `requests=25
errors_5xx=7
error_rate=28.00%
top_ips:
  10.0.0.5 9
  10.0.0.7 6
  192.168.1.20 6
p50_ms=45
p95_ms=900
slowest=/api/reports 2345ms
`
	if r.Stdout != want {
		t.Errorf("output:\n%s\nwant:\n%s", r.Stdout, want)
	}
}

func TestTriage_Errors(t *testing.T) {
	if r := check.Run(t, ".", nil, script(t, "triage.sh")); r.Code != 2 || !strings.Contains(strings.ToLower(r.Stderr), "usage") {
		t.Errorf("no args: exit %d stderr %q, want 2 + usage", r.Code, r.Stderr)
	}
	if r := check.Run(t, ".", nil, script(t, "triage.sh"), "/nope/missing.log"); r.Code != 1 || r.Stderr == "" {
		t.Errorf("missing file: exit %d stderr %q, want 1 + message", r.Code, r.Stderr)
	}
}

func TestTriage_EmptyLog(t *testing.T) {
	f := filepath.Join(t.TempDir(), "empty.log")
	os.WriteFile(f, nil, 0o644)
	r := check.Run(t, ".", nil, script(t, "triage.sh"), f)
	if r.Code != 0 || !strings.HasPrefix(r.Stdout, "requests=0\nerrors_5xx=0\nerror_rate=0.00%\n") {
		t.Errorf("empty log: exit %d out %q (don't divide by zero)", r.Code, r.Stdout)
	}
}

func flaky(failures int) (*httptest.Server, *atomic.Int32) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if int(calls.Add(1)) <= failures {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(200)
	}))
	return srv, &calls
}

func TestHealthcheck_EventuallyHealthy(t *testing.T) {
	srv, calls := flaky(2)
	defer srv.Close()
	start := time.Now()
	r := check.Run(t, ".", nil, script(t, "healthcheck.sh"), srv.URL, "5", "1")
	if r.Code != 0 || strings.TrimSpace(r.Stdout) != "healthy after 3 attempt(s)" {
		t.Fatalf("exit %d stdout %q stderr %q", r.Code, r.Stdout, r.Stderr)
	}
	if calls.Load() != 3 {
		t.Errorf("server called %d times, want 3", calls.Load())
	}
	if !strings.Contains(r.Stderr, "attempt 1/5: status=503") || !strings.Contains(r.Stderr, "attempt 3/5: status=200") {
		t.Errorf("stderr should log every attempt, got:\n%s", r.Stderr)
	}
	if d := time.Since(start); d < 3*time.Second {
		t.Errorf("took %v: with delay 1 and backoff the waits are 1s + 2s", d)
	}
}

func TestHealthcheck_GivesUp(t *testing.T) {
	srv, calls := flaky(100)
	defer srv.Close()
	r := check.Run(t, ".", nil, script(t, "healthcheck.sh"), srv.URL, "2", "1")
	if r.Code != 1 || !strings.Contains(r.Stderr, "unhealthy after 2 attempts") || calls.Load() != 2 {
		t.Errorf("exit %d calls %d stderr %q", r.Code, calls.Load(), r.Stderr)
	}
}

func TestHealthcheck_ConnectionRefused(t *testing.T) {
	r := check.Run(t, ".", nil, script(t, "healthcheck.sh"), "http://127.0.0.1:1/", "1", "1")
	if r.Code != 1 || !strings.Contains(r.Stderr, "status=000") {
		t.Errorf("exit %d stderr %q, want 1 and status=000", r.Code, r.Stderr)
	}
}

func TestHealthcheck_BadArgs(t *testing.T) {
	for _, args := range [][]string{{}, {"http://x", "abc"}, {"http://x", "3", "-1"}} {
		if r := check.Run(t, ".", nil, script(t, "healthcheck.sh"), args...); r.Code != 2 {
			t.Errorf("args %v: exit %d, want 2", args, r.Code)
		}
	}
}

func TestScriptsUseStrictMode(t *testing.T) {
	for _, s := range []string{"triage.sh", "healthcheck.sh"} {
		b, _ := os.ReadFile(filepath.Join("..", "src", s))
		if !strings.Contains(string(b), "set -euo pipefail") {
			t.Errorf("%s must use `set -euo pipefail`", s)
		}
	}
	b, _ := os.ReadFile(filepath.Join("..", "src", "healthcheck.sh"))
	if !strings.Contains(string(b), "trap ") {
		t.Error("healthcheck.sh should clean up with `trap`")
	}
}
