package tests

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"devops/internal/check"
)

const glob = "../src/k8s/*.yaml"

func load(t *testing.T) []check.Obj { return check.LoadYAML(t, glob) }

func deployment(t *testing.T) (check.Obj, check.Obj) {
	objs := load(t)
	d := check.MustFind(t, objs, "Deployment", "orders")
	c := check.Map(d, "spec.template.spec.containers.0")
	if c == nil {
		t.Fatal("deployment has no containers")
	}
	return d, c
}

func TestAllObjectsInNamespaceWithLabels(t *testing.T) {
	for _, o := range load(t) {
		name := check.Str(o, "kind") + "/" + check.Str(o, "metadata.name")
		if check.Str(o, "metadata.namespace") != "orders" {
			t.Errorf("%s: metadata.namespace must be \"orders\"", name)
		}
		if fmt.Sprint(check.Map(o, "metadata.labels")["app.kubernetes.io/name"]) != "orders" {
			t.Errorf("%s: needs label app.kubernetes.io/name=orders", name)
		}
	}
}

func TestDeployment_RolloutSafety(t *testing.T) {
	d, _ := deployment(t)
	if n, _ := check.Int(d, "spec.replicas"); n < 3 {
		t.Errorf("replicas = %d, want >= 3 for HA", n)
	}
	if check.Str(d, "spec.strategy.type") != "RollingUpdate" {
		t.Error("strategy.type must be RollingUpdate")
	}
	if v := check.Str(d, "spec.strategy.rollingUpdate.maxUnavailable"); v != "0" {
		t.Errorf("maxUnavailable = %q, want 0 (never drop below desired capacity)", v)
	}
	if v := check.Str(d, "spec.strategy.rollingUpdate.maxSurge"); v == "" || v == "0" {
		t.Errorf("maxSurge = %q, must be > 0 when maxUnavailable is 0", v)
	}
	if n, ok := check.Int(d, "spec.minReadySeconds"); !ok || n < 5 {
		t.Error("set minReadySeconds (>= 5) so a pod must stay ready before it counts")
	}
	if n, ok := check.Int(d, "spec.revisionHistoryLimit"); !ok || n > 10 {
		t.Error("set revisionHistoryLimit (<= 10)")
	}
	sel := check.Map(d, "spec.selector.matchLabels")
	if !check.SubsetOf(sel, check.Map(d, "spec.template.metadata.labels")) {
		t.Errorf("selector %v must match the pod template labels", sel)
	}
}

func TestDeployment_Container(t *testing.T) {
	_, c := deployment(t)
	img := check.Str(c, "image")
	if !regexp.MustCompile(`^ghcr\.io/acme/orders:\d+\.\d+\.\d+(@sha256:[a-f0-9]{64})?$`).MatchString(img) {
		t.Errorf("image = %q, want ghcr.io/acme/orders:<semver> (never :latest)", img)
	}
	if p := check.Str(c, "ports.0.name"); p != "http" || check.Str(c, "ports.0.containerPort") != "8080" {
		t.Error("container port 8080 must be named \"http\"")
	}
	for _, r := range []string{"requests.cpu", "requests.memory", "limits.memory"} {
		if check.Str(c, "resources."+r) == "" {
			t.Errorf("resources.%s missing", r)
		}
	}
	if check.Str(c, "resources.limits.memory") != check.Str(c, "resources.requests.memory") {
		t.Error("set memory limit == request (memory isn't compressible; avoid overcommit OOM kills)")
	}
	if !strings.Contains(fmt.Sprint(check.Get(c, "env")), "GOMEMLIMIT") {
		t.Error("set GOMEMLIMIT (e.g. ~90% of the memory limit, via resourceFieldRef or a value) so the Go GC respects the container limit")
	}
}

func TestDeployment_Probes(t *testing.T) {
	_, c := deployment(t)
	if check.Str(c, "readinessProbe.httpGet.path") != "/readyz" || check.Str(c, "readinessProbe.httpGet.port") != "http" {
		t.Error("readinessProbe: httpGet /readyz on port name http")
	}
	if check.Str(c, "livenessProbe.httpGet.path") != "/healthz" {
		t.Error("livenessProbe: httpGet /healthz (must NOT check dependencies)")
	}
	if check.Str(c, "startupProbe.httpGet.path") == "" {
		t.Error("add a startupProbe so slow starts don't trip the liveness probe")
	}
}

func TestDeployment_GracefulShutdown(t *testing.T) {
	d, c := deployment(t)
	cmd := fmt.Sprint(check.Get(c, "lifecycle.preStop"))
	if !strings.Contains(cmd, "sleep") {
		t.Error("add a preStop sleep (e.g. `sleep: {seconds: 5}`) so endpoints are removed before SIGTERM")
	}
	if n, _ := check.Int(d, "spec.template.spec.terminationGracePeriodSeconds"); n < 15 {
		t.Errorf("terminationGracePeriodSeconds = %d; must cover preStop + in-flight requests", n)
	}
}

func TestDeployment_Security(t *testing.T) {
	d, c := deployment(t)
	pod := check.Map(d, "spec.template.spec")
	if check.Str(pod, "securityContext.runAsNonRoot") != "true" {
		t.Error("pod securityContext.runAsNonRoot: true")
	}
	if check.Str(pod, "securityContext.seccompProfile.type") != "RuntimeDefault" {
		t.Error("pod securityContext.seccompProfile.type: RuntimeDefault")
	}
	if check.Str(pod, "automountServiceAccountToken") != "false" {
		t.Error("automountServiceAccountToken: false (the app doesn't call the k8s API)")
	}
	if check.Str(pod, "serviceAccountName") != "orders" {
		t.Error("use a dedicated serviceAccountName: orders")
	}
	sc := check.Map(c, "securityContext")
	if check.Str(sc, "allowPrivilegeEscalation") != "false" || check.Str(sc, "readOnlyRootFilesystem") != "true" {
		t.Error("container securityContext: allowPrivilegeEscalation false, readOnlyRootFilesystem true")
	}
	if fmt.Sprint(check.Get(sc, "capabilities.drop")) != "[ALL]" {
		t.Error("container securityContext.capabilities.drop: [ALL]")
	}
}

