package tests

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"devops/internal/check"
)

// isolated git identity/config so your global config and hooks don't interfere
var gitEnv = []string{
	"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
	"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
	"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
	"GIT_EDITOR=true", "GIT_PAGER=cat",
}

type repo struct {
	t   *testing.T
	dir string
}

func newRepo(t *testing.T) *repo {
	r := &repo{t, t.TempDir()}
	r.git("init", "-q", "-b", "main")
	return r
}

func (r *repo) git(args ...string) string {
	r.t.Helper()
	return strings.TrimSpace(check.MustRun(r.t, r.dir, gitEnv, "git", args...))
}

func (r *repo) write(name, content string) {
	r.t.Helper()
	p := filepath.Join(r.dir, name)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *repo) commit(msg string, files ...string) string {
	r.t.Helper()
	for i := 0; i+1 < len(files); i += 2 {
		r.write(files[i], files[i+1])
		r.git("add", files[i])
	}
	r.git("commit", "-q", "--allow-empty", "-m", msg)
	return r.git("rev-parse", "HEAD")
}

func (r *repo) read(name string) string {
	b, _ := os.ReadFile(filepath.Join(r.dir, name))
	return string(b)
}

// solve runs your script for a scenario inside the repo and returns its stdout.
func (r *repo) solve(scenario string) string {
	r.t.Helper()
	p, _ := filepath.Abs(filepath.Join("..", "src", scenario+".sh"))
	os.Chmod(p, 0o755)
	res := check.Run(r.t, r.dir, gitEnv, p)
	if res.Code != 0 {
		r.t.Fatalf("%s.sh failed (exit %d)\nstdout: %s\nstderr: %s", scenario, res.Code, res.Stdout, res.Stderr)
	}
	return res.Stdout
}

func TestScenario01_AmendMessage(t *testing.T) {
	r := newRepo(t)
	r.commit("init", "README.md", "# app\n")
	before := r.git("rev-parse", "HEAD^{tree}")
	r.commit("fix: typo in ruadme", "README.md", "# app\nfixed\n")
	r.solve("01-amend-message")
	if msg := r.git("log", "-1", "--format=%s"); msg != "fix: typo in readme" {
		t.Errorf("HEAD message = %q", msg)
	}
	if n := r.git("rev-list", "--count", "HEAD"); n != "2" {
		t.Errorf("commit count = %s, want 2 (amend, don't add a commit)", n)
	}
	if r.git("rev-parse", "HEAD~1^{tree}") != before || r.read("README.md") != "# app\nfixed\n" {
		t.Error("content must not change")
	}
}

func TestScenario02_UndoCommitKeepChanges(t *testing.T) {
	r := newRepo(t)
	first := r.commit("init", "app.go", "package main\n")
	r.commit("WIP: debugging", "app.go", "package main\n// debug\n", "notes.txt", "todo\n")
	r.solve("02-undo-commit-keep-changes")
	if head := r.git("rev-parse", "HEAD"); head != first {
		t.Errorf("HEAD should be back at the first commit")
	}
	if r.read("app.go") != "package main\n// debug\n" || r.read("notes.txt") != "todo\n" {
		t.Error("the changes from the undone commit must still be in the working tree")
	}
}

func TestScenario03_RecoverDeletedBranch(t *testing.T) {
	r := newRepo(t)
	r.commit("init", "a.txt", "a\n")
	r.git("switch", "-q", "-c", "feature")
	r.commit("feature: add login", "login.go", "package login\n")
	lost := r.commit("feature: add logout", "logout.go", "package login\n")
	r.git("switch", "-q", "main")
	r.git("branch", "-q", "-D", "feature")
	r.solve("03-recover-deleted-branch")
	if got := r.git("rev-parse", "feature"); got != lost {
		t.Errorf("branch feature = %s, want %s (find it with git reflog)", got, lost)
	}
}

func TestScenario04_Squash(t *testing.T) {
	r := newRepo(t)
	base := r.commit("init", "main.go", "package main\n")
	r.commit("wip 1", "parser.go", "package main\n// v1\n")
	r.commit("wip 2", "parser.go", "package main\n// v2\n")
	r.commit("wip 3", "parser_test.go", "package main\n")
	tree := r.git("rev-parse", "HEAD^{tree}")
	r.solve("04-squash")
	if r.git("rev-parse", "HEAD~1") != base {
		t.Error("the 3 wip commits should become ONE commit on top of init")
	}
	if msg := r.git("log", "-1", "--format=%s"); msg != "feat: add parser" {
		t.Errorf("message = %q, want \"feat: add parser\"", msg)
	}
	if r.git("rev-parse", "HEAD^{tree}") != tree {
		t.Error("final content must be identical")
	}
}

