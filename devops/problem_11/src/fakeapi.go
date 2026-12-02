// Package controller: build a Kubernetes-style controller (operator) from first principles.
//
// THIS FILE IS PROVIDED: a fake, in-memory "API server" with WebApp custom resources and
// Deployments, optimistic concurrency (ResourceVersion), finalizers, a watch stream and
// failure injection. Read it; don't change it. Your code goes in controller.go.
package controller

import (
	"errors"
	"maps"
	"slices"
	"sync"
	"time"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrConflict  = errors.New("conflict: object was modified (stale resourceVersion)")
	ErrExists    = errors.New("already exists")
	ErrTransient = errors.New("transient: etcd timeout")
)

// Meta is the shared object metadata.
type Meta struct {
	Name            string
	ResourceVersion int64 // bumped on every write; updates must carry the latest one
	Generation      int64 // bumped only when Spec changes
	Finalizers      []string
	Deleting        bool   // like metadata.deletionTimestamp != nil
	OwnerApp        string // like an ownerReference (Deployments only)
	Labels          map[string]string
}

// WebAppSpec is the desired state the user declares.
type WebAppSpec struct {
	Image    string
	Replicas int
}

// WebAppStatus is written by the controller.
type WebAppStatus struct {
	ObservedGeneration int64
	ReadyReplicas      int
	Phase              string // "Pending" until ReadyReplicas == Spec.Replicas, then "Ready"
}

// WebApp is the custom resource.
type WebApp struct {
	Meta
	Spec   WebAppSpec
	Status WebAppStatus
}

// Deployment is the child object the controller manages.
type Deployment struct {
	Meta
	Image         string
	Replicas      int
	ReadyReplicas int
}

// Event is a watch notification. For Deployments, Owner is the owning WebApp's name.
type Event struct {
	Kind  string // "WebApp" or "Deployment"
	Name  string
	Owner string
}

// API is safe for concurrent use.
type API struct {
	mu       sync.Mutex
	apps     map[string]WebApp
	deps     map[string]Deployment
	rv       int64
	events   chan Event
	writes   int
	failNext int
	failErr  error
	Latency  time.Duration // simulated per-call latency
}

// NewAPI returns an empty API server with a buffered watch channel.
func NewAPI() *API {
	return &API{apps: map[string]WebApp{}, deps: map[string]Deployment{}, events: make(chan Event, 10_000)}
}

// Events is the watch stream (all kinds).
func (a *API) Events() <-chan Event { return a.events }

func (a *API) delay() {
	if a.Latency > 0 {
		time.Sleep(a.Latency)
	}
}

func (a *API) emit(e Event) {
	select {
	case a.events <- e:
	default: // a real watch would expire; tests never fill 10k
	}
}

// injected failure for controller writes
func (a *API) failure() error {
	if a.failNext > 0 {
		a.failNext--
		return a.failErr
	}
	return nil
}

// FailNextWrites makes the next n controller writes (Create/Update/Delete Deployment, UpdateWebApp) fail with err.
func (a *API) FailNextWrites(n int, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.failNext, a.failErr = n, err
}

// Writes counts successful controller writes (to check idempotency).
func (a *API) Writes() int { a.mu.Lock(); defer a.mu.Unlock(); return a.writes }

func cloneMeta(m Meta) Meta {
	m.Finalizers = slices.Clone(m.Finalizers)
	m.Labels = maps.Clone(m.Labels)
	return m
}

// ---- user-side operations (what `kubectl apply/delete` would do) ----

// ApplyWebApp creates or updates a WebApp's spec (Generation bumps when the spec changes).
func (a *API) ApplyWebApp(name string, spec WebAppSpec) {
	a.mu.Lock()
	defer a.mu.Unlock()
	w, ok := a.apps[name]
	if !ok {
		w = WebApp{Meta: Meta{Name: name, Generation: 1}}
	} else if w.Spec != spec {
		w.Generation++
	}
	w.Spec = spec
	a.rv++
	w.ResourceVersion = a.rv
	a.apps[name] = w
	a.emit(Event{Kind: "WebApp", Name: name})
}

// DeleteWebApp marks the WebApp for deletion; it disappears once its finalizers are removed.
func (a *API) DeleteWebApp(name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	w, ok := a.apps[name]
	if !ok {
		return
	}
	if len(w.Finalizers) == 0 {
		delete(a.apps, name)
	} else {
		w.Deleting = true
		a.rv++
		w.ResourceVersion = a.rv
		a.apps[name] = w
	}
	a.emit(Event{Kind: "WebApp", Name: name})
}

// TamperDeployment simulates someone editing the Deployment by hand (drift).
func (a *API) TamperDeployment(name, image string, replicas int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, ok := a.deps[name]
	if !ok {
		return
	}
	d.Image, d.Replicas = image, replicas
	a.rv++
	d.ResourceVersion = a.rv
	a.deps[name] = d
	a.emit(Event{Kind: "Deployment", Name: name, Owner: d.OwnerApp})
}

