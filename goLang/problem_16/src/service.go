// Package service is a small HTTP service wired the way production Go services are:
// structured logs, request IDs, panic recovery, health/readiness probes, embedded assets.
package service

import (
	"context"
	"log/slog"
	"net/http"
)

// Middleware wraps a handler.
type Middleware func(http.Handler) http.Handler

// Chain applies middlewares so that the FIRST one is the OUTERMOST:
// Chain(h, A, B) handles a request as A → B → h.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	// TODO: implement
	return h
}

// RequestID ensures every request has an ID: it reuses an incoming X-Request-ID header
// (if it is 1–64 chars of [A-Za-z0-9-]) or generates 16 random hex chars (crypto/rand).
// The ID is put in the request context (see RequestIDFrom) and echoed in the X-Request-ID response header.
func RequestID(next http.Handler) http.Handler {
	// TODO: implement
	return next
}

// RequestIDFrom returns the request ID stored by RequestID, or "" if none.
func RequestIDFrom(ctx context.Context) string {
	// TODO: implement
	return ""
}

// Logging writes exactly one log record per request at INFO level with the message "request"
// and these attributes: method, path, status (int), bytes (int), duration_ms (int64),
// request_id (string, from the context).
func Logging(logger *slog.Logger) Middleware {
	// TODO: implement
	return func(next http.Handler) http.Handler { return next }
}

// Recover turns a panic into a 500 response with JSON body {"error":"internal error"}
// and logs an ERROR record with message "panic", attribute "panic" (the value as a string)
// and "request_id". It must not swallow http.ErrAbortHandler (re-panic it).
func Recover(logger *slog.Logger) Middleware {
	// TODO: implement
	return func(next http.Handler) http.Handler { return next }
}

// NewApp builds the full handler with all middleware applied (RequestID, Logging, Recover).
//
//	GET /healthz             200 "ok"                          (liveness: the process is up)
//	GET /readyz              200 "ready" or 503 + error text   (readiness: ready() == nil)
//	GET /api/hello?name=X    200 {"message":"hello, X"}        (name defaults to "world"; 400 {"error":...} if > 50 chars)
//	GET /api/panic           panics (to exercise Recover)
//	GET /static/...          files embedded from ./static with go:embed (e.g. /static/index.html)
func NewApp(logger *slog.Logger, ready func() error) http.Handler {
	// TODO: implement
	return http.NotFoundHandler()
}
