// Package scheduler runs jobs at specific times with a bounded worker pool,
// like a tiny in-process cron / delayed-job queue.
package scheduler

import (
	"context"
	"errors"
	"time"
)

// ErrClosed is returned by Schedule after Shutdown has started.
var ErrClosed = errors.New("scheduler: closed")

// ID identifies a scheduled job.
type ID uint64

// Job is the work to run. ctx is cancelled if Shutdown's deadline expires while it runs.
type Job func(ctx context.Context)

// Scheduler runs each job at (or as soon as possible after) its due time.
//   - Due jobs run in due-time order; jobs with the same due time run in the order scheduled.
//   - At most `workers` jobs run at the same time.
//   - Scheduling a job EARLIER than everything pending must wake the scheduler up
//     (don't sleep until the old earliest job).
//   - Never busy-wait (no polling loops with tiny sleeps).
type Scheduler struct {
	// TODO: your fields
}

// New starts a scheduler with the given number of workers (minimum 1).
func New(workers int) *Scheduler {
	// TODO: implement
	return &Scheduler{}
}

// Schedule runs job at time at. A time in the past means "now".
func (s *Scheduler) Schedule(at time.Time, job Job) (ID, error) {
	// TODO: implement
	return 0, nil
}

// After is Schedule(time.Now().Add(d), job).
func (s *Scheduler) After(d time.Duration, job Job) (ID, error) {
	return s.Schedule(time.Now().Add(d), job)
}

// Cancel removes a job that has not started yet. It reports whether the job was removed.
func (s *Scheduler) Cancel(id ID) bool {
	// TODO: implement
	return false
}

// Pending returns the number of jobs waiting to start.
func (s *Scheduler) Pending() int {
	// TODO: implement
	return 0
}

// Shutdown stops accepting jobs, drops jobs that have not started, and waits for
// running jobs to finish. If ctx ends first, it cancels the running jobs' context
// and returns ctx.Err() (after they have returned). All goroutines must be gone when it returns.
func (s *Scheduler) Shutdown(ctx context.Context) error {
	// TODO: implement
	return nil
}