// KillDeployment deletes a Deployment out from under the controller.
func (a *API) KillDeployment(name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if d, ok := a.deps[name]; ok {
		delete(a.deps, name)
		a.emit(Event{Kind: "Deployment", Name: name, Owner: d.OwnerApp})
	}
}

// RolloutComplete simulates the Deployment's pods becoming ready.
func (a *API) RolloutComplete(name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if d, ok := a.deps[name]; ok {
		d.ReadyReplicas = d.Replicas
		a.rv++
		d.ResourceVersion = a.rv
		a.deps[name] = d
		a.emit(Event{Kind: "Deployment", Name: name, Owner: d.OwnerApp})
	}
}

// ---- controller-side operations ----

// GetWebApp returns a copy.
func (a *API) GetWebApp(name string) (WebApp, error) {
	a.delay()
	a.mu.Lock()
	defer a.mu.Unlock()
	w, ok := a.apps[name]
	if !ok {
		return WebApp{}, ErrNotFound
	}
	w.Meta = cloneMeta(w.Meta)
	return w, nil
}

// ListWebApps returns all WebApp names, sorted.
func (a *API) ListWebApps() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	names := slices.Collect(maps.Keys(a.apps))
	slices.Sort(names)
	return names
}

// UpdateWebApp writes Finalizers and Status (Spec is ignored, like the status subresource + metadata).
// It fails with ErrConflict if w.ResourceVersion is stale. If the object is Deleting and has no
// finalizers left, it is removed.
func (a *API) UpdateWebApp(w WebApp) error {
	a.delay()
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.failure(); err != nil {
		return err
	}
	cur, ok := a.apps[w.Name]
	if !ok {
		return ErrNotFound
	}
	if cur.ResourceVersion != w.ResourceVersion {
		return ErrConflict
	}
	cur.Finalizers, cur.Status = slices.Clone(w.Finalizers), w.Status
	a.writes++
	if cur.Deleting && len(cur.Finalizers) == 0 {
		delete(a.apps, w.Name)
		return nil
	}
	a.rv++
	cur.ResourceVersion = a.rv
	a.apps[w.Name] = cur
	return nil
}

// GetDeployment returns a copy.
func (a *API) GetDeployment(name string) (Deployment, error) {
	a.delay()
	a.mu.Lock()
	defer a.mu.Unlock()
	d, ok := a.deps[name]
	if !ok {
		return Deployment{}, ErrNotFound
	}
	d.Meta = cloneMeta(d.Meta)
	return d, nil
}

// ListDeployments returns copies of all Deployments, sorted by name.
func (a *API) ListDeployments() []Deployment {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []Deployment
	for _, d := range a.deps {
		d.Meta = cloneMeta(d.Meta)
		out = append(out, d)
	}
	slices.SortFunc(out, func(x, y Deployment) int { return cmpString(x.Name, y.Name) })
	return out
}

func cmpString(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// CreateDeployment creates d (ReadyReplicas starts at 0).
func (a *API) CreateDeployment(d Deployment) error {
	a.delay()
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.failure(); err != nil {
		return err
	}
	if _, ok := a.deps[d.Name]; ok {
		return ErrExists
	}
	d.Meta = cloneMeta(d.Meta)
	d.ReadyReplicas = 0
	a.rv++
	d.ResourceVersion = a.rv
	a.deps[d.Name] = d
	a.writes++
	a.emit(Event{Kind: "Deployment", Name: d.Name, Owner: d.OwnerApp})
	return nil
}

// UpdateDeployment updates Image/Replicas/Labels with optimistic concurrency. Changing the
// image or replicas resets ReadyReplicas to 0 (a new rollout starts).
func (a *API) UpdateDeployment(d Deployment) error {
	a.delay()
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.failure(); err != nil {
		return err
	}
	cur, ok := a.deps[d.Name]
	if !ok {
		return ErrNotFound
	}
	if cur.ResourceVersion != d.ResourceVersion {
		return ErrConflict
	}
	if cur.Image != d.Image || cur.Replicas != d.Replicas {
		cur.ReadyReplicas = 0
	}
	cur.Image, cur.Replicas, cur.Labels = d.Image, d.Replicas, maps.Clone(d.Labels)
	a.rv++
	cur.ResourceVersion = a.rv
	a.deps[d.Name] = cur
	a.writes++
	a.emit(Event{Kind: "Deployment", Name: d.Name, Owner: cur.OwnerApp})
	return nil
}

// DeleteDeployment removes a Deployment.
func (a *API) DeleteDeployment(name string) error {
	a.delay()
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.failure(); err != nil {
		return err
	}
	d, ok := a.deps[name]
	if !ok {
		return ErrNotFound
	}
	delete(a.deps, name)
	a.writes++
	a.emit(Event{Kind: "Deployment", Name: name, Owner: d.OwnerApp})
	return nil
}
