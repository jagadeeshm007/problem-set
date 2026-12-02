// Package pool provides bounded parallel processing and channel pipelines.
package pool

import (
	"context"
	"errors"
)

// ErrInvalidWorkers is returned when workers < 1.
var ErrInvalidWorkers = errors.New("pool: workers must be >= 1")

// Process calls fn on every input using at most `workers` goroutines at once,
// and returns the results in the SAME ORDER as inputs.
//
// If any fn returns an error, Process cancels the context passed to the other
// calls, starts no new work, and returns that first error (not context.Canceled).
// If the parent ctx is cancelled, Process returns ctx.Err().
// Process must not leak goroutines: when it returns, all its goroutines are done.
func Process[T, R any](ctx context.Context, inputs []T, workers int, fn func(context.Context, T) (R, error)) ([]R, error) {
	// TODO: implement
	return nil, nil
}
