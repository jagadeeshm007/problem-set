package tests

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"testing"
	"time"

	ctrl "devops/problem_11/src"
)

func reconcile(t *testing.T, r *ctrl.Reconciler, name string) {
	t.Helper()
	if err := r.Reconcile(t.Context(), name); err != nil {
		t.Fatalf("Reconcile(%s): %v", name, err)
	}
}

func TestReconcile_CreatesDeploymentAndStatus(t *testing.T) {
	api := ctrl.NewAPI()
	r := &ctrl.Reconciler{API: api}
	api.ApplyWebApp("shop", ctrl.WebAppSpec{Image: "shop:1.0", Replicas: 3})
	reconcile(t, r, "shop")

	d, err := api.GetDeployment("shop")
	if err != nil {
		t.Fatalf("deployment not created: %v", err)
	}
	if d.Image != "shop:1.0" || d.Replicas != 3 || d.OwnerApp != "shop" || d.Labels["app"] != "shop" {
		t.Errorf("deployment = %+v", d)
	}
	w, _ := api.GetWebApp("shop")
	if !slices.Contains(w.Finalizers, ctrl.Finalizer) {
		t.Error("finalizer not added")
	}
	if w.Status.Phase != "Pending" || w.Status.ObservedGeneration != 1 || w.Status.ReadyReplicas != 0 {
		t.Errorf("status = %+v, want Pending / gen 1 / 0 ready", w.Status)
	}

	api.RolloutComplete("shop")
	reconcile(t, r, "shop")
	w, _ = api.GetWebApp("shop")
	if w.Status.Phase != "Ready" || w.Status.ReadyReplicas != 3 {
		t.Errorf("after rollout status = %+v, want Ready / 3", w.Status)
	}
}

func TestReconcile_IsIdempotent(t *testing.T) {
	api := ctrl.NewAPI()
	r := &ctrl.Reconciler{API: api}
	api.ApplyWebApp("shop", ctrl.WebAppSpec{Image: "shop:1.0", Replicas: 2})
	reconcile(t, r, "shop")
	reconcile(t, r, "shop") // may still settle status
	before := api.Writes()
	reconcile(t, r, "shop")
	reconcile(t, r, "shop")
	if w := api.Writes() - before; w != 0 {
		t.Errorf("%d writes when nothing changed: reconcile must be idempotent (compare before writing)", w)
	}
}

func TestReconcile_FixesDriftAndSpecChanges(t *testing.T) {
	api := ctrl.NewAPI()
	r := &ctrl.Reconciler{API: api}
	api.ApplyWebApp("shop", ctrl.WebAppSpec{Image: "shop:1.0", Replicas: 2})
	reconcile(t, r, "shop")

	api.TamperDeployment("shop", "evil:latest", 1)
	reconcile(t, r, "shop")
	if d, _ := api.GetDeployment("shop"); d.Image != "shop:1.0" || d.Replicas != 2 {
		t.Errorf("drift not corrected: %+v", d)
	}

	api.ApplyWebApp("shop", ctrl.WebAppSpec{Image: "shop:2.0", Replicas: 4})
	reconcile(t, r, "shop")
	d, _ := api.GetDeployment("shop")
	w, _ := api.GetWebApp("shop")
	if d.Image != "shop:2.0" || d.Replicas != 4 || w.Status.ObservedGeneration != 2 || w.Status.Phase != "Pending" {
		t.Errorf("spec change: deployment %+v status %+v", d, w.Status)
	}

	api.KillDeployment("shop")
	reconcile(t, r, "shop")
	if _, err := api.GetDeployment("shop"); err != nil {
		t.Error("deleted deployment must be recreated")
	}
}

func TestReconcile_DeletionWithFinalizer(t *testing.T) {
	api := ctrl.NewAPI()
	r := &ctrl.Reconciler{API: api}
	api.ApplyWebApp("shop", ctrl.WebAppSpec{Image: "shop:1.0", Replicas: 1})
	reconcile(t, r, "shop")

	api.DeleteWebApp("shop")
	if w, err := api.GetWebApp("shop"); err != nil || !w.Deleting {
		t.Fatal("with a finalizer, delete should only mark the WebApp as Deleting")
	}
	reconcile(t, r, "shop")
	if _, err := api.GetDeployment("shop"); !errors.Is(err, ctrl.ErrNotFound) {
		t.Error("deployment must be deleted during finalization")
	}
	if _, err := api.GetWebApp("shop"); !errors.Is(err, ctrl.ErrNotFound) {
		t.Error("finalizer must be removed so the WebApp disappears")
	}
	reconcile(t, r, "shop") // reconciling a gone object is a no-op, not an error
}

