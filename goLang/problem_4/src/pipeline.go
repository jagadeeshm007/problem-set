package pool

import "context"

// Pipeline rules (apply to every function in this file):
//   - The function returns immediately; the work happens in goroutines it starts.
//   - The returned channel is closed when there is no more output.
//   - If ctx is cancelled, goroutines stop (even if nobody is reading) and the channel is closed.
//     So every send must also select on ctx.Done().

// Generate emits items one by one.
func Generate[T any](ctx context.Context, items ...T) <-chan T {
	// TODO: implement
	return nil
}

// Stage applies fn to each value from in, using `workers` goroutines.
// Output order is NOT guaranteed. The output closes after ALL workers finish.
func Stage[T, R any](ctx context.Context, in <-chan T, workers int, fn func(T) R) <-chan R {
	// TODO: implement
	return nil
}

// FanIn merges many channels into one. The output closes when all inputs are closed.
func FanIn[T any](ctx context.Context, chans ...<-chan T) <-chan T {
	// TODO: implement
	return nil
}
