# DevOps / SRE Track: 14 problems

Real tools, real checks. Every problem's tests are Go tests (in `problem_N/tests/`) that parse your YAML/HCL/Jsonnet, run
your scripts, or drive `docker`, `helm`, `terraform`, `kubeconform` and `git`. Run from `devops/`: `make test P=4`
(or from the root: `make test T=devops P=4`). Interview Q&A: [INTERVIEW.md](INTERVIEW.md).

| # | Problem | You write | Checked with |
|---|---|---|---|
| 1 | [Linux & Bash on-call triage](problem_1/question.md) | `triage.sh`, `healthcheck.sh` | runs them on fixtures + a fake server |
| 2 | [Git rescue missions](problem_2/question.md) | 8 git fix scripts | builds broken repos, runs your fixes |
| 3 | [Docker image + Compose](problem_3/question.md) | `Dockerfile`, `.dockerignore`, `compose.yaml` | real `docker build/run`, `compose config` |
| 4 | [Production K8s manifests](problem_4/question.md) | Deployment, Service, PDB, HPA, NetPol… | static checks + `kubeconform` (+ optional minikube lab) |
| 5 | [K8s troubleshooting: 8 incidents](problem_5/question.md) | fixed manifests + `DIAGNOSIS.md` | static checks (+ live lab with the broken originals) |
| 6 | [Helm chart from scratch](problem_6/question.md) | templates, helpers, schema, hooks | `helm lint`, `helm template` (Helm v4) |
| 7 | [Tanka / Jsonnet library](problem_7/question.md) | `app.libsonnet`, dev/prod envs | go-jsonnet evaluation (Tanka's engine) |
| 8 | [GitOps with ArgoCD](problem_8/question.md) | AppProject, app-of-apps, ApplicationSet, waves/hooks | static checks |
| 9 | [Terraform workload-identity module](problem_9/question.md) | variables/locals/outputs (AWS IRSA + GCP WI) | `terraform fmt/validate/test` |
| 10 | [GitHub Actions CI/CD](problem_10/question.md) | `ci.yml`, `release.yml` | supply-chain checks (+ `actionlint` if installed) |
| 11 | [K8s controller from scratch (Go)](problem_11/question.md) | reconciler + work queue | fake API server, race detector |
| 12 | [Networking: CIDR math + L7 LB (Go)](problem_12/question.md) | `netip` toolkit, load balancer | table tests + httptest backends |
| 13 | [SLOs, burn-rate alerts, Prometheus (Go+YAML)](problem_13/question.md) | SLO math, exposition format, rule file | exact-output tests (+ `promtool` if installed) |
| 14 | [Cloud IAM evaluator (Go+JSON)](problem_14/question.md) | AWS policy evaluator + least-privilege policy | 30+ allow/deny cases |

Tools used: `bash`, `git`, `docker`, `helm`, `terraform`, `kubectl` + `minikube` (live labs only), `kubeconform` (in `~/go/bin`).
Missing tools make the related tests **skip** (not fail). Run `make doctor` at the repo root.
Optional extras: `actionlint`, `promtool`, `shellcheck`, `tk` (Tanka).
