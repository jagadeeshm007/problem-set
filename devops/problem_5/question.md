# Problem 5 — Kubernetes Troubleshooting: 8 Incidents

**DevOps Day 3 · Medium-Hard · ~1h45m**

## Why this one is for you
"A pod is in CrashLoopBackOff. Walk me through it." is the single most common SRE/K8s interview
question, and senior rounds go scenario by scenario: Pending, ImagePullBackOff, OOMKilled, no endpoints,
readiness failures, ingress 404s, stuck rollouts. You've lived through these on call. Now make the
**diagnosis process** crisp and repeatable.

## Task
Each file in `src/broken/` has a header comment with the **symptom**: what `kubectl get`/`describe`/`logs`
showed during the incident. For each one:
1. Fix the manifest in place (minimal, correct fix; the tests check the *right* fix, not just any change).
2. Fill in its section of `src/DIAGNOSIS.md`: commands in order → root cause → fix → prevention.

Optional, and highly recommended: `minikube start && make live P=5` deploys the **original broken**
versions so you can practice the real `kubectl` investigation before fixing them.

## The universal triage path
```
kubectl get pods -o wide                 # STATUS, RESTARTS, NODE
kubectl describe pod <p>                 # Events at the bottom: scheduling, pulls, probes, OOM
kubectl logs <p> [-c c] --previous       # the crashed container's last words
kubectl get events --sort-by=.lastTimestamp
kubectl get endpoints <svc> / get endpointslices
kubectl rollout status|history|undo deploy/<d>
kubectl debug -it <p> --image=busybox --target=<c>   # ephemeral debug container
```

## Concepts
Pod phases vs container states · scheduler predicates (resources, selectors, taints, affinity) · image pull flow
& registries · probes · exit codes (137 = SIGKILL/OOM, 143 = SIGTERM, 1 = app error) · Service → EndpointSlice selection ·
Ingress pathType semantics · Deployment validation · CPU/memory requests & JVM heap vs container limits

## Interview drill
1. Pod stuck `Terminating` forever: causes and fixes (finalizers, a dead node, volume detach).
2. `CreateContainerConfigError` vs `CrashLoopBackOff`: what's different?
3. A pod can reach other pods by IP but not by Service name. What do you check? (CoreDNS pods/logs, `ndots`, a NetworkPolicy blocking egress to kube-dns on 53/UDP+TCP)
4. Node `NotReady`: what do you check? (kubelet, container runtime, disk/memory pressure, CNI)
5. An HPA isn't scaling. List 4 reasons. (metrics-server, missing requests, wrong target, max reached)
