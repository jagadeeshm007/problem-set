package controller

import (
	"context"
	"time"
)

// Finalizer is added to every WebApp so the controller can clean up before it disappears.
const Finalizer = "webapps.acme.io/cleanup"

// Reconciler drives the actual state toward the desired state for ONE WebApp.
//
// Reconcile(name) must be LEVEL-TRIGGERED and IDEMPOTENT: it never looks at "what changed",
// only at current desired vs actual state, and calling it twice in a row makes no writes the
// second time. For a WebApp named N it manages a Deployment also named N:
//
//  1. WebApp not found → if a Deployment N owned by N still exists, delete it (orphan). Done.
//  2. WebApp Deleting → delete Deployment N (not found is fine), then remove Finalizer. Done.
//  3. Ensure Finalizer is present on the WebApp.
//  4. Deployment missing → create it {Name N, OwnerApp N, Labels {"app": N}, Image, Replicas}.
//     Deployment drifted (image/replicas/labels differ from spec) → update it back.
//  5. Status: ObservedGeneration = Generation, ReadyReplicas = deployment's ReadyReplicas,
//     Phase = "Ready" if ReadyReplicas == Spec.Replicas else "Pending". Write only if it changed.
//
// Any API error (ErrConflict, ErrTransient...) is returned so the controller retries.
type Reconciler struct {
	API *API
}

// Reconcile converges one WebApp.
func (r *Reconciler) Reconcile(ctx context.Context, name string) error {
	// TODO: implement
	return nil
}

// Controller watches the API and calls the Reconciler through a work queue.
//
//   - On start, enqueue every existing WebApp (initial list = "resync").
//   - Watch events: WebApp events enqueue Name; Deployment events enqueue Owner (the WebApp).
//   - The queue DEDUPLICATES: a key that is already waiting is not added twice, and the same key
//     is never reconciled by two workers at the same time.
//   - On error, requeue the key after an exponential backoff: BaseDelay * 2^failures, capped at MaxDelay.
//     A success resets the key's failure count.
//   - Run blocks until ctx is cancelled, then waits for workers to stop and returns nil.
type Controller struct {
	R         *Reconciler
	Workers   int
	BaseDelay time.Duration
	MaxDelay  time.Duration
}

// Run starts the controller.
func (c *Controller) Run(ctx context.Context) error {
	// TODO: implement
	<-ctx.Done()
	return nil
}
