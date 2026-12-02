package stream

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func opts() Options {
	return Options{Group: "g1", Topic: "events", DLQTopic: "events.dlq", MaxRetries: 2,
		RetryBackoff: time.Millisecond, PollInterval: 2 * time.Millisecond, BatchSize: 10}
}

// produce writes n events: keys user0..user(k-1), value = per-key sequence number.
func produce(b *Broker, n, keys int) {
	seq := map[string]int{}
	for i := range n {
		key := fmt.Sprint("user", i%keys)
		b.Produce("events", key, fmt.Sprint("evt-", i), []byte(strconv.Itoa(seq[key])))
		seq[key]++
	}
}

// runUntil runs the consumer until cond() is true (or 5s), then cancels and waits for Run.
func runUntil(t *testing.T, c *Consumer, cond func() bool) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			cancel()
			<-done
			t.Fatal("condition not reached within 5s")
		}
		time.Sleep(2 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v, want nil after cancel", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after ctx cancel")
	}
}

type recorder struct {
	mu    sync.Mutex
	byKey map[string][]int
	ids   map[string]int
	total int
}

func newRecorder() *recorder { return &recorder{byKey: map[string][]int{}, ids: map[string]int{}} }

func (r *recorder) handle(_ context.Context, m Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, _ := strconv.Atoi(string(m.Value))
	r.byKey[m.Key] = append(r.byKey[m.Key], n)
	r.ids[m.ID]++
	r.total++
	return nil
}

func (r *recorder) count() int { r.mu.Lock(); defer r.mu.Unlock(); return r.total }

