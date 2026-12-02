# Problem 7 — Tanka & Jsonnet: a DRY Kubernetes Library

**DevOps Day 4 · Medium-Hard · ~1h30m**

## Why this one is for you
Your resume lists **Tanka** next to Helm and ArgoCD. Jsonnet is the part people find hard: lazy objects,
hidden fields (`::`), `+:` deep-merge, `super`, and building mixins. Grafana Labs and many SRE teams run
Tanka because it scales to hundreds of environments without copy-paste. Interviewers who see it on a resume
will ask: "Why Tanka instead of Helm? Show me a mixin."

## Task
1. **`src/lib/app.libsonnet`**: a library with
   - `new(name, image, replicas=1, port=8080)` → `{deployment: ..., service: ...}`. Labels `app.kubernetes.io/name: <name>`;
     the selector matches the pod labels; the container is named `<name>`; the Service targets `port`.
     `replicas < 1` must **fail evaluation** with an error mentioning `replicas` (`assert` or `error`).
   - mixins (used with `+`): `withEnv({NAME: value})` (adds; calling it twice merges both), `withResources(cpu, memory)`
     (requests cpu/memory + limits memory), `withHPA(min, max, cpu=70)` (adds an `hpa` key and **removes** `spec.replicas`).
2. **`src/environments/{dev,prod}/main.jsonnet`** for the `orders` app, built **only** from the library:

| | dev | prod |
|---|---|---|
| namespace (`spec.json`) | `orders-dev` | `orders-prod` |
| image | `ghcr.io/acme/orders:1.5.0-rc.1` | `ghcr.io/acme/orders:1.4.2` |
| replicas | 1 | HPA 3..10 |
| env | `LOG_LEVEL=debug` | `LOG_LEVEL=info` |
| resources | none | `500m` / `512Mi` |

The tests evaluate your Jsonnet with `google/go-jsonnet`, the engine Tanka uses, and flatten nested objects
into manifests like `tk show` does. Optional: install Tanka (`go install github.com/grafana/tanka/cmd/tk@latest`)
and run `tk show devops/problem_7/src/environments/prod`.

## Concepts
Objects & inheritance · `::` hidden fields · `+:` nested merge · `super` · functions with default args ·
`std.objectFields` / `std.map` / `std.mergePatch` · `std.objectFieldsAll` · array comprehensions ·
`assert` / `error` · `import` and jpath · Tanka environments (`spec.json`), `tk diff`/`apply`/`export`

<details><summary>Hint — a mixin that edits the first container</summary>

```jsonnet
withEnv(env):: {
  deployment+: { spec+: { template+: { spec+: {
    containers: [
      super.containers[0] + { env+: [{ name: k, value: env[k] } for k in std.objectFields(env)] },
    ] + super.containers[1:],
  } } } },
},
```
Note `env+:`. It needs the base container to define `env: []`.
</details>

<details><summary>Hint — removing a field</summary>

Jsonnet can't delete a field, but `std.mergePatch(obj, {spec: {replicas: null}})` returns a copy without it. Or make
`replicas` a hidden field (`replicas::`) and only emit it when there's no HPA.
</details>

## Interview drill
1. Helm (text templating of YAML) vs Jsonnet (a data language): what classes of bugs does each prevent or allow?
2. How does Tanka know which cluster to apply to? What stops you applying prod config to dev? (`spec.json` apiServer/namespace + context checks)
3. How would you run Tanka under ArgoCD? (a Config Management Plugin, or `tk export` into a GitOps repo)
