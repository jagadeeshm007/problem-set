# Problem 4 — Production-Grade Kubernetes Manifests (zero-downtime by design)

**DevOps Day 2 · Hard · ~2h**

## Why this one is for you
Your resume claims **zero-downtime rollouts on GKE and EKS**. The follow-up questions are always: *which*
settings make a rollout zero-downtime? Readiness gates, `maxUnavailable: 0`, preStop hooks, PDBs during node
drains, graceful SIGTERM handling. Writing every field yourself (instead of copying a Helm chart) is how you
learn exactly what each one does.

## Task — write `src/k8s/*.yaml` for the `orders` service
Namespace `orders`, image `ghcr.io/acme/orders:1.4.2`, port 8080, endpoints `/healthz` (liveness) and `/readyz`
(readiness). Every object gets the label `app.kubernetes.io/name: orders`.

| File | Must have (the tests check all of this) |
|---|---|
| `deployment.yaml` | ≥3 replicas · RollingUpdate `maxUnavailable: 0`, `maxSurge` > 0 · `minReadySeconds` · `revisionHistoryLimit` · pinned semver image · port named `http` · CPU/memory requests, memory limit == request · `GOMEMLIMIT` env · readiness `/readyz`, liveness `/healthz`, startupProbe · preStop sleep + `terminationGracePeriodSeconds` ≥ 15 · `runAsNonRoot`, seccomp `RuntimeDefault`, `readOnlyRootFilesystem`, no privilege escalation, drop ALL caps · dedicated ServiceAccount, `automountServiceAccountToken: false` · topology spread across zones/nodes · `envFrom` ConfigMap `orders-config` · `DB_PASSWORD` from `secretKeyRef` (Secret `orders-db`) |
| `service.yaml` | ClusterIP, port 80 → targetPort `http`, selector matching the pods |
| `configmap.yaml` | `orders-config` (e.g. `LOG_LEVEL`, `DB_HOST`) |
| `pdb.yaml` | PodDisruptionBudget (`minAvailable: 2` or `maxUnavailable: 1`) |
| `hpa.yaml` | `autoscaling/v2`, min 3 / max ≥ 6, CPU target, scale-down stabilization window |
| `networkpolicy.yaml` | ingress only from `app.kubernetes.io/name: gateway` pods, only on the app port |
| `serviceaccount.yaml` | `orders` |

**No `Secret` manifests in git.** That's what External Secrets, Vault and sealed-secrets are for.
If `kubeconform` is installed (it is in `~/go/bin`), the tests also validate against the 1.33 API schemas.

Optional lab: `minikube start && make live P=4`

## Concepts
Deployment rollout mechanics (ReplicaSets, surge/unavailable) · probes (startup/readiness/liveness and
why liveness must not check dependencies) · pod termination lifecycle (endpoint removal vs SIGTERM race →
preStop) · QoS classes · requests vs limits (CPU throttling vs OOM) · `GOMEMLIMIT` · PDB vs drain ·
HPA v2 behavior · Pod Security Standards (restricted) · NetworkPolicy default-deny semantics · topology spread

<details><summary>Hint — the termination race</summary>

When a pod is deleted, *two things happen in parallel*: the kubelet sends SIGTERM, and the endpoints controller
removes the pod from Services. kube-proxy/ingress needs a few seconds to stop routing to it. A `preStop` sleep of
5–10s keeps the pod serving until it's out of rotation, and then your Go server's `Shutdown` drains in-flight requests.
</details>

<details><summary>Hint — GOMEMLIMIT from the limit</summary>

```yaml
env:
- name: GOMEMLIMIT
  valueFrom: {resourceFieldRef: {resource: limits.memory, divisor: "1"}}   # or a literal "230MiB" for a 256Mi limit
```
</details>

## Interview drill
1. Walk through everything that happens from `kubectl apply` (new image) to the last old pod terminating.
2. Readiness vs liveness vs startup probes: what breaks if liveness checks the database?
3. CPU limits: why do many teams set CPU requests but no CPU limit? (CFS throttling and latency)
4. `maxUnavailable: 0` + 3 replicas + PDB `minAvailable: 3` → what happens on `kubectl drain`?
5. What are QoS classes (Guaranteed, Burstable, BestEffort) and which pods get evicted first?
