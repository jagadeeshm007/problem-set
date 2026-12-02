package tests

import (
	"fmt"
	"strings"
	"testing"

	"devops/internal/check"
)

const chart = "../src/chart"

func render(t *testing.T, sets ...string) []check.Obj {
	t.Helper()
	helm := check.Tool(t, "helm")
	args := []string{"template", "shop", chart, "--namespace", "orders"}
	for _, s := range sets {
		args = append(args, "--set", s)
	}
	out := check.MustRun(t, ".", nil, helm, args...)
	return check.DecodeYAML(t, "helm template", []byte(out))
}

func TestLint(t *testing.T) {
	helm := check.Tool(t, "helm")
	if r := check.Run(t, ".", nil, helm, "lint", "--strict", chart); r.Code != 0 {
		t.Errorf("helm lint --strict failed:\n%s%s", r.Stdout, r.Stderr)
	}
}

func TestDefaults(t *testing.T) {
	objs := render(t)
	d := check.MustFind(t, objs, "Deployment", "shop-orders")
	if n, _ := check.Int(d, "spec.replicas"); n != 2 {
		t.Errorf("replicas = %d, want replicaCount (2)", n)
	}
	if img := check.Str(d, "spec.template.spec.containers.0.image"); img != "ghcr.io/acme/orders:1.4.2" {
		t.Errorf("image = %q, want tag defaulting to .Chart.AppVersion", img)
	}
	labels := check.Map(d, "metadata.labels")
	for k, v := range map[string]string{
		"app.kubernetes.io/name": "orders", "app.kubernetes.io/instance": "shop",
		"app.kubernetes.io/version": "1.4.2", "app.kubernetes.io/managed-by": "Helm", "helm.sh/chart": "orders-0.1.0",
	} {
		if fmt.Sprint(labels[k]) != v {
			t.Errorf("label %s = %v, want %s (put standard labels in _helpers.tpl)", k, labels[k], v)
		}
	}
	sel := check.Map(d, "spec.selector.matchLabels")
	if len(sel) != 2 || sel["app.kubernetes.io/name"] != "orders" || sel["app.kubernetes.io/instance"] != "shop" {
		t.Errorf("selector = %v: use ONLY name+instance (selectors are immutable; version labels would break upgrades)", sel)
	}
	c := check.Map(d, "spec.template.spec.containers.0")
	if check.Str(c, "resources.requests.cpu") != "100m" || check.Str(c, "resources.limits.memory") != "128Mi" {
		t.Error("render .Values.resources with toYaml")
	}
	if check.Str(c, "envFrom.0.configMapRef.name") != "shop-orders" {
		t.Error("envFrom the chart's ConfigMap")
	}
	if check.Str(c, "ports.0.containerPort") != "8080" {
		t.Error("containerPort from .Values.service.targetPort")
	}

	cm := check.MustFind(t, objs, "ConfigMap", "shop-orders")
	if check.Str(cm, "data.LOG_LEVEL") != "info" || check.Str(cm, "data.DB_HOST") != "postgres.orders.svc" {
		t.Errorf("ConfigMap data = %v", check.Map(cm, "data"))
	}
	svc := check.MustFind(t, objs, "Service", "shop-orders")
	if check.Str(svc, "spec.ports.0.port") != "80" || !check.SubsetOf(check.Map(svc, "spec.selector"), check.Map(d, "spec.template.metadata.labels")) {
		t.Error("Service must expose .Values.service.port and select the pods")
	}
	if check.Find(objs, "Ingress", "") != nil || check.Find(objs, "HorizontalPodAutoscaler", "") != nil {
		t.Error("Ingress and HPA must be off by default")
	}
}

func TestNameOverrideWhenReleaseContainsChartName(t *testing.T) {
	helm := check.Tool(t, "helm")
	out := check.MustRun(t, ".", nil, helm, "template", "orders", chart)
	objs := check.DecodeYAML(t, "helm", []byte(out))
	if check.Find(objs, "Deployment", "orders") == nil {
		t.Error("release named 'orders' should give fullname 'orders', not 'orders-orders' (standard fullname helper)")
	}
}