func TestDeployment_SpreadAndConfig(t *testing.T) {
	d, c := deployment(t)
	spread := fmt.Sprint(check.Get(d, "spec.template.spec.topologySpreadConstraints")) + fmt.Sprint(check.Get(d, "spec.template.spec.affinity"))
	if !strings.Contains(spread, "topology.kubernetes.io/zone") && !strings.Contains(spread, "kubernetes.io/hostname") {
		t.Error("spread replicas across zones/nodes (topologySpreadConstraints or podAntiAffinity)")
	}
	if check.Str(c, "envFrom.0.configMapRef.name") != "orders-config" {
		t.Error("load non-secret config with envFrom.configMapRef orders-config")
	}
	if !strings.Contains(fmt.Sprint(check.Get(c, "env")), "secretKeyRef") {
		t.Error("DB_PASSWORD must come from a secretKeyRef (Secret orders-db, managed outside git)")
	}
}

func TestNoSecretsInGit(t *testing.T) {
	if s := check.Find(load(t), "Secret", ""); s != nil {
		t.Error("don't commit Secret manifests; reference one created by External Secrets / Vault / sealed-secrets")
	}
}

func TestService(t *testing.T) {
	objs := load(t)
	d, _ := deployment(t)
	s := check.MustFind(t, objs, "Service", "orders")
	if !check.SubsetOf(check.Map(s, "spec.selector"), check.Map(d, "spec.template.metadata.labels")) {
		t.Error("Service selector must match the pod labels (otherwise: no endpoints)")
	}
	if check.Str(s, "spec.ports.0.targetPort") != "http" || check.Str(s, "spec.ports.0.port") != "80" {
		t.Error("Service port 80 -> targetPort \"http\"")
	}
	if typ := check.Str(s, "spec.type"); typ != "" && typ != "ClusterIP" {
		t.Error("internal service: ClusterIP")
	}
	check.MustFind(t, objs, "ConfigMap", "orders-config")
	check.MustFind(t, objs, "ServiceAccount", "orders")
}

func TestPDB(t *testing.T) {
	p := check.MustFind(t, load(t), "PodDisruptionBudget", "orders")
	d, _ := deployment(t)
	if check.Str(p, "spec.minAvailable") == "" && check.Str(p, "spec.maxUnavailable") == "" {
		t.Error("set minAvailable or maxUnavailable")
	}
	if !check.SubsetOf(check.Map(p, "spec.selector.matchLabels"), check.Map(d, "spec.template.metadata.labels")) {
		t.Error("PDB selector must match the pods")
	}
}

func TestHPA(t *testing.T) {
	h := check.MustFind(t, load(t), "HorizontalPodAutoscaler", "orders")
	if check.Str(h, "apiVersion") != "autoscaling/v2" {
		t.Error("use autoscaling/v2")
	}
	if check.Str(h, "spec.scaleTargetRef.name") != "orders" || check.Str(h, "spec.scaleTargetRef.kind") != "Deployment" {
		t.Error("scaleTargetRef must point at Deployment orders")
	}
	minR, _ := check.Int(h, "spec.minReplicas")
	maxR, _ := check.Int(h, "spec.maxReplicas")
	if minR < 3 || maxR < minR*2 {
		t.Errorf("min/max = %d/%d; min >= 3 and max >= 2*min", minR, maxR)
	}
	if !strings.Contains(fmt.Sprint(check.Get(h, "spec.metrics")), "cpu") {
		t.Error("scale on CPU utilization")
	}
	if check.Get(h, "spec.behavior.scaleDown.stabilizationWindowSeconds") == nil {
		t.Error("set behavior.scaleDown.stabilizationWindowSeconds to avoid flapping")
	}
}

func TestNetworkPolicy(t *testing.T) {
	np := check.MustFind(t, load(t), "NetworkPolicy", "orders")
	if fmt.Sprint(check.Get(np, "spec.policyTypes")) != "[Ingress]" && !strings.Contains(fmt.Sprint(check.Get(np, "spec.policyTypes")), "Ingress") {
		t.Error("policyTypes must include Ingress")
	}
	from := fmt.Sprint(check.Get(np, "spec.ingress.0.from"))
	if !strings.Contains(from, "gateway") {
		t.Error("only allow ingress from pods labelled app.kubernetes.io/name=gateway")
	}
	if check.Str(np, "spec.ingress.0.ports.0.port") != "8080" && check.Str(np, "spec.ingress.0.ports.0.port") != "http" {
		t.Error("restrict to the app port")
	}
}

func TestKubeconform(t *testing.T) {
	kc := check.Tool(t, "kubeconform")
	files, _ := filepath.Glob(glob)
	args := append([]string{"-strict", "-summary", "-kubernetes-version", "1.33.0"}, files...)
	r := check.Run(t, ".", nil, kc, args...)
	if r.Code != 0 {
		t.Errorf("kubeconform found schema errors (needs network on first run to fetch schemas):\n%s%s", r.Stdout, r.Stderr)
	}
}
