package pubsub

import (
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"
)

// recv gets one message or fails after a timeout (instead of hanging forever).
func recv[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	if ch == nil {
		t.Fatal("Subscribe returned a nil channel")
	}
	select {
	case v, ok := <-ch:
		if !ok {
			t.Fatal("channel closed unexpectedly")
		}
		return v
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for a message")
	}
	panic("unreachable")
}

// assertClosed fails unless ch is closed (after draining buffered messages).
func assertClosed[T any](t *testing.T, ch <-chan T) {
	t.Helper()
	if ch == nil {
		t.Fatal("nil channel")
	}
	timeout := time.After(time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-timeout:
			t.Fatal("channel was not closed")
		}
	}
}

// assertEmpty fails if a message is waiting on ch.
func assertEmpty[T any](t *testing.T, ch <-chan T) {
	t.Helper()
	select {
	case v, ok := <-ch:
		if ok {
			t.Fatalf("unexpected message %v", v)
		}
	default:
	}
}

func TestPublishSubscribe(t *testing.T) {
	b := NewBroker[string](10)
	defer b.Close()
	ch, unsub := b.Subscribe("orders")
	defer unsub()

	for i := range 3 {
		if n := b.Publish("orders", fmt.Sprint("msg", i)); n != 1 {
			t.Fatalf("Publish delivered to %d, want 1", n)
		}
	}
	got := []string{recv(t, ch), recv(t, ch), recv(t, ch)}
	if !slices.Equal(got, []string{"msg0", "msg1", "msg2"}) {
		t.Errorf("got %v, want in-order delivery", got)
	}
}

func TestFanOutAndTopicIsolation(t *testing.T) {
	b := NewBroker[int](4)
	defer b.Close()
	a1, _ := b.Subscribe("a")
	a2, _ := b.Subscribe("a")
	other, _ := b.Subscribe("b")

	if n := b.Publish("a", 42); n != 2 {
		t.Fatalf("Publish delivered to %d, want 2", n)
	}
	if recv(t, a1) != 42 || recv(t, a2) != 42 {
		t.Error("every subscriber of a topic gets the message")
	}
	assertEmpty(t, other)
	if n := b.Publish("nobody-listens", 1); n != 0 {
		t.Errorf("Publish to empty topic = %d, want 0", n)
	}
	if b.Subscribers("a") != 2 || b.Subscribers("b") != 1 || b.Subscribers("zzz") != 0 {
		t.Error("Subscribers count is wrong")
	}
}

func TestUnsubscribe(t *testing.T) {
	b := NewBroker[int](4)
	defer b.Close()
	ch, unsub := b.Subscribe("t")
	keep, _ := b.Subscribe("t")

	unsub()
	assertClosed(t, ch)
	unsub() // idempotent: must not panic with "close of closed channel"

	if n := b.Publish("t", 1); n != 1 {
		t.Errorf("after unsubscribe, Publish delivered to %d, want 1", n)
	}
	if recv(t, keep) != 1 {
		t.Error("remaining subscriber should still receive")
	}
	if b.Subscribers("t") != 1 {
		t.Errorf("Subscribers = %d, want 1", b.Subscribers("t"))
	}
}

func TestSlowSubscriberDoesNotBlockPublisher(t *testing.T) {
	b := NewBroker[int](1)
	defer b.Close()
	slow, _ := b.Subscribe("t") // never reads until the end

	done := make(chan []int)
	go func() {
		var delivered []int
		for i := range 5 {
			delivered = append(delivered, b.Publish("t", i))
		}
		done <- delivered
	}()

	select {
	case delivered := <-done:
		if !slices.Equal(delivered, []int{1, 0, 0, 0, 0}) {
			t.Errorf("delivered = %v, want [1 0 0 0 0]", delivered)
		}
	case <-time.After(time.Second):
		t.Fatal("Publish blocked on a full subscriber")
	}
	if d := b.Dropped(); d != 4 {
		t.Errorf("Dropped = %d, want 4", d)
	}
	if v := recv(t, slow); v != 0 {
		t.Errorf("slow subscriber got %d, want the first message (0)", v)
	}
}

func TestClose(t *testing.T) {
	b := NewBroker[int](4)
	c1, unsub1 := b.Subscribe("x")
	c2, _ := b.Subscribe("y")

	b.Close()
	assertClosed(t, c1)
	assertClosed(t, c2)
	b.Close() // idempotent
	unsub1()  // unsubscribe after close is a no-op

	if n := b.Publish("x", 1); n != 0 {
		t.Errorf("Publish after Close = %d, want 0", n)
	}
	late, unsubLate := b.Subscribe("x")
	assertClosed(t, late)
	unsubLate()
}

// The classic bug: Publish sends on a channel that unsubscribe/Close just closed
// -> "panic: send on closed channel". Run with -race (make test does).
func TestConcurrentChaos(t *testing.T) {
	b := NewBroker[int](8)
	var wg sync.WaitGroup
	stop := make(chan struct{})

	for range 8 { // publishers
		wg.Go(func() {
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
					b.Publish(fmt.Sprint("topic", i%3), i)
				}
			}
		})
	}
	for range 8 { // churning subscribers
		wg.Go(func() {
			for i := range 200 {
				ch, unsub := b.Subscribe(fmt.Sprint("topic", i%3))
				if ch == nil {
					return
				}
				for range 3 {
					select {
					case <-ch:
					default:
					}
				}
				unsub()
				_ = b.Subscribers("topic0")
				_ = b.Dropped()
			}
		})
	}
	time.Sleep(100 * time.Millisecond)
	b.Close() // while everything is still running
	time.Sleep(20 * time.Millisecond)
	close(stop)

	waitDone := make(chan struct{})
	go func() { wg.Wait(); close(waitDone) }()
	select {
	case <-waitDone:
	case <-time.After(5 * time.Second):
		t.Fatal("goroutines stuck: something blocks (a Publish? an unsubscribe?)")
	}
}

func BenchmarkPublish(b *testing.B) {
	br := NewBroker[int](1024)
	defer br.Close()
	for range 10 {
		ch, _ := br.Subscribe("bench")
		go func() {
			for range ch {
			}
		}()
	}
	for b.Loop() {
		br.Publish("bench", 1)
	}
}