func TestOverrides(t *testing.T) {
	objs := render(t, "image.tag=2.0.0", "replicaCount=4", "config.LOG_LEVEL=debug")
	d := check.MustFind(t, objs, "Deployment", "shop-orders")
	if img := check.Str(d, "spec.template.spec.containers.0.image"); img != "ghcr.io/acme/orders:2.0.0" {
		t.Errorf("image = %q", img)
	}
	if n, _ := check.Int(d, "spec.replicas"); n != 4 {
		t.Errorf("replicas = %d", n)
	}
}

func TestConfigChecksumRollsPods(t *testing.T) {
	a := check.MustFind(t, render(t), "Deployment", "shop-orders")
	b := check.MustFind(t, render(t, "config.LOG_LEVEL=debug"), "Deployment", "shop-orders")
	ka := check.Map(a, "spec.template.metadata.annotations")["checksum/config"]
	kb := check.Map(b, "spec.template.metadata.annotations")["checksum/config"]
	if ka == nil || ka == kb {
		t.Error("add a checksum/config pod annotation (sha256sum of the configmap) so config changes roll the pods")
	}
}

func TestIngress(t *testing.T) {
	objs := render(t, "ingress.enabled=true", "ingress.host=orders.example.com")
	ing := check.MustFind(t, objs, "Ingress", "shop-orders")
	if check.Str(ing, "spec.ingressClassName") != "nginx" || check.Str(ing, "spec.rules.0.host") != "orders.example.com" {
		t.Errorf("ingress = %v", check.Get(ing, "spec"))
	}
	if check.Str(ing, "spec.rules.0.http.paths.0.backend.service.name") != "shop-orders" {
		t.Error("ingress backend must be the chart's Service")
	}
	if !strings.Contains(fmt.Sprint(check.Get(ing, "spec.rules.0.http.paths.0")), "Prefix") {
		t.Error("use pathType Prefix")
	}
}

func TestIngressRequiresHost(t *testing.T) {
	helm := check.Tool(t, "helm")
	r := check.Run(t, ".", nil, helm, "template", "shop", chart, "--set", "ingress.enabled=true")
	if r.Code == 0 || !strings.Contains(r.Stderr, "ingress.host") {
		t.Errorf("ingress.enabled without ingress.host must fail with a message mentioning ingress.host (use `required`); exit=%d", r.Code)
	}
}

func TestAutoscaling(t *testing.T) {
	objs := render(t, "autoscaling.enabled=true")
	d := check.MustFind(t, objs, "Deployment", "shop-orders")
	if check.Get(d, "spec.replicas") != nil {
		t.Error("when the HPA is on, omit spec.replicas, or every helm upgrade resets the HPA's scaling")
	}
	h := check.MustFind(t, objs, "HorizontalPodAutoscaler", "shop-orders")
	if check.Str(h, "apiVersion") != "autoscaling/v2" || check.Str(h, "spec.minReplicas") != "3" || check.Str(h, "spec.maxReplicas") != "10" {
		t.Errorf("hpa = %v", check.Get(h, "spec"))
	}
	if !strings.Contains(fmt.Sprint(check.Get(h, "spec.metrics")), "70") {
		t.Error("cpu target from .Values.autoscaling.targetCPUUtilizationPercentage")
	}
}

func TestSchemaRejectsBadValues(t *testing.T) {
	helm := check.Tool(t, "helm")
	for _, bad := range []string{"replicaCount=three", "replicaCount=-1", "image.pullPolicy=Sometimes"} {
		if r := check.Run(t, ".", nil, helm, "template", "shop", chart, "--set", bad); r.Code == 0 {
			t.Errorf("--set %s should be rejected by values.schema.json", bad)
		}
	}
}

func TestHelmTestHookAndNotes(t *testing.T) {
	helm := check.Tool(t, "helm")
	out := check.MustRun(t, ".", nil, helm, "template", "shop", chart)
	objs := check.DecodeYAML(t, "helm", []byte(out))
	found := false
	for _, o := range check.FindAll(objs, "Pod") {
		if check.Map(o, "metadata.annotations")["helm.sh/hook"] == "test" {
			found = true
		}
	}
	if !found {
		t.Error("templates/tests/test-connection.yaml: a Pod with annotation helm.sh/hook: test that curls the Service")
	}
	notes := check.MustRun(t, ".", nil, helm, "install", "shop", chart, "--dry-run=client", "--namespace", "orders")
	if !strings.Contains(notes, "NOTES:") || !strings.Contains(notes, "shop-orders") {
		t.Error("NOTES.txt should tell the user how to reach the service (mention the fullname)")
	}
}
