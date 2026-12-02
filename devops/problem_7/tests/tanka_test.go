package tests

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"devops/internal/check"

	"github.com/google/go-jsonnet"
)

func vm() *jsonnet.VM {
	v := jsonnet.MakeVM()
	v.Importer(&jsonnet.FileImporter{JPaths: []string{"../src/lib", "../src/vendor"}})
	return v
}

func eval(t *testing.T, snippet string) (check.Obj, error) {
	t.Helper()
	out, err := vm().EvaluateAnonymousSnippet("test.jsonnet", snippet)
	if err != nil {
		return nil, err
	}
	var o check.Obj
	return o, json.Unmarshal([]byte(out), &o)
}

func mustEval(t *testing.T, snippet string) check.Obj {
	t.Helper()
	o, err := eval(t, snippet)
	if err != nil {
		t.Fatalf("jsonnet error: %v", err)
	}
	return o
}

// manifests flattens nested objects the way Tanka does: anything with apiVersion+kind is a manifest.
func manifests(v any, out *[]check.Obj) {
	m, ok := v.(map[string]any)
	if !ok {
		return
	}
	if m["apiVersion"] != nil && m["kind"] != nil {
		*out = append(*out, m)
		return
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		manifests(m[k], out)
	}
}

// renderEnv evaluates environments/<env>/main.jsonnet and injects the namespace from spec.json (like `tk show`).
func renderEnv(t *testing.T, env string) []check.Obj {
	t.Helper()
	dir := filepath.Join("..", "src", "environments", env)
	out, err := vm().EvaluateFile(filepath.Join(dir, "main.jsonnet"))
	if err != nil {
		t.Fatalf("%s: %v", env, err)
	}
	var root any
	json.Unmarshal([]byte(out), &root)
	var objs []check.Obj
	manifests(root, &objs)

	b, _ := os.ReadFile(filepath.Join(dir, "spec.json"))
	var spec check.Obj
	json.Unmarshal(b, &spec)
	ns := check.Str(spec, "spec.namespace")
	for _, o := range objs {
		md := check.Map(o, "metadata")
		if md != nil && md["namespace"] == nil {
			md["namespace"] = ns
		}
	}
	return objs
}

func TestLib_New(t *testing.T) {
	o := mustEval(t, `(import 'app.libsonnet').new('api', 'ghcr.io/acme/api:1.0.0', replicas=2)`)
	d, s := check.Map(o, "deployment"), check.Map(o, "service")
	if check.Str(d, "apiVersion") != "apps/v1" || check.Str(d, "kind") != "Deployment" || check.Str(d, "metadata.name") != "api" {
		t.Fatalf("deployment = %v", d)
	}
	if n, _ := check.Int(d, "spec.replicas"); n != 2 {
		t.Errorf("replicas = %d", n)
	}
	labels := check.Map(d, "spec.template.metadata.labels")
	if labels["app.kubernetes.io/name"] != "api" || !check.SubsetOf(check.Map(d, "spec.selector.matchLabels"), labels) {
		t.Errorf("pod labels %v / selector %v", labels, check.Get(d, "spec.selector.matchLabels"))
	}
	c := check.Map(d, "spec.template.spec.containers.0")
	if check.Str(c, "name") != "api" || check.Str(c, "image") != "ghcr.io/acme/api:1.0.0" || check.Str(c, "ports.0.containerPort") != "8080" {
		t.Errorf("container = %v", c)
	}
	if check.Str(s, "kind") != "Service" || !check.SubsetOf(check.Map(s, "spec.selector"), labels) || check.Str(s, "spec.ports.0.targetPort") != "8080" {
		t.Errorf("service = %v", s)
	}
}

func TestLib_ValidatesReplicas(t *testing.T) {
	_, err := eval(t, `(import 'app.libsonnet').new('api', 'img:1', replicas=0)`)
	if err == nil || !strings.Contains(err.Error(), "replicas") {
		t.Errorf("replicas=0 must fail with an error mentioning replicas (use `error` / assert), got %v", err)
	}
}

