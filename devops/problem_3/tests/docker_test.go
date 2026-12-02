package tests

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"devops/internal/check"
)

const image = "goprep-devops-p3:test"

func src() string { p, _ := filepath.Abs(filepath.Join("..", "src")); return p }

func dockerOK(t *testing.T) string {
	d := check.Tool(t, "docker")
	if r := check.Run(t, ".", nil, d, "info", "--format", "{{.ServerVersion}}"); r.Code != 0 {
		t.Skip("docker daemon not reachable")
	}
	return d
}

type inspect struct {
	Size   int64
	Config struct {
		User         string
		ExposedPorts map[string]any
		Labels       map[string]string
		Healthcheck  *struct{ Test []string }
		Entrypoint   []string
		Cmd          []string
	}
}

func buildAndInspect(t *testing.T) inspect {
	t.Helper()
	d := dockerOK(t)
	check.MustRun(t, src(), []string{"DOCKER_BUILDKIT=1"}, d, "build", "-q", "-t", image, "--build-arg", "VERSION=1.2.3", ".")
	out := check.MustRun(t, ".", nil, d, "image", "inspect", image)
	var res []inspect
	if err := json.Unmarshal([]byte(out), &res); err != nil || len(res) != 1 {
		t.Fatalf("bad inspect output: %v", err)
	}
	return res[0]
}

func TestImage(t *testing.T) {
	img := buildAndInspect(t)

	t.Run("small (multi-stage, no toolchain)", func(t *testing.T) {
		if mb := float64(img.Size) / 1e6; mb > 30 {
			t.Errorf("image is %.1f MB, budget 30 MB: use a multi-stage build with a distroless/scratch/alpine final stage", mb)
		}
	})
	t.Run("non-root", func(t *testing.T) {
		u := img.Config.User
		if u == "" || u == "root" || u == "0" || strings.HasPrefix(u, "0:") {
			t.Errorf("USER = %q, must be a non-root user (e.g. 65532 / nonroot)", u)
		}
	})
	t.Run("exposes 8080", func(t *testing.T) {
		if _, ok := img.Config.ExposedPorts["8080/tcp"]; !ok {
			t.Error("EXPOSE 8080 missing")
		}
	})
	t.Run("OCI labels", func(t *testing.T) {
		if v := img.Config.Labels["org.opencontainers.image.version"]; v != "1.2.3" {
			t.Errorf("label org.opencontainers.image.version = %q, want 1.2.3 (from the VERSION build arg)", v)
		}
		if img.Config.Labels["org.opencontainers.image.source"] == "" {
			t.Error("label org.opencontainers.image.source missing")
		}
	})
	t.Run("healthcheck", func(t *testing.T) {
		if img.Config.Healthcheck == nil || len(img.Config.Healthcheck.Test) == 0 {
			t.Error("HEALTHCHECK missing (hint: the binary supports -healthcheck)")
		}
	})
	t.Run("exec-form entrypoint", func(t *testing.T) {
		all := strings.Join(append(img.Config.Entrypoint, img.Config.Cmd...), " ")
		if strings.HasPrefix(all, "/bin/sh -c") {
			t.Error("use the exec form ENTRYPOINT [\"/orders\"] so the app is PID 1 and receives SIGTERM")
		}
	})
}

