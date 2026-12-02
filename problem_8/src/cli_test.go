package logstat

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type runResult struct {
	code           int
	stdout, stderr string
}

func run(stdin string, args ...string) runResult {
	var out, errb bytes.Buffer
	code := Run(args, strings.NewReader(stdin), &out, &errb)
	return runResult{code, out.String(), errb.String()}
}

const wantText = `total=6 errors=1 malformed=1
/api/users count=3 errors=0 p50=120ms p95=300ms max=300ms
/api/orders count=2 errors=1 p50=250ms p95=1.5s max=1.5s
/health count=1 errors=0 p50=2ms p95=2ms max=2ms
`

func TestRun_TextFromStdin(t *testing.T) {
	r := run(sampleLog)
	if r.code != 0 {
		t.Fatalf("exit %d, stderr: %s", r.code, r.stderr)
	}
	if r.stdout != wantText {
		t.Errorf("stdout =\n%s\nwant\n%s", r.stdout, wantText)
	}
}

func TestRun_Top(t *testing.T) {
	r := run(sampleLog, "-top", "1")
	want := "total=6 errors=1 malformed=1\n/api/users count=3 errors=0 p50=120ms p95=300ms max=300ms\n"
	if r.code != 0 || r.stdout != want {
		t.Errorf("exit %d stdout =\n%s\nwant\n%s", r.code, r.stdout, want)
	}
}

func TestRun_JSON(t *testing.T) {
	r := run(sampleLog, "-json")
	if r.code != 0 {
		t.Fatalf("exit %d, stderr: %s", r.code, r.stderr)
	}
	var got struct {
		Total     int `json:"total"`
		Errors    int `json:"errors"`
		Malformed int `json:"malformed"`
		Paths     []struct {
			Path   string `json:"path"`
			Count  int    `json:"count"`
			Errors int    `json:"errors"`
			P50    int64  `json:"p50_ms"`
			P95    int64  `json:"p95_ms"`
			Max    int64  `json:"max_ms"`
		} `json:"paths"`
	}
	dec := json.NewDecoder(strings.NewReader(r.stdout))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("stdout is not the expected JSON: %v\n%s", err, r.stdout)
	}
	if got.Total != 6 || got.Errors != 1 || got.Malformed != 1 || len(got.Paths) != 3 {
		t.Fatalf("got %+v", got)
	}
	if p := got.Paths[1]; p.Path != "/api/orders" || p.Count != 2 || p.Errors != 1 || p.P50 != 250 || p.P95 != 1500 || p.Max != 1500 {
		t.Errorf("paths[1] = %+v", p)
	}
}

func TestRun_FilesAndSince(t *testing.T) {
	dir := t.TempDir()
	lines := strings.SplitAfter(sampleLog, "\n")
	f1 := filepath.Join(dir, "a.log")
	f2 := filepath.Join(dir, "b.log")
	if err := os.WriteFile(f1, []byte(strings.Join(lines[:4], "")), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte(strings.Join(lines[4:], "")), 0o600); err != nil {
		t.Fatal(err)
	}

	if r := run("", f1, f2); r.code != 0 || r.stdout != wantText {
		t.Errorf("two files: exit %d stdout =\n%s", r.code, r.stdout)
	}
	r := run("", "-since", "2026-03-01T10:00:03Z", f1, f2)
	if r.code != 0 || !strings.HasPrefix(r.stdout, "total=3 errors=0 malformed=1\n") {
		t.Errorf("-since: exit %d stdout =\n%s", r.code, r.stdout)
	}
}

func TestRun_Errors(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
	}{
		{"unknown flag", []string{"-nope"}, 2},
		{"negative top", []string{"-top", "-1"}, 2},
		{"bad since", []string{"-since", "last tuesday"}, 2},
		{"missing file", []string{"/definitely/not/here.log"}, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := run(sampleLog, tc.args...)
			if r.code != tc.wantCode {
				t.Errorf("exit code = %d, want %d", r.code, tc.wantCode)
			}
			if r.stderr == "" {
				t.Error("expected a message on stderr")
			}
			if r.stdout != "" {
				t.Errorf("nothing should be written to stdout on error, got %q", r.stdout)
			}
		})
	}
}
