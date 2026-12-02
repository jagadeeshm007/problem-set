# Problem 6 — Write a Helm Chart from Scratch

**DevOps Day 3 · Medium-Hard · ~1h45m** · needs `helm` (you have v4)

## Why this one is for you
You ship with Helm + ArgoCD daily, but most engineers only *edit* charts. Writing one from an empty
`templates/` folder makes you confront the hard parts: helper templates, immutable selectors, the
HPA-vs-replicas conflict, checksum rollouts, `required`, schema validation and test hooks. Interviewers love
"How do you force pods to restart when a ConfigMap changes?" and "Helm vs Kustomize vs Jsonnet/Tanka?".

## Task — `src/chart/`
`Chart.yaml` and `values.yaml` are given; **`values.yaml` is the contract**. Write:
- `templates/_helpers.tpl`: `orders.name`, `orders.fullname` (release `shop` → `shop-orders`; release `orders` → `orders`),
  `orders.labels` (name, instance, version, managed-by, helm.sh/chart), `orders.selectorLabels` (name + instance **only**)
- `deployment.yaml`: image `repository:tag` with tag defaulting to `.Chart.AppVersion`; `toYaml` resources;
  `envFrom` the ConfigMap; `checksum/config` pod annotation; **omit `replicas` when autoscaling is enabled**
- `service.yaml`, `configmap.yaml` (from `.Values.config`), `ingress.yaml` (only if enabled; `required` host), `hpa.yaml` (only if enabled)
- `values.schema.json`: reject a non-integer or negative `replicaCount`, and a `pullPolicy` outside `Always|IfNotPresent|Never`
- `NOTES.txt`, plus `templates/tests/test-connection.yaml` (a `helm.sh/hook: test` Pod that curls the Service)

Iterate fast: `helm template shop devops/problem_6/src/chart --set ingress.enabled=true --set ingress.host=x | less`

## Concepts
Go templates (`define`/`include`/`tpl`, pipelines, `default`, `required`, `toYaml | nindent`, `with`, `range`) ·
`.Release`/`.Chart`/`.Values` · `trunc 63 | trimSuffix "-"` naming rules · `sha256sum` checksums · JSON Schema · hooks · `helm lint --strict`

<details><summary>Hint — fullname helper (the standard one)</summary>

```
{{- define "orders.fullname" -}}
{{- if contains .Chart.Name .Release.Name -}}{{ .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else -}}{{ printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" }}{{- end -}}
{{- end -}}
```
</details>

<details><summary>Hint — checksum</summary>

`checksum/config: {{ include (print $.Template.BasePath "/configmap.yaml") . | sha256sum }}`
</details>

## Interview drill
1. Why must selector labels exclude `version`? What happens on `helm upgrade` if they change?
2. Helm 3/4 removed Tiller. Where is release state stored now? (Secrets in the release namespace)
3. `helm upgrade --atomic --wait`: what does it do on failure? How does that interact with ArgoCD (which only *renders* charts)?
4. Helm vs Kustomize vs Tanka/Jsonnet: when would you pick each?
5. How do you manage per-environment values without copy-paste? (values-dev/prod.yaml, umbrella charts, ApplicationSets)
