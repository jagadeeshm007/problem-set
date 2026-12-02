package tests

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"devops/internal/check"
)

const repo = "https://github.com/acme/gitops.git"

func app(t *testing.T, file, name string) check.Obj {
	t.Helper()
	a := check.MustFind(t, check.LoadYAML(t, "../src/argocd/"+file), "Application", name)
	if check.Str(a, "apiVersion") != "argoproj.io/v1alpha1" || check.Str(a, "metadata.namespace") != "argocd" {
		t.Errorf("%s: apiVersion argoproj.io/v1alpha1, metadata.namespace argocd", name)
	}
	return a
}

func strs(v []any) []string {
	out := make([]string, len(v))
	for i, x := range v {
		out[i] = fmt.Sprint(x)
	}
	return out
}

func TestProject_LeastPrivilege(t *testing.T) {
	p := check.MustFind(t, check.LoadYAML(t, "../src/argocd/project.yaml"), "AppProject", "orders")
	if src := strs(check.List(p, "spec.sourceRepos")); !slices.Equal(src, []string{repo}) {
		t.Errorf("sourceRepos = %v, want only %s (never \"*\")", src, repo)
	}
	dests := check.List(p, "spec.destinations")
	if len(dests) == 0 {
		t.Fatal("no destinations")
	}
	for _, d := range dests {
		if check.Str(d, "namespace") != "orders-*" || check.Str(d, "server") != "https://kubernetes.default.svc" {
			t.Errorf("destination %v: only namespaces orders-* on the in-cluster server", d)
		}
	}
	wl := fmt.Sprint(check.Get(p, "spec.clusterResourceWhitelist"))
	if !strings.Contains(wl, "Namespace") || strings.Contains(wl, "*") {
		t.Errorf("clusterResourceWhitelist = %s: allow only Namespace at cluster scope", wl)
	}
}

func TestRootAppOfApps(t *testing.T) {
	a := app(t, "root-app.yaml", "root")
	if check.Str(a, "spec.source.repoURL") != repo || check.Str(a, "spec.source.path") != "argocd/apps" {
		t.Error("root app syncs the argocd/apps directory of the gitops repo")
	}
	if check.Str(a, "spec.destination.namespace") != "argocd" {
		t.Error("child Application objects live in the argocd namespace")
	}
	if check.Str(a, "spec.syncPolicy.automated.prune") != "true" || check.Str(a, "spec.syncPolicy.automated.selfHeal") != "true" {
		t.Error("root app: automated prune + selfHeal")
	}
}

func commonAppChecks(t *testing.T, a check.Obj, env string) {
	t.Helper()
	if check.Str(a, "spec.project") != "orders" {
		t.Error("use the orders AppProject, not default")
	}
	src := check.Map(a, "spec.source")
	if check.Str(src, "repoURL") != repo || check.Str(src, "path") != "charts/orders" {
		t.Errorf("source = %v: the chart at charts/orders in the gitops repo", src)
	}
	vf := strs(check.List(src, "helm.valueFiles"))
	if !slices.Equal(vf, []string{"values.yaml", "values-" + env + ".yaml"}) {
		t.Errorf("valueFiles = %v, want [values.yaml values-%s.yaml]", vf, env)
	}
	if check.Str(a, "spec.destination.namespace") != "orders-"+env || check.Str(a, "spec.destination.server") != "https://kubernetes.default.svc" {
		t.Errorf("destination = %v", check.Get(a, "spec.destination"))
	}
	if !slices.Contains(strs(check.List(a, "spec.syncPolicy.syncOptions")), "CreateNamespace=true") {
		t.Error("syncOptions: CreateNamespace=true")
	}
	if !slices.Contains(strs(check.List(a, "metadata.finalizers")), "resources-finalizer.argocd.argoproj.io") {
		t.Error("add the resources-finalizer so deleting the Application cleans up its resources")
	}
	if n, _ := check.Int(a, "spec.syncPolicy.retry.limit"); n < 3 || check.Str(a, "spec.syncPolicy.retry.backoff.duration") == "" {
		t.Error("syncPolicy.retry with limit >= 3 and a backoff")
	}
}

