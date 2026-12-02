# DevOps / SRE Interview Bank

Senior SRE/platform interviews are mostly **scenarios**: "here is what you see; what do you do?" Practice the triage
narrative out loud. "→ Pn" = the problem that drills it.

## Kubernetes scenarios
<details><summary>1. A pod is in CrashLoopBackOff. Walk me through it. → P5</summary>

`kubectl get pod -o wide` (restarts, node) → `kubectl describe pod` (last state, exit code, events) → `kubectl logs --previous`.
Exit 1 = app error (config, missing env/secret/mount, failing dependency); 137 = SIGKILL/OOM; liveness probe failures show in events.
Fix the cause; prevent it with config validation in CI and startup probes.
</details>

<details><summary>2. Pod stuck Pending → P5</summary>

Events say why: insufficient CPU/memory (requests too big or no capacity → cluster autoscaler), nodeSelector/affinity/taints mismatch,
PVC unbound (storage class/zone), quota exceeded, too many pods per node.
</details>

<details><summary>3. Service returns connection refused / no endpoints → P5</summary>

`kubectl get endpoints/endpointslices`: empty means a selector/label mismatch or pods not Ready. Check targetPort vs containerPort
(prefer named ports), the readiness probe, and NetworkPolicies. Test from a debug pod with `curl svc.ns.svc.cluster.local`.
</details>

<details><summary>4. What exactly happens during a rolling update, and how do you make it zero-downtime? → P4</summary>

The Deployment creates a new ReplicaSet, scales it up by maxSurge and scales old down respecting maxUnavailable, gated by readiness
(+minReadySeconds). Zero downtime: readiness probes, maxUnavailable 0, preStop sleep (endpoint removal race), graceful SIGTERM handling,
PDBs for voluntary disruptions, enough replicas across zones.
</details>

<details><summary>5. Requests vs limits; QoS classes; CPU throttling → P4</summary>

Requests drive scheduling; limits are enforced at runtime (CPU limit = CFS throttling → latency; memory limit = OOM kill). QoS:
Guaranteed (req = limit for all), Burstable, BestEffort (evicted first). Many teams set CPU requests without CPU limits, and memory limit = request.
</details>

<details><summary>6. How does a Service actually route traffic?</summary>

kube-proxy programs iptables/IPVS (or eBPF with Cilium) to DNAT the ClusterIP:port to a backend pod IP chosen from EndpointSlices;
conntrack keeps the flow sticky. DNS (CoreDNS) resolves service names to the ClusterIP. Headless services return pod IPs directly.
</details>

<details><summary>7. What is a controller/operator? Level- vs edge-triggered → P11</summary>

A loop that watches resources, enqueues keys, and reconciles actual toward desired state idempotently, requeueing on errors with backoff.
Level-triggered: it reacts to current state, not to the event payload, so missed events self-heal. Operators encode day-2 operations for a CRD.
</details>

<details><summary>8. etcd: what's in it, and how do you back it up? (CKA)</summary>

All cluster state. `etcdctl snapshot save` with the right certs/endpoints; restore with `etcdctl snapshot restore` to a new data dir and point
the static pod there. Back it up regularly and test restores. Managed clusters (GKE/EKS) handle this for you.
</details>

## CI/CD, GitOps, IaC
<details><summary>9. GitOps vs push-based CD → P8</summary>

GitOps: the cluster pulls desired state from git (ArgoCD/Flux), drift is detected and self-healed, git history is the audit log, and CI needs no
cluster credentials. Push: the pipeline runs kubectl/helm with credentials; it's simpler but needs drift detection and secrets handled separately.
</details>

<details><summary>10. How do you promote a release dev → staging → prod? → P8, P10</summary>

Build once, promote the same immutable image digest. A PR bumps the tag/digest per environment's values (or Kargo/Image Updater);
prod syncs manually or after automated checks; canary via Argo Rollouts with analysis on SLO metrics; easy rollback (git revert).
</details>

<details><summary>11. Terraform state: why remote, why locking, what's sensitive? → P9</summary>

Remote state shares truth between people/CI, and locking prevents concurrent applies corrupting it. State contains secrets and resource
attributes in plaintext, so encrypt it, restrict access, and never commit it. Use `moved`/`import` blocks to refactor safely.
</details>

<details><summary>12. How do pods get cloud credentials without static keys? → P9, P14</summary>

AWS: IRSA (projected SA token → STS AssumeRoleWithWebIdentity, trust conditioned on `sub` = system:serviceaccount:ns:sa) or EKS Pod
Identity. GCP: Workload Identity (KSA bound to a GSA via `roles/iam.workloadIdentityUser`). CI: OIDC federation (GitHub → AWS role).
</details>

<details><summary>13. Secure a CI/CD pipeline (supply chain) → P10</summary>

Pin actions by SHA, least-privilege `permissions`, OIDC instead of long-lived keys, protected environments with reviewers, no
`pull_request_target` on untrusted code, signed images + provenance/SBOM, dependency scanning, branch protection.
</details>

## SRE fundamentals
<details><summary>14. SLI vs SLO vs SLA; how much downtime is 99.9%/month? → P13</summary>

SLI = measurement (good events / valid events), SLO = internal target, SLA = contract with penalties. 99.9% over 30 days = 43m12s of
error budget; 99.99% = 4m19s.
</details>

<details><summary>15. Why burn-rate alerts instead of threshold alerts? → P13</summary>

They page on user-visible budget consumption with good precision/recall: fast burn (14.4× over 1h and 5m) pages quickly for outages,
slow burn tickets for chronic problems, and the short window makes alerts reset soon after recovery.
</details>

<details><summary>16. Walk me through an incident you led (STAR) </summary>

Detection (which alert/signal) → triage & comms (incident commander, status updates) → mitigation first (rollback, feature flag,
scale) → root cause (5 whys, timeline) → blameless postmortem → prevention items with owners. Bring numbers (duration, users affected).
</details>

<details><summary>17. Golden signals, RED and USE: what's the difference?</summary>

Golden: latency, traffic, errors, saturation. RED (services): rate, errors, duration. USE (resources): utilization, saturation, errors.
</details>

## Linux & networking
<details><summary>18. High load average but low CPU usage → P1</summary>

Processes in uninterruptible sleep (D state), usually IO wait (slow disk/NFS). Check `vmstat`, `iostat -x`, `ps -eo stat,comm | grep D`, and dmesg.
</details>

<details><summary>19. Disk full but du disagrees → P1</summary>

Deleted files still held open by a process: `lsof +L1`. Restart or truncate via `/proc/<pid>/fd`. Also check inode exhaustion (`df -i`).
</details>

<details><summary>20. What happens when you type curl https://api.example.com? → P12</summary>

DNS resolution (resolver/cache → recursive → authoritative), TCP 3-way handshake, TLS handshake (SNI, cert chain, ALPN), HTTP request,
LB/ingress routing, response; in k8s add CoreDNS and kube-proxy NAT. Mention where latency hides (DNS, TLS, cold connections).
</details>

<details><summary>21. TIME_WAIT vs CLOSE_WAIT</summary>

TIME_WAIT: the side that closed first waits 2×MSL; huge counts come from many short-lived outbound connections (use keep-alive/pooling).
CLOSE_WAIT: the peer closed but our app never called close(). That's an application bug (leaked connections).
</details>

<details><summary>22. IAM: an admin gets AccessDenied. Where can the deny come from? → P14</summary>

An explicit Deny in an identity policy, a resource policy, a permission boundary, an SCP from the org, a session policy, or a condition
mismatch (region, MFA, SourceIp, SecureTransport). Explicit deny always wins.
</details>
