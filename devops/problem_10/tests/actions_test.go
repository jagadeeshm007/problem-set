package tests

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"devops/internal/check"
)

func wf(t *testing.T, name string) check.Obj {
	t.Helper()
	objs := check.LoadYAML(t, "../src/.github/workflows/"+name)
	if len(objs) != 1 {
		t.Fatalf("%s: want exactly one YAML document", name)
	}
	return objs[0]
}

func raw(t *testing.T, name string) string {
	b, err := os.ReadFile("../src/.github/workflows/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// steps returns every step's `uses` across all jobs.
func uses(o check.Obj) []string {
	var out []string
	for _, j := range check.Map(o, "jobs") {
		for _, s := range check.List(j, "steps") {
			if u := check.Str(s, "uses"); u != "" {
				out = append(out, u)
			}
		}
	}
	return out
}

var pinned = regexp.MustCompile(`^[\w.-]+/[\w./-]+@[0-9a-f]{40}$`)

func checkPinned(t *testing.T, o check.Obj) {
	t.Helper()
	for _, u := range uses(o) {
		if strings.HasPrefix(u, "./") || strings.HasPrefix(u, "docker://") {
			continue
		}
		if !pinned.MatchString(u) {
			t.Errorf("%q must be pinned to a full 40-char commit SHA (supply-chain safety; add `# vX.Y.Z` as a comment)", u)
		}
	}
}

func TestCI_Triggers(t *testing.T) {
	ci := wf(t, "ci.yml")
	if fmt.Sprint(check.Get(ci, "on.push.branches")) != "[main]" {
		t.Error("run on push to main")
	}
	if check.Get(ci, "on.pull_request") == nil {
		t.Error("run on pull_request")
	}
	if strings.Contains(fmt.Sprint(check.Get(ci, "on")), "pull_request_target") {
		t.Error("never use pull_request_target for CI on untrusted code")
	}
	paths := fmt.Sprint(check.Get(ci, "on.pull_request.paths-ignore"))
	if !strings.Contains(paths, "**.md") {
		t.Error("skip docs-only changes: pull_request.paths-ignore ['**.md']")
	}
}

func TestCI_Hardening(t *testing.T) {
	ci := wf(t, "ci.yml")
	if p := check.Map(ci, "permissions"); len(p) != 1 || p["contents"] != "read" {
		t.Errorf("top-level permissions must be exactly {contents: read}, got %v", p)
	}
	if !strings.Contains(check.Str(ci, "concurrency.group"), "github.ref") || check.Str(ci, "concurrency.cancel-in-progress") != "true" {
		t.Error("concurrency: group per ref, cancel-in-progress: true")
	}
	checkPinned(t, ci)
	for name, j := range check.Map(ci, "jobs") {
		if n, ok := check.Int(j, "timeout-minutes"); !ok || n > 30 {
			t.Errorf("job %s: set timeout-minutes (<= 30)", name)
		}
	}
}

func TestCI_Jobs(t *testing.T) {
	ci := wf(t, "ci.yml")
	jobs := check.Map(ci, "jobs")
	for _, j := range []string{"lint", "test", "build"} {
		if jobs[j] == nil {
			t.Fatalf("missing job %q", j)
		}
	}
	test := jobs["test"]
	if fmt.Sprint(check.Get(test, "strategy.matrix.go")) != "[1.24 1.25]" && fmt.Sprint(check.Get(test, "strategy.matrix.go")) != "[1.24.x 1.25.x]" {
		t.Errorf("test matrix go versions = %v, want [1.24 1.25] (as strings!)", check.Get(test, "strategy.matrix.go"))
	}
	if !strings.Contains(raw(t, "ci.yml"), "'1.25'") && !strings.Contains(raw(t, "ci.yml"), `"1.25"`) && !strings.Contains(raw(t, "ci.yml"), "1.25.x") {
		t.Error("quote Go versions in YAML: 1.20 unquoted becomes the float 1.2!")
	}
	var run string
	for _, s := range check.List(test, "steps") {
		run += check.Str(s, "run") + "\n"
	}
	if !strings.Contains(run, "go test") || !strings.Contains(run, "-race") {
		t.Error("test job runs `go test -race ./...`")
	}
	if !strings.Contains(fmt.Sprint(check.Get(jobs["build"], "needs")), "test") || !strings.Contains(fmt.Sprint(check.Get(jobs["build"], "needs")), "lint") {
		t.Error("build needs lint and test")
	}
	if !strings.Contains(raw(t, "ci.yml"), "golangci") {
		t.Error("lint job uses golangci-lint")
	}
	if strings.Contains(raw(t, "ci.yml"), "push: true") {
		t.Error("CI builds the image but never pushes it (release.yml does)")
	}
}

func TestRelease(t *testing.T) {
	rel := wf(t, "release.yml")
	if fmt.Sprint(check.Get(rel, "on.push.tags")) != "[v*.*.*]" {
		t.Error("release runs on tags v*.*.*")
	}
	if check.Map(rel, "permissions") == nil || check.Str(rel, "permissions.contents") != "read" {
		t.Error("top-level permissions: contents read (grant more per job)")
	}
	checkPinned(t, rel)
	jobs := check.Map(rel, "jobs")
	b, d := jobs["build-push"], jobs["deploy"]
	if b == nil || d == nil {
		t.Fatal("need jobs build-push and deploy")
	}
	if check.Str(b, "permissions.packages") != "write" || check.Str(b, "permissions.id-token") != "write" {
		t.Error("build-push: packages write (GHCR) + id-token write (provenance/signing)")
	}
	txt := raw(t, "release.yml")
	for _, must := range []string{"ghcr.io", "docker/metadata-action", "docker/build-push-action", "provenance"} {
		if !strings.Contains(txt, must) {
			t.Errorf("release.yml should use %s", must)
		}
	}
	if !strings.Contains(fmt.Sprint(check.Get(d, "needs")), "build-push") {
		t.Error("deploy needs build-push")
	}
	if check.Str(d, "environment") != "production" && check.Str(d, "environment.name") != "production" {
		t.Error("deploy uses environment: production (required reviewers / protection rules)")
	}
	if check.Str(d, "permissions.id-token") != "write" || !strings.Contains(txt, "aws-actions/configure-aws-credentials") || !strings.Contains(txt, "role-to-assume") {
		t.Error("deploy authenticates to AWS with OIDC (id-token: write + configure-aws-credentials role-to-assume)")
	}
	for _, bad := range []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY"} {
		if strings.Contains(txt, bad) {
			t.Errorf("no long-lived keys (%s) in workflows: use OIDC", bad)
		}
	}
	if !strings.Contains(txt, "helm upgrade --install") || !strings.Contains(txt, "--atomic") {
		t.Error("deploy with `helm upgrade --install ... --atomic --wait` so failures roll back")
	}
	if !slices.ContainsFunc(check.List(d, "steps"), func(s any) bool {
		return strings.Contains(check.Str(s, "run"), "github.ref_name") || strings.Contains(check.Str(s, "run"), "steps.")
	}) &&
		!strings.Contains(txt, "github.ref_name") {
		t.Error("deploy the image tag that was just built (github.ref_name or build outputs)")
	}
}

func TestActionlint(t *testing.T) {
	al := check.Tool(t, "actionlint")
	if r := check.Run(t, "../src", nil, al, "-no-color"); r.Code != 0 {
		t.Errorf("actionlint:\n%s%s", r.Stdout, r.Stderr)
	}
}