func TestScenario05_CherryPickHotfix(t *testing.T) {
	r := newRepo(t)
	r.commit("init", "svc.go", "package svc\n")
	r.git("branch", "release/1.4")
	r.commit("feat: big new feature", "feature.go", "package svc\n")
	r.commit("hotfix: nil check in handler", "handler.go", "package svc\n// nil check\n")
	mainHead := r.git("rev-parse", "main")
	r.solve("05-cherry-pick-hotfix")
	if r.git("rev-parse", "main") != mainHead {
		t.Error("main must not change")
	}
	if msg := r.git("log", "-1", "--format=%s", "release/1.4"); msg != "hotfix: nil check in handler" {
		t.Errorf("release/1.4 HEAD = %q", msg)
	}
	files := r.git("ls-tree", "--name-only", "release/1.4")
	if !strings.Contains(files, "handler.go") || strings.Contains(files, "feature.go") {
		t.Errorf("release/1.4 should get ONLY the hotfix, files: %s", files)
	}
}

func TestScenario06_Bisect(t *testing.T) {
	r := newRepo(t)
	r.write("check.sh", "#!/bin/sh\ngrep -q 'timeout=30' config.ini\n")
	os.Chmod(filepath.Join(r.dir, "check.sh"), 0o755)
	r.git("add", "check.sh")
	r.commit("v0", "config.ini", "timeout=30\n")
	r.git("tag", "v1.0")
	var bad string
	for i := 1; i <= 40; i++ {
		content := fmt.Sprintf("timeout=30\n# rev %d\n", i)
		if i >= 27 {
			content = fmt.Sprintf("timeout=3\n# rev %d\n", i)
		}
		sha := r.commit(fmt.Sprintf("change %d", i), "config.ini", content)
		if i == 27 {
			bad = sha
		}
	}
	out := r.solve("06-bisect")
	if !strings.Contains(out, bad) {
		t.Errorf("your script must print the first bad commit %s; got:\n%s", bad, out)
	}
	if st := r.git("status", "--porcelain=v1", "-b"); !strings.HasPrefix(st, "## main") {
		t.Errorf("finish with `git bisect reset` so the repo is back on main, got %q", st)
	}
}

func TestScenario07_ResolveConflict(t *testing.T) {
	r := newRepo(t)
	r.commit("init", "config.yaml", "service: orders\ntimeout: 10s\nretries: 1\n")
	r.git("switch", "-q", "-c", "tune-timeout")
	r.commit("raise timeout", "config.yaml", "service: orders\ntimeout: 30s\nretries: 1\n")
	r.git("switch", "-q", "main")
	r.commit("more retries, lower timeout", "config.yaml", "service: orders\ntimeout: 5s\nretries: 3\n")
	r.solve("07-resolve-conflict")
	want := "service: orders\ntimeout: 30s\nretries: 3\n"
	if got := r.read("config.yaml"); got != want {
		t.Errorf("config.yaml =\n%s\nwant\n%s", got, want)
	}
	if parents := strings.Fields(r.git("log", "-1", "--format=%P")); len(parents) != 2 {
		t.Error("HEAD should be a merge commit of main and tune-timeout")
	}
	if st := r.git("status", "--porcelain"); st != "" {
		t.Errorf("working tree not clean: %q", st)
	}
}

func TestScenario08_PurgeSecret(t *testing.T) {
	r := newRepo(t)
	r.commit("init", "app.py", "print('hi')\n")
	r.commit("add config", ".env", "AWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY\n", "settings.py", "DEBUG=False\n")
	r.commit("feature", "feature.py", "x = 1\n")
	r.commit("docs", "README.md", "docs\n")
	r.solve("08-purge-secret")
	if strings.Contains(r.git("log", "--all", "-p"), "wJalrXUtnFEMI") {
		t.Error("the secret is still somewhere in history (check every branch and ref)")
	}
	files := r.git("ls-tree", "-r", "--name-only", "HEAD")
	for _, f := range []string{"app.py", "settings.py", "feature.py", "README.md"} {
		if !strings.Contains(files, f) {
			t.Errorf("%s must be preserved", f)
		}
	}
	if strings.Contains(files, ".env") {
		t.Error(".env must be gone")
	}
	if !strings.Contains(r.read(".gitignore"), ".env") {
		t.Error("add .env to .gitignore so it can't happen again")
	}
}