func TestContainerRuns(t *testing.T) {
	d := dockerOK(t)
	buildAndInspect(t)
	id := strings.TrimSpace(check.MustRun(t, ".", nil, d, "run", "-d", "--rm", "-p", "127.0.0.1::8080", "--read-only", "--cap-drop=ALL", image))
	t.Cleanup(func() { check.Run(t, ".", nil, d, "rm", "-f", id) })
	port := strings.TrimSpace(check.MustRun(t, ".", nil, d, "port", id, "8080/tcp"))
	port = port[strings.LastIndex(port, ":")+1:]
	base := "http://127.0.0.1:" + port

	var body string
	deadline := time.Now().Add(15 * time.Second)
	for {
		resp, err := http.Get(base + "/version")
		if err == nil {
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			body = string(b)
			break
		}
		if time.Now().After(deadline) {
			logs := check.Run(t, ".", nil, d, "logs", id)
			t.Fatalf("container never answered: %v\nlogs:\n%s%s", err, logs.Stdout, logs.Stderr)
		}
		time.Sleep(200 * time.Millisecond)
	}
	if body != "1.2.3" {
		t.Errorf("/version = %q, want 1.2.3 (bake it in with -ldflags \"-X main.version=$VERSION\")", body)
	}
	resp, err := http.Get(base + "/whoami")
	if err == nil {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if uid, _ := strconv.Atoi(string(b)); uid == 0 {
			t.Error("process runs as uid 0")
		}
	}
	// Graceful stop: SIGTERM must reach the Go process (exec form), so stop is fast.
	start := time.Now()
	check.MustRun(t, ".", nil, d, "stop", "-t", "8", id)
	if el := time.Since(start); el > 6*time.Second {
		t.Errorf("docker stop took %v: SIGTERM is not reaching the app", el)
	}
}

func TestDockerignore(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(src(), ".dockerignore"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, must := range []string{".git", "compose.yaml", "*.md"} {
		if !strings.Contains(s, must) {
			t.Errorf(".dockerignore should exclude %q", must)
		}
	}
}

func TestCompose(t *testing.T) {
	d := dockerOK(t)
	r := check.Run(t, src(), []string{"POSTGRES_PASSWORD=test-only"}, d, "compose", "-f", "compose.yaml", "config", "--format", "json")
	if r.Code != 0 {
		t.Fatalf("docker compose config failed:\n%s", r.Stderr)
	}
	var cfg check.Obj
	json.Unmarshal([]byte(r.Stdout), &cfg)

	app, db := check.Map(cfg, "services.app"), check.Map(cfg, "services.db")
	if app == nil || db == nil {
		t.Fatal("need services `app` and `db`")
	}
	if check.Get(app, "build") == nil {
		t.Error("app must be built from the local Dockerfile")
	}
	if img := check.Str(db, "image"); !strings.HasPrefix(img, "postgres:17") {
		t.Errorf("db image = %q, want a pinned postgres:17.x tag", img)
	}
	if hc := fmt.Sprint(check.Get(db, "healthcheck.test")); !strings.Contains(hc, "pg_isready") {
		t.Errorf("db healthcheck should use pg_isready, got %s", hc)
	}
	if c := check.Str(app, "depends_on.db.condition"); c != "service_healthy" {
		t.Errorf("app.depends_on.db.condition = %q, want service_healthy", c)
	}
	if env := check.Str(app, "environment.DATABASE_URL"); !strings.Contains(env, "@db:5432") {
		t.Errorf("DATABASE_URL = %q, should point at host db:5432", env)
	}
	if pw := check.Str(db, "environment.POSTGRES_PASSWORD"); pw != "test-only" {
		t.Errorf("POSTGRES_PASSWORD must come from the environment (${POSTGRES_PASSWORD}), not be hard-coded; got %q", pw)
	}
	if check.Map(cfg, "volumes") == nil || !strings.Contains(fmt.Sprint(check.Get(db, "volumes")), "/var/lib/postgresql/data") {
		t.Error("db data must live in a named volume mounted at /var/lib/postgresql/data")
	}
	if p := fmt.Sprint(check.Get(app, "ports")); !strings.Contains(p, "8080") {
		t.Errorf("app should publish 8080, got %s", p)
	}
	if rp := check.Str(app, "restart"); rp != "unless-stopped" && rp != "on-failure" {
		t.Errorf("app restart policy = %q", rp)
	}
	if strings.Contains(fmt.Sprint(check.Get(db, "ports")), "5432") {
		t.Error("don't publish the database port to the host; app reaches it on the compose network")
	}
}
