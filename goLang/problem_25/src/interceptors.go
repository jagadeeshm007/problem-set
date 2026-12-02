package rpc

import (
	"context"
	"errors"
	"time"

	"google.golang.org/grpc"
)

var ErrBadTraceparent = errors.New("invalid traceparent")

// ParseTraceparent parses a W3C Trace Context header (version 00 only):
//
//	00-<32 lowercase hex trace-id>-<16 lowercase hex parent-id>-<2 hex flags>
//
// Reject anything else: wrong lengths or field count, uppercase or non-hex, version other than 00,
// an all-zero trace-id or parent-id. Sampled = flags bit 0.
func ParseTraceparent(s string) (SpanContext, error) {
	// TODO: implement
	return SpanContext{}, ErrBadTraceparent
}

// FormatTraceparent is the inverse of ParseTraceparent (flags "01" if sampled, else "00").
func FormatTraceparent(sc SpanContext) string {
	// TODO: implement
	return ""
}

// ClientTracing starts a "client" span per call: a child of the span in ctx (same trace, ParentID = its
// SpanID, same Sampled) or a new sampled root if ctx has none. It sends the new span as the "traceparent"
// metadata header, and records the span (with the call's status code) when the call returns.
func ClientTracing(rec *Recorder) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		// TODO: implement
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// ServerTracing starts a "server" span per call: a child of the incoming traceparent, or a new root if it is
// missing or invalid. The handler must run with the span in its ctx (ContextWithSpan) so outgoing calls it
// makes continue the trace. Record the span with the status code of the result.
func ServerTracing(rec *Recorder) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		// TODO: implement
		return handler(ctx, req)
	}
}

type RetryPolicy struct {
	MaxAttempts int // total attempts, including the first
	BaseBackoff time.Duration
	MaxBackoff  time.Duration
	// Idempotent reports whether a method may be retried at all. Never retry the others: the first attempt
	// may have succeeded on the server even though the client saw an error.
	Idempotent func(fullMethod string) bool
	// Sleep waits d or until ctx is done. nil means a real timer that honours ctx (you write that default).
	Sleep func(ctx context.Context, d time.Duration) error
}

// Retry retries only codes.Unavailable and codes.ResourceExhausted, up to MaxAttempts, with "full jitter"
// exponential backoff: before retry n (n = 0, 1, …) wait a random duration in [0, min(MaxBackoff, BaseBackoff·2^n)).
// Never wait past the ctx deadline: if the wait would end after it, give up and return the last error.
func Retry(p RetryPolicy) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		// TODO: implement
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// Recovery turns a panic in a handler into codes.Internal ("internal error") instead of crashing the server.
func Recovery() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		// TODO: implement
		return handler(ctx, req)
	}
}

// ToStatus maps an error returned by business logic to a gRPC status error:
// nil → nil; already a status error → unchanged; ErrNotFound → NotFound; ErrInvalidArgument → InvalidArgument
// (both possibly wrapped; keep the message); context.Canceled → Canceled; context.DeadlineExceeded →
// DeadlineExceeded; anything else → Internal with the message "internal error" (never leak internals to clients).
func ToStatus(err error) error {
	// TODO: implement
	return err
}
