// Package check holds small helpers shared by the devops problem tests:
// loading multi-document YAML, walking nested maps, running CLI tools, skipping
// when a tool is missing.
package check

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// Obj is a decoded YAML/JSON object.
type Obj = map[string]any

// LoadYAML decodes every document in every file matching the globs (relative to the test dir).
// Empty documents are skipped. Fails the test if nothing matched.
func LoadYAML(t *testing.T, globs ...string) []Obj {
	t.Helper()
	var files []string
	for _, g := range globs {
		m, _ := filepath.Glob(g)
		files = append(files, m...)
	}
	sort.Strings(files)
	if len(files) == 0 {
		t.Fatalf("no files match %v", globs)
	}
	var out []Obj
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, DecodeYAML(t, f, b)...)
	}
	return out
}

// DecodeYAML decodes a multi-document YAML stream.
func DecodeYAML(t *testing.T, name string, b []byte) []Obj {
	t.Helper()
	var out []Obj
	dec := yaml.NewDecoder(bytes.NewReader(b))
	for {
		var o Obj
		err := dec.Decode(&o)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("%s: invalid YAML: %v", name, err)
		}
		if o != nil {
			out = append(out, o)
		}
	}
	return out
}

// Find returns the first object with that kind (and name, if name != "").
func Find(objs []Obj, kind, name string) Obj {
	for _, o := range objs {
		if Str(o, "kind") == kind && (name == "" || Str(o, "metadata.name") == name) {
			return o
		}
	}
	return nil
}

// FindAll returns every object of a kind.
func FindAll(objs []Obj, kind string) []Obj {
	var out []Obj
	for _, o := range objs {
		if Str(o, "kind") == kind {
			out = append(out, o)
		}
	}
	return out
}

// MustFind fails the test if the object is missing.
func MustFind(t *testing.T, objs []Obj, kind, name string) Obj {
	t.Helper()
	o := Find(objs, kind, name)
	if o == nil {
		t.Fatalf("no %s named %q found", kind, name)
	}
	return o
}

// Get walks a dotted path. Numeric segments index into lists: "spec.containers.0.image".
func Get(o any, path string) any {
	cur := o
	for _, seg := range strings.Split(path, ".") {
		switch v := cur.(type) {
		case map[string]any:
			cur = v[seg]
		case []any:
			i, err := strconv.Atoi(seg)
			if err != nil || i < 0 || i >= len(v) {
				return nil
			}
			cur = v[i]
		default:
			return nil
		}
	}
	return cur
}

// Str returns Get as a string ("" if missing); numbers and bools are formatted.
func Str(o any, path string) string {
	switch v := Get(o, path).(type) {
	case nil:
		return ""
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}

// Int returns Get as an int (and false if missing or not a number).
func Int(o any, path string) (int, bool) {
	switch v := Get(o, path).(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case string:
		n, err := strconv.Atoi(v)
		return n, err == nil
	}
	return 0, false
}

// List returns Get as a list (nil if not a list).
func List(o any, path string) []any {
	l, _ := Get(o, path).([]any)
	return l
}

// Map returns Get as a map (nil if not a map).
func Map(o any, path string) Obj {
	m, _ := Get(o, path).(map[string]any)
	return m
}

// SubsetOf reports whether every key/value in sub is present in m.
func SubsetOf(sub, m Obj) bool {
	if len(sub) == 0 {
		return false
	}
	for k, v := range sub {
		if fmt.Sprint(m[k]) != fmt.Sprint(v) {
			return false
		}
	}
	return true
}

// Tool returns the path of a CLI tool (also looking in $GOPATH/bin) or skips the test.
func Tool(t *testing.T, name string) string {
	t.Helper()
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	if gp, err := exec.Command("go", "env", "GOPATH").Output(); err == nil {
		p := filepath.Join(strings.TrimSpace(string(gp)), "bin", name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	t.Skipf("%s not installed; skipping (see `make doctor` at the repo root)", name)
	return ""
}

// Result of running a command.
type Result struct {
	Stdout, Stderr string
	Code           int
}

// Run executes a command in dir with extra env vars and returns its output and exit code.
// It fails the test only if the command could not be started.
func Run(t *testing.T, dir string, env []string, name string, args ...string) Result {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("cannot run %s: %v", name, err)
		}
		code = ee.ExitCode()
	}
	return Result{out.String(), errb.String(), code}
}

// MustRun is Run that fails the test on a non-zero exit code.
func MustRun(t *testing.T, dir string, env []string, name string, args ...string) string {
	t.Helper()
	r := Run(t, dir, env, name, args...)
	if r.Code != 0 {
		t.Fatalf("%s %s failed (exit %d):\n%s%s", name, strings.Join(args, " "), r.Code, r.Stdout, r.Stderr)
	}
	return r.Stdout
}

// Quantity parses Kubernetes quantities into a base unit: CPU "500m" -> 0.5, "2" -> 2;
// memory "256Mi" -> 268435456, "1G" -> 1e9. ok is false for garbage.
func Quantity(s string) (v float64, ok bool) {
	s = strings.TrimSpace(s)
	units := []struct {
		suf string
		mul float64
	}{{"Ki", 1 << 10}, {"Mi", 1 << 20}, {"Gi", 1 << 30}, {"Ti", 1 << 40}, {"m", 1e-3}, {"k", 1e3}, {"M", 1e6}, {"G", 1e9}, {"T", 1e12}}
	mul := 1.0
	for _, u := range units {
		if strings.HasSuffix(s, u.suf) {
			s, mul = strings.TrimSuffix(s, u.suf), u.mul
			break
		}
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || s == "" {
		return 0, false
	}
	return f * mul, true
}
