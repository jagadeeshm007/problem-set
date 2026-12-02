# CLAUDE.md: DevOps / SRE track

Read `../CLAUDE.md` first. Specifics:

- Module `devops` (Go 1.25) with deps `gopkg.in/yaml.v3` and `github.com/google/go-jsonnet`. Shared test helpers live in
  `internal/check` (LoadYAML, Get/Str/Int paths, Tool (skips if missing), Run/MustRun, Quantity).
- User files live in `problem_N/src/` (YAML, HCL, Jsonnet, shell, Go). Tests live in `problem_N/tests/` (+ `tests/tf/*.tftest.hcl`
  for problem 9, `tests/live.sh` for optional minikube labs). `problem_11/src/fakeapi.go` is PROVIDED.
- Terraform tests copy the module and tests into a temp dir (terraform requires test files inside the module).
- Docker tests build `goprep-devops-p3:test`. Remove it after verifying (`docker rmi`), since the disk is nearly full.

## Review rubric meanings (shared weights in root CLAUDE.md)
- **Idiomatic**: follows the tool's conventions (Helm helpers/labels, Jsonnet mixins, Terraform module structure, k8s recommended labels).
- **Security** replaces "concurrency" for config problems: least privilege, no secrets in git, pinned versions/SHAs, non-root, NetworkPolicies.
- **Robustness**: rollout safety, failure modes, idempotency of scripts, `set -euo pipefail`, retries/backoff.
- **Operability**: probes, labels, observability hooks, runbook-quality docs (DIAGNOSIS.md).
Also ask 3 scenario questions ("what happens during a node drain with your PDB?").

## Candidate new problems
Kustomize overlays · Argo Rollouts canary with analysis · External Secrets + Vault · cert-manager + Ingress TLS · Cilium/NetworkPolicy
deep dive · etcd backup/restore (CKA) · RBAC least-privilege for a CI service account · Loki/LogQL + Grafana dashboards as code ·
OpenTelemetry Collector pipeline config · Kafka on Strimzi · chaos experiment design · capacity planning (Little's law) worksheet ·
Tekton pipeline · Crossplane · AWS VPC module with `mock_provider` (Level 2 of problem 9).