func TestConsumer_ProcessesAllInOrderAndCommits(t *testing.T) {
	before := runtime.NumGoroutine()
	b := NewBroker()
	b.CreateTopic("events", 4)
	produce(b, 200, 13)
	rec := newRecorder()
	runUntil(t, NewConsumer(b, opts(), rec.handle), func() bool { return rec.count() >= 200 })

	if rec.count() != 200 {
		t.Errorf("processed %d, want 200", rec.count())
	}
	for key, seqs := range rec.byKey {
		for i, s := range seqs {
			if s != i {
				t.Fatalf("key %s processed out of order: %v", key, seqs)
			}
		}
	}
	for p := range 4 {
		if got, want := b.Committed("g1", "events", p), int64(len(partition(b, p))); got != want {
			t.Errorf("partition %d committed %d, want %d", p, got, want)
		}
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("goroutine leak: %d before, %d after", before, runtime.NumGoroutine())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func partition(b *Broker, p int) []Message {
	var out []Message
	for _, m := range b.Messages("events") {
		if m.Partition == p {
			out = append(out, m)
		}
	}
	return out
}

func TestConsumer_ResumesFromCommittedOffset(t *testing.T) {
	b := NewBroker()
	b.CreateTopic("events", 2)
	produce(b, 50, 5)
	rec1 := newRecorder()
	runUntil(t, NewConsumer(b, opts(), rec1.handle), func() bool { return rec1.count() >= 50 })

	produce(b, 30, 5) // new events arrive while "down"
	rec2 := newRecorder()
	runUntil(t, NewConsumer(b, opts(), rec2.handle), func() bool { return rec2.count() >= 30 })
	time.Sleep(20 * time.Millisecond)
	if rec2.count() != 30 {
		t.Errorf("second consumer processed %d, want only the 30 new ones", rec2.count())
	}
}

// A crash mid-processing redelivers uncommitted messages; Dedup makes the effect exactly-once.
func TestConsumer_AtLeastOnceWithIdempotentSink(t *testing.T) {
	b := NewBroker()
	b.CreateTopic("events", 3)
	produce(b, 90, 9)

	dedup := NewDedup(1000)
	var applied atomic.Int64
	var deliveries atomic.Int64
	var gate atomic.Bool // when set, handler blocks until shutdown => interrupted processing
	sink := func(ctx context.Context, m Message) error {
		deliveries.Add(1)
		if gate.Load() && m.Offset%2 == 1 {
			<-ctx.Done()
			return ctx.Err()
		}
		if !dedup.Seen(m.ID) {
			applied.Add(1)
		}
		return nil
	}

	gate.Store(true)
	runUntil(t, NewConsumer(b, opts(), sink), func() bool { return deliveries.Load() >= 3 })
	gate.Store(false)
	runUntil(t, NewConsumer(b, opts(), sink), func() bool { return applied.Load() >= 90 })
	time.Sleep(20 * time.Millisecond)

	if applied.Load() != 90 {
		t.Errorf("applied %d effects, want exactly 90", applied.Load())
	}
	if deliveries.Load() < 90 {
		t.Errorf("deliveries %d < 90: messages were lost (committed before processing?)", deliveries.Load())
	}
}

func TestConsumer_RetriesThenDLQ(t *testing.T) {
	b := NewBroker()
	b.CreateTopic("events", 1)
	b.Produce("events", "k", "ok-1", []byte("a"))
	b.Produce("events", "k", "poison", []byte("b"))
	b.Produce("events", "k", "flaky", []byte("c"))
	b.Produce("events", "k", "ok-2", []byte("d"))

	var mu sync.Mutex
	attempts := map[string]int{}
	var processed []string
	h := func(_ context.Context, m Message) error {
		mu.Lock()
		defer mu.Unlock()
		attempts[m.ID]++
		switch {
		case m.ID == "poison":
			return errors.New("cannot parse")
		case m.ID == "flaky" && attempts[m.ID] < 3:
			return errors.New("timeout")
		}
		processed = append(processed, m.ID)
		return nil
	}
	runUntil(t, NewConsumer(b, opts(), h), func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(processed) == 3
	})

	if attempts["poison"] != 3 || attempts["flaky"] != 3 {
		t.Errorf("attempts = %v, want poison=3 flaky=3 (MaxRetries=2)", attempts)
	}
	if strings.Join(processed, ",") != "ok-1,flaky,ok-2" {
		t.Errorf("processed = %v", processed)
	}
	dlq := b.Messages("events.dlq")
	if len(dlq) != 1 || dlq[0].ID != "poison" || dlq[0].Key != "k" || string(dlq[0].Value) != "b" {
		t.Errorf("DLQ = %+v, want exactly the poison message", dlq)
	}
	if got := b.Committed("g1", "events", 0); got != 4 {
		t.Errorf("committed = %d, want 4 (past the poison message)", got)
	}
}

func TestConsumer_PartitionsRunInParallel(t *testing.T) {
	b := NewBroker()
	b.CreateTopic("events", 4)
	for p := range 4 {
		key := keyFor(p, 4)
		for i := range 5 {
			b.Produce("events", key, fmt.Sprint(p, "-", i), nil)
		}
	}
	var n atomic.Int32
	start := time.Now()
	runUntil(t, NewConsumer(b, opts(), func(context.Context, Message) error {
		time.Sleep(40 * time.Millisecond)
		n.Add(1)
		return nil
	}), func() bool { return n.Load() >= 20 })
	if d := time.Since(start); d > 600*time.Millisecond {
		t.Errorf("took %v: 4 partitions x 5 msgs x 40ms should take ~200ms in parallel", d)
	}
}

// keyFor finds a key that the broker routes to partition p.
func keyFor(p, n int) string {
	for k := 0; ; k++ {
		if key := fmt.Sprint("k", k); fnvPartition(key, n) == p {
			return key
		}
	}
}

func fnvPartition(key string, n int) int {
	b := NewBroker()
	b.CreateTopic("x", n)
	return b.Produce("x", key, "", nil).Partition
}

func TestDedup(t *testing.T) {
	d := NewDedup(2)
	if d.Seen("a") || !d.Seen("a") {
		t.Fatal("Seen should be false then true")
	}
	d.Seen("b")
	d.Seen("c") // evicts a (oldest)
	if d.Seen("a") {
		t.Error("a should have been evicted (bounded memory)")
	}
	if !d.Seen("c") {
		t.Error("c should still be remembered")
	}

	d2 := NewDedup(100)
	var firsts atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if !d2.Seen("same") {
				firsts.Add(1)
			}
		})
	}
	wg.Wait()
	if firsts.Load() != 1 {
		t.Errorf("%d goroutines saw 'same' as new; check-and-set must be atomic", firsts.Load())
	}
}