func TestReconcile_ReturnsErrorsForRetry(t *testing.T) {
	api := ctrl.NewAPI()
	r := &ctrl.Reconciler{API: api}
	api.ApplyWebApp("shop", ctrl.WebAppSpec{Image: "shop:1.0", Replicas: 1})
	api.FailNextWrites(1, ctrl.ErrTransient)
	if err := r.Reconcile(t.Context(), "shop"); !errors.Is(err, ctrl.ErrTransient) {
		t.Errorf("err = %v, want the transient error returned (so the queue retries)", err)
	}
	reconcile(t, r, "shop")
	if _, err := api.GetDeployment("shop"); err != nil {
		t.Error("second attempt should converge")
	}
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for: %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestController_EndToEnd(t *testing.T) {
	before := runtime.NumGoroutine()
	api := ctrl.NewAPI()
	api.ApplyWebApp("existing", ctrl.WebAppSpec{Image: "e:1", Replicas: 1}) // before the controller starts
	c := &ctrl.Controller{R: &ctrl.Reconciler{API: api}, Workers: 3, BaseDelay: 5 * time.Millisecond, MaxDelay: 100 * time.Millisecond}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()

	eventually(t, "initial resync creates existing's deployment", func() bool { _, err := api.GetDeployment("existing"); return err == nil })

	api.ApplyWebApp("shop", ctrl.WebAppSpec{Image: "shop:1", Replicas: 2})
	eventually(t, "shop deployment", func() bool { _, err := api.GetDeployment("shop"); return err == nil })

	api.RolloutComplete("shop") // Deployment event -> owner requeued -> status Ready
	eventually(t, "shop Ready", func() bool { w, _ := api.GetWebApp("shop"); return w.Status.Phase == "Ready" })

	api.KillDeployment("shop")
	eventually(t, "deployment recreated", func() bool { _, err := api.GetDeployment("shop"); return err == nil })

	api.FailNextWrites(4, ctrl.ErrTransient)
	api.ApplyWebApp("flaky", ctrl.WebAppSpec{Image: "f:1", Replicas: 1})
	eventually(t, "retries with backoff converge", func() bool { _, err := api.GetDeployment("flaky"); return err == nil })

	api.DeleteWebApp("shop")
	eventually(t, "shop finalized", func() bool {
		_, e1 := api.GetWebApp("shop")
		_, e2 := api.GetDeployment("shop")
		return errors.Is(e1, ctrl.ErrNotFound) && errors.Is(e2, ctrl.ErrNotFound)
	})

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run returned %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("goroutine leak: %d -> %d", before, runtime.NumGoroutine())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Bursts of events for one key must collapse in the work queue.
func TestController_DedupesBursts(t *testing.T) {
	api := ctrl.NewAPI()
	api.Latency = 2 * time.Millisecond
	api.ApplyWebApp("hot", ctrl.WebAppSpec{Image: "h:1", Replicas: 1})
	c := &ctrl.Controller{R: &ctrl.Reconciler{API: api}, Workers: 4, BaseDelay: time.Millisecond, MaxDelay: 50 * time.Millisecond}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go c.Run(ctx)
	eventually(t, "hot deployment", func() bool { _, err := api.GetDeployment("hot"); return err == nil })
	time.Sleep(50 * time.Millisecond)

	w0 := api.Writes()
	for i := range 200 {
		api.ApplyWebApp("hot", ctrl.WebAppSpec{Image: "h:1", Replicas: 1 + i%2}) // 200 events, flapping spec
	}
	api.ApplyWebApp("hot", ctrl.WebAppSpec{Image: "h:final", Replicas: 2})
	eventually(t, "converges to final spec", func() bool {
		d, _ := api.GetDeployment("hot")
		return d.Image == "h:final" && d.Replicas == 2
	})
	time.Sleep(50 * time.Millisecond)
	if w := api.Writes() - w0; w > 60 {
		t.Errorf("%d writes for a burst of 201 events: the queue should dedupe keys", w)
	}
}
