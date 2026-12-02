package tests

import (
	"os"
	"path/filepath"
	"testing"

	"devops/internal/check"
)

// copyDir copies the *.tf / *.tftest.hcl files of src into dst.
func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	os.MkdirAll(dst, 0o755)
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dst, e.Name()), b, 0o644)
	}
}

// TestTerraform runs fmt/init/validate/test on a temp copy of your module with the provided
// tests placed in its tests/ dir (terraform requires test files inside the module).
func TestTerraform(t *testing.T) {
	tf := check.Tool(t, "terraform")
	src := filepath.Join("..", "src", "modules", "workload-iam")
	mod := filepath.Join(t.TempDir(), "workload-iam")
	copyDir(t, src, mod)
	copyDir(t, "tf", filepath.Join(mod, "tests"))
	env := []string{"TF_IN_AUTOMATION=1"}

	if r := check.Run(t, mod, env, tf, "fmt", "-check", "-diff"); r.Code != 0 {
		t.Errorf("terraform fmt -check failed (run `terraform fmt` in src/modules/workload-iam):\n%s", r.Stdout)
	}
	check.MustRun(t, mod, env, tf, "init", "-backend=false", "-input=false")
	if r := check.Run(t, mod, env, tf, "validate", "-no-color"); r.Code != 0 {
		t.Fatalf("terraform validate failed:\n%s%s", r.Stdout, r.Stderr)
	}
	if r := check.Run(t, mod, env, tf, "test", "-no-color"); r.Code != 0 {
		t.Errorf("terraform test failed:\n%s%s", r.Stdout, r.Stderr)
	}
}