func TestLib_Mixins(t *testing.T) {
	o := mustEval(t, `
local app = import 'app.libsonnet';
app.new('api', 'img:1', port=9090)
+ app.withEnv({LOG_LEVEL: 'debug', REGION: 'ap-south-1'})
+ app.withEnv({FEATURE_X: 'on'})
+ app.withResources('250m', '256Mi')
+ app.withHPA(3, 9)`)
	c := check.Map(o, "deployment.spec.template.spec.containers.0")
	env := fmt.Sprint(check.Get(c, "env"))
	for _, want := range []string{"LOG_LEVEL", "debug", "REGION", "FEATURE_X"} {
		if !strings.Contains(env, want) {
			t.Errorf("env %s missing %s: withEnv must ADD, not replace (+: / super)", env, want)
		}
	}
	if check.Str(c, "resources.requests.cpu") != "250m" || check.Str(c, "resources.limits.memory") != "256Mi" {
		t.Errorf("resources = %v", check.Get(c, "resources"))
	}
	if check.Str(c, "ports.0.containerPort") != "9090" {
		t.Error("port parameter ignored")
	}
	h := check.Map(o, "hpa")
	if check.Str(h, "apiVersion") != "autoscaling/v2" || check.Str(h, "spec.minReplicas") != "3" ||
		check.Str(h, "spec.maxReplicas") != "9" || check.Str(h, "spec.scaleTargetRef.name") != "api" {
		t.Errorf("hpa = %v", h)
	}
	if check.Get(o, "deployment.spec.replicas") != nil {
		t.Error("withHPA should remove spec.replicas from the deployment (the HPA owns it)")
	}
}

func TestEnv_Dev(t *testing.T) {
	objs := renderEnv(t, "dev")
	d := check.MustFind(t, objs, "Deployment", "orders")
	if check.Str(d, "metadata.namespace") != "orders-dev" {
		t.Error("dev namespace (spec.json) must be orders-dev")
	}
	if n, _ := check.Int(d, "spec.replicas"); n != 1 {
		t.Errorf("dev replicas = %d, want 1", n)
	}
	if img := check.Str(d, "spec.template.spec.containers.0.image"); img != "ghcr.io/acme/orders:1.5.0-rc.1" {
		t.Errorf("dev image = %q", img)
	}
	if !strings.Contains(fmt.Sprint(check.Get(d, "spec.template.spec.containers.0.env")), "debug") {
		t.Error("dev LOG_LEVEL=debug")
	}
	if check.Find(objs, "HorizontalPodAutoscaler", "") != nil {
		t.Error("no HPA in dev")
	}
	check.MustFind(t, objs, "Service", "orders")
}

func TestEnv_Prod(t *testing.T) {
	objs := renderEnv(t, "prod")
	d := check.MustFind(t, objs, "Deployment", "orders")
	if check.Str(d, "metadata.namespace") != "orders-prod" {
		t.Error("prod namespace must be orders-prod")
	}
	c := check.Map(d, "spec.template.spec.containers.0")
	if check.Str(c, "image") != "ghcr.io/acme/orders:1.4.2" {
		t.Errorf("prod image = %q", check.Str(c, "image"))
	}
	if check.Str(c, "resources.requests.cpu") == "" || !strings.Contains(fmt.Sprint(check.Get(c, "env")), "info") {
		t.Error("prod needs resources and LOG_LEVEL=info")
	}
	h := check.MustFind(t, objs, "HorizontalPodAutoscaler", "orders")
	if check.Str(h, "spec.minReplicas") != "3" || check.Str(h, "spec.maxReplicas") != "10" {
		t.Errorf("prod hpa 3..10, got %v", check.Get(h, "spec"))
	}
	check.MustFind(t, objs, "Service", "orders")
}

func TestEnvironmentsReuseTheLibrary(t *testing.T) {
	for _, env := range []string{"dev", "prod"} {
		b, _ := os.ReadFile(filepath.Join("..", "src", "environments", env, "main.jsonnet"))
		s := string(b)
		if !strings.Contains(s, "app.libsonnet") || strings.Contains(s, "apps/v1") {
			t.Errorf("%s/main.jsonnet must build on app.libsonnet, not redefine raw manifests", env)
		}
	}
}
