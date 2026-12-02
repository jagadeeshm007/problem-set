package scheduler

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// All tests run inside a synctest bubble: time is fake and exact, and the test
// fails if any goroutine is still alive at the end, so Shutdown must clean up.

type log struct {
	mu    sync.Mutex
	start time.Time
	evts  []string
}

func newLog() *log { return &log{start: time.Now()} }

func (l *log) job(name string) Job {
	return func(context.Context) {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.evts = append(l.evts, name+"@"+time.Since(l.start).String())
	}
}

func (l *log) get() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.evts)
}

func shutdown(t *testing.T, s *Scheduler) {
	t.Helper()
	if err := s.Shutdown(context.Background()); err != nil {
		t.Errorf("Shutdown: %v", err)
	}
}

func TestRunsAtDueTimeInOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLog()
		s := New(2)
		s.After(3*time.Second, l.job("c"))
		s.After(time.Second, l.job("a"))
		s.After(2*time.Second, l.job("b"))
		s.After(-time.Hour, l.job("now")) // past = immediately

		time.Sleep(5 * time.Second)
		want := []string{"now@0s", "a@1s", "b@2s", "c@3s"}
		if got := l.get(); !slices.Equal(got, want) {
			t.Errorf("ran %v, want %v", got, want)
		}
		shutdown(t, s)
	})
}

func TestEarlierJobWakesScheduler(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLog()
		s := New(1)
		s.After(time.Hour, l.job("late"))
		time.Sleep(time.Second)
		s.After(time.Second, l.job("early")) // due at t=2s, before "late"
		time.Sleep(5 * time.Second)
		if got := l.get(); !slices.Equal(got, []string{"early@2s"}) {
			t.Errorf("ran %v, want [early@2s]: the scheduler kept sleeping until the old earliest job", got)
		}
		shutdown(t, s)
	})
}

func TestSameTimeIsFIFO(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLog()
		s := New(1)
		at := time.Now().Add(time.Second)
		for _, n := range []string{"1", "2", "3", "4", "5"} {
			s.Schedule(at, l.job(n))
		}
		time.Sleep(2 * time.Second)
		want := []string{"1@1s", "2@1s", "3@1s", "4@1s", "5@1s"}
		if got := l.get(); !slices.Equal(got, want) {
			t.Errorf("ran %v, want %v", got, want)
		}
		shutdown(t, s)
	})
}

func TestWorkerLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var finished []time.Duration
		start := time.Now()
		s := New(2)
		for range 5 {
			s.After(0, func(context.Context) {
				time.Sleep(time.Second)
				mu.Lock()
				finished = append(finished, time.Since(start))
				mu.Unlock()
			})
		}
		time.Sleep(10 * time.Second)
		mu.Lock()
		got := slices.Clone(finished)
		mu.Unlock()
		want := []time.Duration{time.Second, time.Second, 2 * time.Second, 2 * time.Second, 3 * time.Second}
		if !slices.Equal(got, want) {
			t.Errorf("finish times %v, want %v (2 workers, 5 one-second jobs)", got, want)
		}
		shutdown(t, s)
	})
}

func TestCancelAndPending(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLog()
		s := New(1)
		id1, err := s.After(time.Second, l.job("keep"))
		if err != nil {
			t.Fatal(err)
		}
		id2, _ := s.After(2*time.Second, l.job("cancelled"))
		if s.Pending() != 2 {
			t.Errorf("Pending = %d, want 2", s.Pending())
		}
		if !s.Cancel(id2) {
			t.Error("Cancel of a pending job should return true")
		}
		if s.Cancel(id2) || s.Cancel(9999) {
			t.Error("Cancel of an unknown/already-cancelled job should return false")
		}
		time.Sleep(3 * time.Second)
		if s.Cancel(id1) {
			t.Error("Cancel of a job that already ran should return false")
		}
		if got := l.get(); !slices.Equal(got, []string{"keep@1s"}) {
			t.Errorf("ran %v", got)
		}
		if s.Pending() != 0 {
			t.Errorf("Pending = %d, want 0", s.Pending())
		}
		shutdown(t, s)
	})
}

func TestShutdownWaitsForRunningJobs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLog()
		s := New(2)
		s.After(0, func(context.Context) { time.Sleep(2 * time.Second); l.job("slow")(nil) })
		s.After(time.Hour, l.job("never"))
		time.Sleep(time.Millisecond)

		start := time.Now()
		shutdown(t, s)
		if d := time.Since(start); d < 2*time.Second-time.Millisecond {
			t.Errorf("Shutdown returned after %v; it must wait for the running job", d)
		}
		if got := l.get(); !slices.Equal(got, []string{"slow@2s"}) {
			t.Errorf("ran %v", got)
		}
		if _, err := s.After(0, l.job("late")); !errors.Is(err, ErrClosed) {
			t.Errorf("Schedule after Shutdown = %v, want ErrClosed", err)
		}
	})
}

func TestShutdownDeadlineCancelsJobs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var sawCancel bool
		s := New(1)
		s.After(0, func(ctx context.Context) {
			<-ctx.Done() // a job that only stops when told to
			sawCancel = true
		})
		time.Sleep(time.Millisecond)

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := s.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Shutdown = %v, want DeadlineExceeded", err)
		}
		if !sawCancel {
			t.Error("the running job's ctx should have been cancelled before Shutdown returned")
		}
	})
}
