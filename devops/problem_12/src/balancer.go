package netkit

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// ErrNoBackends is returned by NewBalancer for an empty or invalid backend list.
var ErrNoBackends = errors.New("netkit: need at least one valid backend URL")

// Options configures a Balancer.
type Options struct {
	HealthPath     string        // e.g. "/healthz"
	HealthInterval time.Duration // active check period
	Timeout        time.Duration // per proxied attempt and per health check
}

// Balancer is an L7 reverse proxy:
//   - round-robin over HEALTHY backends
//   - passive health: a connection error marks that backend unhealthy immediately
//   - retries: for idempotent methods (GET, HEAD, OPTIONS) a connection error retries on the next
//     healthy backend (each backend at most once per request); non-idempotent requests get 502, no retry
//   - active health: Start(ctx) probes every backend's HealthPath each HealthInterval; 200 → healthy, else unhealthy
//   - no healthy backend → 503
//   - the backend sees X-Forwarded-For with the client IP
type Balancer struct {
	// TODO: your fields
}

// NewBalancer parses backend URLs (all start healthy).
func NewBalancer(backends []string, opts Options) (*Balancer, error) {
	// TODO: implement
	return &Balancer{}, nil
}

// ServeHTTP proxies one request.
func (b *Balancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

// Start runs active health checks until ctx is done. It returns immediately.
func (b *Balancer) Start(ctx context.Context) {
	// TODO: implement
}

// Healthy returns the URLs of healthy backends in their original order.
func (b *Balancer) Healthy() []string {
	// TODO: implement
	return nil
}
