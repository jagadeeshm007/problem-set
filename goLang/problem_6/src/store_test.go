package kvstore

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestStore_SetGetDelete(t *testing.T) {
	s := NewStore()
	s.Set("a", []byte("1"), 0)
	if v, ok := s.Get("a"); !ok || string(v) != "1" {
		t.Fatalf("Get(a) = %q, %v", v, ok)
	}
	s.Set("a", []byte("2"), 0)
	if v, _ := s.Get("a"); string(v) != "2" {
		t.Errorf("overwrite: Get(a) = %q, want 2", v)
	}
	if !s.Delete("a") || s.Delete("a") {
		t.Error("Delete should return true once, then false")
	}
	if _, ok := s.Get("a"); ok {
		t.Error("deleted key still present")
	}
}

func TestStore_CopiesValues(t *testing.T) {
	s := NewStore()
	in := []byte("hello")
	s.Set("k", in, 0)
	in[0] = 'J' // caller reuses its buffer

	out, _ := s.Get("k")
	if string(out) != "hello" {
		t.Fatalf("Set did not copy: stored value changed to %q", out)
	}
	out[0] = 'Y' // caller modifies the result
	again, _ := s.Get("k")
	if string(again) != "hello" {
		t.Fatalf("Get did not copy: stored value changed to %q", again)
	}
}

func TestStore_Keys(t *testing.T) {
	s := NewStore()
	for _, k := range []string{"c", "a", "b"} {
		s.Set(k, nil, 0)
	}
	if got := s.Keys(); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("Keys = %v", got)
	}
}

// synctest runs the function in a "bubble" with a fake clock: time.Sleep returns
// instantly once every goroutine in the bubble is blocked, and time.Now() jumps ahead.
// Your code just uses the normal time package and doesn't need to know about it.
func TestStore_TTL(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewStore()
		s.Set("short", []byte("x"), time.Second)
		s.Set("forever", []byte("y"), 0)
		s.Set("negative", []byte("z"), -time.Second) // <= 0 means never expires

		time.Sleep(999 * time.Millisecond)
		if _, ok := s.Get("short"); !ok {
			t.Fatal("short expired too early")
		}
		time.Sleep(2 * time.Millisecond)
		if _, ok := s.Get("short"); ok {
			t.Fatal("short should have expired")
		}
		if got := s.Keys(); !slices.Equal(got, []string{"forever", "negative"}) {
			t.Errorf("Keys = %v, expired keys must be hidden", got)
		}
		if s.Delete("short") {
			t.Error("Delete of an expired key should return false")
		}
	})
}

func TestStore_SetResetsTTL(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewStore()
		s.Set("k", []byte("1"), time.Second)
		time.Sleep(800 * time.Millisecond)
		s.Set("k", []byte("2"), 0) // now permanent
		time.Sleep(time.Hour)
		if v, ok := s.Get("k"); !ok || string(v) != "2" {
			t.Errorf("Get = %q, %v; overwriting must replace the ttl", v, ok)
		}
	})
}

func TestStore_Purge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewStore()
		s.Set("a", nil, time.Second)
		s.Set("b", nil, time.Second)
		s.Set("c", nil, 0)
		time.Sleep(2 * time.Second)
		if s.Len() != 3 {
			t.Errorf("Len before purge = %d, want 3 (expired entries are still stored)", s.Len())
		}
		if n := s.Purge(); n != 2 {
			t.Errorf("Purge = %d, want 2", n)
		}
		if s.Len() != 1 {
			t.Errorf("Len after purge = %d, want 1", s.Len())
		}
	})
}

// If the janitor goroutine does not exit when ctx is cancelled, synctest
// fails this test with "deadlock: ... blocked goroutines remain".
func TestStore_Janitor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		s := NewStore()
		s.StartJanitor(ctx, 100*time.Millisecond)
		for i := range 3 {
			s.Set(fmt.Sprint(i), nil, time.Second)
		}
		s.Set("keep", nil, 0)

		time.Sleep(1500 * time.Millisecond)
		synctest.Wait()
		if s.Len() != 1 {
			t.Errorf("Len = %d, want 1: the janitor should have purged expired keys", s.Len())
		}
		cancel()
		synctest.Wait()
	})
}

func TestStore_Concurrent(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup
	for g := range 20 {
		wg.Go(func() {
			for i := range 200 {
				k := fmt.Sprint(i % 10)
				s.Set(k, []byte{byte(g)}, time.Duration(i%3)*time.Millisecond)
				s.Get(k)
				s.Keys()
				if i%50 == 0 {
					s.Purge()
					s.Delete(k)
				}
			}
		})
	}
	wg.Wait()
}
