# Problem 11 — Kubernetes Controller / Operator from First Principles (Go)

**DevOps Day 6 · Hard · ~2h30m**

## Why this one is for you
You want to "dive deep on controllers and operators". Before kubebuilder, learn what it generates *for*:
the **reconcile loop**. Every operator (ArgoCD, cert-manager, Strimzi, your future ones) is: watch → enqueue
keys → reconcile desired vs actual, idempotently → requeue with backoff. Doing it in plain Go against a fake API
(provided in `src/fakeapi.go`) makes the ideas stick: level-triggered vs edge-triggered, finalizers,
optimistic concurrency, observedGeneration, drift correction, work-queue dedupe.

## Task — `src/controller.go`
1. **`Reconciler.Reconcile(ctx, name)`**: the 5 rules in the doc comment. It must be idempotent (zero writes when
   nothing changed), correct drift, handle deletion via a finalizer, and return errors so the queue retries.
2. **`Controller.Run(ctx)`**: initial resync, a watch → work queue that **dedupes** keys and never processes one key
   concurrently, N workers, per-key exponential backoff on errors, clean shutdown.

`fakeapi.go` = the "API server". Read its comments: `UpdateWebApp` only writes finalizers+status, ResourceVersion
conflicts, `FailNextWrites`, `Writes()` for idempotency checks.

## Concepts
Desired vs observed state · level-triggered reconciliation · informers/watch + work queue (client-go's
`workqueue`: dirty set + processing set) · owner references & garbage collection · finalizers ·
`metadata.generation` vs `status.observedGeneration` · optimistic concurrency (`resourceVersion`) ·
rate-limited requeues · leader election (stretch)

<details><summary>Hint — the dedupe queue (like client-go's)</summary>

```go
type queue struct {
    mu         sync.Mutex
    cond       *sync.Cond
    items      []string            // FIFO of keys
    dirty      map[string]bool     // keys waiting (queued or re-added while processing)
    processing map[string]bool     // keys a worker holds right now
    shutdown   bool
}
// Add: if dirty[k] → return; dirty[k]=true; if !processing[k] → append.
// Get: wait for items; pop k; processing[k]=true; delete(dirty,k).
// Done(k): delete(processing,k); if dirty[k] → append again.
```
Backoff: `time.AfterFunc(delay, func(){ q.Add(k) })` with a per-key failure counter.
</details>

<details><summary>Hint — conflicts</summary>

Always re-`Get` at the start of Reconcile and write using that object's ResourceVersion. On ErrConflict just
return the error. The retry will read fresh state (that's the beauty of level-triggered).
</details>

## Interview drill
1. Why are controllers level-triggered instead of edge-triggered? What happens if an event is missed?
2. Finalizers: what happens if your controller is down when someone deletes the CR? Can a finalizer block a namespace deletion forever?
3. Why compare `observedGeneration` with `generation` in status? What does `kubectl rollout status` use it for?
4. Two replicas of your operator run at once. What breaks, and what fixes it? (leader election via Lease objects)
5. Operator vs Helm chart: when is writing an operator justified? (day-2 operations: backups, failover, upgrades)

## Level 2 (optional, real cluster)
Port it to **kubebuilder / controller-runtime** with a real `WebApp` CRD and run it against minikube:
`kubebuilder init --domain acme.io && kubebuilder create api --group apps --version v1 --kind WebApp`.
Compare your queue with `controller-runtime`'s, and your Reconcile signature with `reconcile.Result{RequeueAfter}`.
