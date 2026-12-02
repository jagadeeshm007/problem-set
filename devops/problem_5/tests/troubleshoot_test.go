package tests

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"devops/internal/check"
)

func scenario(t *testing.T, file string) []check.Obj {
	return check.LoadYAML(t, "../src/broken/"+file)
}

func container(t *testing.T, objs []check.Obj, deploy string) check.Obj {
	t.Helper()
	d := check.MustFind(t, objs, "Deployment", deploy)
	return check.Map(d, "spec.template.spec.containers.0")
}

func TestScenario1_CrashLoop(t *testing.T) {
	objs := scenario(t, "01-crashloop.yaml")
	c := container(t, objs, "api")
	path := ""
	for _, m := range check.List(c, "volumeMounts") {
		if check.Str(m, "name") == "config" {
			path = check.Str(m, "mountPath")
		}
	}
	args := fmt.Sprint(check.Get(c, "args"))
	cfgFile := regexp.MustCompile(`(/\S+)/config\.yaml`).FindStringSubmatch(args)
	if cfgFile == nil || path != cfgFile[1] {
		t.Errorf("the app reads %s but the ConfigMap is mounted at %q", args, path)
	}
	if strings.Contains(fmt.Sprint(check.Get(c, "image")), "latest") {
		t.Error("don't 'fix' it by changing the image")
	}
}

func TestScenario2_ImagePull(t *testing.T) {
	c := container(t, scenario(t, "02-imagepull.yaml"), "web")
	if img := check.Str(c, "image"); img != "nginx:1.27-alpine" {
		t.Errorf("image = %q", img)
	}
}

func TestScenario3_Pending(t *testing.T) {
	objs := scenario(t, "03-pending.yaml")
	d := check.MustFind(t, objs, "Deployment", "report")
	if check.Map(d, "spec.template.spec.nodeSelector")["disktype"] != nil {
		t.Error("no node has disktype=ssd: remove the nodeSelector (or label a node on purpose)")
	}
	c := container(t, objs, "report")
	cpu, ok := check.Quantity(check.Str(c, "resources.requests.cpu"))
	if !ok || cpu > 2 || cpu < 0.5 {
		t.Errorf("cpu request = %q; it needs ~1 CPU and must fit on a 4-vCPU node with system overhead", check.Str(c, "resources.requests.cpu"))
	}
}

func TestScenario4_NoEndpoints(t *testing.T) {
	objs := scenario(t, "04-no-endpoints.yaml")
	d := check.MustFind(t, objs, "Deployment", "catalog")
	s := check.MustFind(t, objs, "Service", "catalog")
	if !check.SubsetOf(check.Map(s, "spec.selector"), check.Map(d, "spec.template.metadata.labels")) {
		t.Error("Service selector doesn't match the pod labels")
	}
	tp := check.Str(s, "spec.ports.0.targetPort")
	if tp != "http" && tp != "9000" {
		t.Errorf("targetPort %q doesn't reach the container port 9000 (prefer the name \"http\")", tp)
	}
	if check.Str(d, "spec.selector.matchLabels.app") != "catalog-api" {
		t.Error("fix the Service, not the Deployment selector (it's immutable on existing Deployments!)")
	}
}

func TestScenario5_Readiness(t *testing.T) {
	c := container(t, scenario(t, "05-readiness.yaml"), "frontend")
	p := check.Str(c, "readinessProbe.httpGet.port")
	if p != "http" && p != "80" {
		t.Errorf("probe port %q: the container listens on 80 (prefer the port name \"http\")", p)
	}
}

func TestScenario6_OOM(t *testing.T) {
	c := container(t, scenario(t, "06-oomkilled.yaml"), "billing")
	opts := ""
	for _, e := range check.List(c, "env") {
		if check.Str(e, "name") == "JAVA_OPTS" {
			opts = check.Str(e, "value")
		}
	}
	m := regexp.MustCompile(`-Xmx(\d+)([mMgG])`).FindStringSubmatch(opts)
	limit, ok := check.Quantity(check.Str(c, "resources.limits.memory"))
	if m == nil || !ok {
		t.Fatalf("need JAVA_OPTS with -Xmx and a memory limit (got %q / %q)", opts, check.Str(c, "resources.limits.memory"))
	}
	heap, _ := strconv.ParseInt(m[1], 10, 64)
	heap <<= 20
	if strings.EqualFold(m[2], "g") {
		heap <<= 10
	}
	if float64(heap) > 0.75*limit {
		t.Errorf("heap %dMiB > 75%% of limit %s", heap>>20, check.Str(c, "resources.limits.memory"))
	}
	if check.Str(c, "resources.requests.memory") != check.Str(c, "resources.limits.memory") {
		t.Error("keep memory request == limit")
	}
}

func TestScenario7_Ingress(t *testing.T) {
	objs := scenario(t, "07-ingress-404.yaml")
	ing := check.MustFind(t, objs, "Ingress", "shop")
	path := check.Map(ing, "spec.rules.0.http.paths.0")
	if check.Str(path, "pathType") != "Prefix" {
		t.Error("/api/products 404s because pathType Exact matches only /api")
	}
	port := check.Str(path, "backend.service.port.name") + check.Str(path, "backend.service.port.number")
	if port != "http" && port != "80" {
		t.Errorf("backend port %q doesn't exist on Service api (ports: http/80)", port)
	}
}

func TestScenario8_Rollout(t *testing.T) {
	d := check.MustFind(t, scenario(t, "08-rollout-stuck.yaml"), "Deployment", "worker")
	if check.Str(d, "spec.strategy.rollingUpdate.maxUnavailable") != "0" {
		t.Error("keep maxUnavailable 0 (zero downtime)...")
	}
	if s := check.Str(d, "spec.strategy.rollingUpdate.maxSurge"); s == "0" || s == "" {
		t.Error("...and allow surge > 0 so new pods can come up first")
	}
}

func TestDiagnosisWritten(t *testing.T) {
	b, err := os.ReadFile("../src/DIAGNOSIS.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	sections := regexp.MustCompile(`(?m)^## `).Split(s, -1)[1:]
	if len(sections) != 8 {
		t.Fatalf("keep the 8 '## ' sections, found %d", len(sections))
	}
	for i, sec := range sections {
		lines := strings.Count(strings.TrimSpace(sec), "\n")
		if lines < 3 {
			t.Errorf("section %d is too short: write the commands, root cause, fix and prevention", i+1)
		}
	}
	for _, cmd := range []string{"kubectl logs", "--previous", "kubectl describe", "endpoints", "kubectl get events", "rollout"} {
		if !strings.Contains(s, cmd) {
			t.Errorf("your diagnosis never mentions %q, a key command for these incidents", cmd)
		}
	}
}