func TestDevApp(t *testing.T) {
	a := app(t, "apps/orders-dev.yaml", "orders-dev")
	commonAppChecks(t, a, "dev")
	if check.Str(a, "spec.source.targetRevision") != "main" {
		t.Error("dev tracks main")
	}
	if check.Str(a, "spec.syncPolicy.automated.prune") != "true" || check.Str(a, "spec.syncPolicy.automated.selfHeal") != "true" {
		t.Error("dev: fully automated (prune + selfHeal)")
	}
}

func TestProdApp(t *testing.T) {
	a := app(t, "apps/orders-prod.yaml", "orders-prod")
	commonAppChecks(t, a, "prod")
	if rev := check.Str(a, "spec.source.targetRevision"); rev == "main" || rev == "HEAD" || rev == "" {
		t.Errorf("prod targetRevision = %q; pin a release tag (e.g. v1.4.2) so prod changes only by promotion", rev)
	}
	if check.Get(a, "spec.syncPolicy.automated") != nil {
		t.Error("prod: no automated sync (a human or pipeline clicks Sync after review)")
	}
	if !slices.Contains(strs(check.List(a, "spec.syncPolicy.syncOptions")), "PruneLast=true") {
		t.Error("prod syncOptions: PruneLast=true")
	}
	ig := fmt.Sprint(check.Get(a, "spec.ignoreDifferences"))
	if !strings.Contains(ig, "Deployment") || !strings.Contains(ig, "/spec/replicas") {
		t.Error("ignoreDifferences for Deployment /spec/replicas (the HPA owns it, so don't flap)")
	}
}

func TestApplicationSet(t *testing.T) {
	as := check.MustFind(t, check.LoadYAML(t, "../src/argocd/applicationset.yaml"), "ApplicationSet", "orders-envs")
	if check.Str(as, "spec.goTemplate") != "true" {
		t.Error("spec.goTemplate: true (and goTemplateOptions [missingkey=error])")
	}
	els := check.List(as, "spec.generators.0.list.elements")
	var envs []string
	for _, e := range els {
		envs = append(envs, check.Str(e, "env"))
	}
	if !slices.Equal(envs, []string{"dev", "staging", "prod"}) {
		t.Errorf("list generator envs = %v, want [dev staging prod]", envs)
	}
	tpl := check.Map(as, "spec.template")
	if check.Str(tpl, "metadata.name") != "orders-{{.env}}" || check.Str(tpl, "spec.destination.namespace") != "orders-{{.env}}" {
		t.Errorf("template name/namespace must be orders-{{.env}}, got %q / %q",
			check.Str(tpl, "metadata.name"), check.Str(tpl, "spec.destination.namespace"))
	}
	if !strings.Contains(fmt.Sprint(check.Get(tpl, "spec.source.helm.valueFiles")), "values-{{.env}}.yaml") {
		t.Error("valueFiles should include values-{{.env}}.yaml")
	}
}

func TestSyncWavesAndHooks(t *testing.T) {
	ns := check.MustFind(t, check.LoadYAML(t, "../src/manifests/namespace.yaml"), "Namespace", "orders-dev")
	if check.Map(ns, "metadata.annotations")["argocd.argoproj.io/sync-wave"] != "-1" {
		t.Error(`Namespace needs annotation argocd.argoproj.io/sync-wave: "-1" (created before everything else)`)
	}
	job := check.MustFind(t, check.LoadYAML(t, "../src/manifests/migrate-job.yaml"), "Job", "orders-migrate")
	ann := check.Map(job, "metadata.annotations")
	if ann["argocd.argoproj.io/hook"] != "PreSync" {
		t.Error("migration Job runs as a PreSync hook")
	}
	if !strings.Contains(fmt.Sprint(ann["argocd.argoproj.io/hook-delete-policy"]), "BeforeHookCreation") {
		t.Error("hook-delete-policy should include BeforeHookCreation (so re-syncs can recreate the Job)")
	}
	if n, _ := check.Int(job, "spec.backoffLimit"); n > 2 {
		t.Error("migrations: backoffLimit <= 2 (fail fast, don't hammer the DB)")
	}
	if check.Str(job, "spec.template.spec.restartPolicy") != "Never" {
		t.Error("restartPolicy: Never")
	}
}
