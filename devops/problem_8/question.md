# Problem 8 — GitOps with ArgoCD: App-of-Apps, Projects, ApplicationSets, Waves & Hooks

**DevOps Day 4 · Medium · ~1h15m**

## Why it matters
Deploying through ArgoCD is common; designing the **GitOps repo** is the next level: how apps bootstrap, how prod differs
from dev, how you stop a team from deploying into `kube-system`, how DB migrations run before the new pods, and how
you scale to N environments without N copy-pasted files.

## Task — write the YAML in `src/` (repo `https://github.com/acme/gitops.git`, chart at `charts/orders`)
| File | Requirements |
|---|---|
| `argocd/project.yaml` | AppProject `orders`: only that repo; destinations `orders-*` namespaces on `https://kubernetes.default.svc`; cluster-scoped resources limited to `Namespace` |
| `argocd/root-app.yaml` | Application `root` (app-of-apps): syncs `argocd/apps` into the `argocd` namespace, automated prune + selfHeal |
| `argocd/apps/orders-dev.yaml` | `orders-dev`: project `orders`, `targetRevision: main`, valueFiles `[values.yaml, values-dev.yaml]`, ns `orders-dev`, automated prune+selfHeal, `CreateNamespace=true`, retry w/ backoff, resources finalizer |
| `argocd/apps/orders-prod.yaml` | `orders-prod`: same shape, but **pinned release tag**, **no automated sync**, `PruneLast=true`, `ignoreDifferences` for Deployment `/spec/replicas` |
| `argocd/applicationset.yaml` | ApplicationSet `orders-envs`: `goTemplate: true`, a list generator with envs dev/staging/prod, template `orders-{{.env}}` |
| `manifests/namespace.yaml` | Namespace `orders-dev` with sync-wave `-1` |
| `manifests/migrate-job.yaml` | Job `orders-migrate`: PreSync hook, delete policy `BeforeHookCreation`, `backoffLimit` ≤ 2, `restartPolicy: Never` |

All Applications live in namespace `argocd` with `apiVersion: argoproj.io/v1alpha1`.

## Concepts
Desired vs live state, sync & health status · automated sync, prune, selfHeal · app-of-apps bootstrap ·
AppProject RBAC boundaries · ApplicationSet generators (list, git, cluster, matrix) · sync waves & phases
(PreSync/Sync/PostSync/SyncFail) · `ignoreDifferences` · finalizers & cascading deletes · promotion strategies

## Interview drill
1. Push-based CD (pipeline runs `kubectl apply`) vs pull-based GitOps: security and audit trade-offs.
2. Someone runs `kubectl edit` in prod. What does ArgoCD do with and without selfHeal?
3. How do you promote dev → prod in GitOps? (PR bumping the tag in values-prod.yaml, Kargo, image updater)
4. Where do secrets come from in a GitOps setup? (External Secrets, Sealed Secrets, the Vault plugin; never plain git)
5. A sync is stuck "Progressing". Name three reasons. (health checks, a hook Job failing, a PVC Pending, a CRD missing)

## Stretch
- Turn the list generator into a **git directory generator** (`envs/*`) or a **matrix** of clusters × envs.
- Write a custom Lua health check for a CRD.
