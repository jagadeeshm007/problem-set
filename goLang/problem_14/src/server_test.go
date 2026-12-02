package miniredis

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *fakeClock) Add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

type client struct {
	t    *testing.T
	conn net.Conn
	r    *bufio.Reader
}

// start runs a server on a random port and returns a dial function.
func start(t *testing.T) (*Server, *fakeClock, func() *client) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer()
	clk := &fakeClock{t: time.Unix(1_700_000_000, 0)}
	s.Now = clk.Now
	done := make(chan error, 1)
	go func() { done <- s.Serve(l) }()
	t.Cleanup(func() {
		s.Close()
		select {
		case err := <-done:
			if !errors.Is(err, ErrServerClosed) {
				t.Errorf("Serve returned %v, want ErrServerClosed", err)
			}
		case <-time.After(2 * time.Second):
			t.Error("Serve did not return after Close")
		}
	})
	dial := func() *client {
		c, err := net.Dial("tcp", l.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		c.SetDeadline(time.Now().Add(2 * time.Second))
		t.Cleanup(func() { c.Close() })
		return &client{t, c, bufio.NewReader(c)}
	}
	return s, clk, dial
}

// cmd encodes a command as a RESP array of bulk strings.
func cmd(args ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(a), a)
	}
	return b.String()
}

// do sends one command and returns the reply in a compact form: "+OK", ":3", "$hello", "$<nil>", "-ERR ..."
func (c *client) do(args ...string) string {
	c.t.Helper()
	if _, err := c.conn.Write([]byte(cmd(args...))); err != nil {
		c.t.Fatalf("write: %v", err)
	}
	return c.read()
}

func (c *client) read() string {
	c.t.Helper()
	v, err := ReadValue(c.r)
	if err != nil {
		c.t.Fatalf("read reply: %v", err)
	}
	switch v.Kind {
	case Integer:
		return fmt.Sprintf(":%d", v.Int)
	case BulkString:
		if v.Null {
			return "$<nil>"
		}
		return "$" + v.Str
	default:
		return string(v.Kind) + v.Str
	}
}

func TestServer_Commands(t *testing.T) {
	_, _, dial := start(t)
	c := dial()
	steps := []struct {
		args []string
		want string
	}{
		{[]string{"PING"}, "+PONG"},
		{[]string{"ping", "hi"}, "$hi"},
		{[]string{"ECHO", "hello world"}, "$hello world"},
		{[]string{"GET", "k"}, "$<nil>"},
		{[]string{"SET", "k", "v1"}, "+OK"},
		{[]string{"get", "k"}, "$v1"},
		{[]string{"SET", "k", "v2"}, "+OK"},
		{[]string{"GET", "k"}, "$v2"},
		{[]string{"EXISTS", "k", "nope", "k"}, ":2"},
		{[]string{"INCR", "n"}, ":1"},
		{[]string{"INCR", "n"}, ":2"},
		{[]string{"INCR", "k"}, "-ERR value is not an integer or out of range"},
		{[]string{"DEL", "k", "n", "missing"}, ":2"},
		{[]string{"GET", "k"}, "$<nil>"},
		{[]string{"FLY"}, "-ERR unknown command 'fly'"},
		{[]string{"GET"}, "-ERR wrong number of arguments for 'get' command"},
		{[]string{"SET", "a", "b", "PX", "10"}, "-ERR syntax error"},
		{[]string{"SET", "a", "b", "EX", "zero"}, "-ERR syntax error"},
		{[]string{"PING"}, "+PONG"}, // connection still usable after errors
	}
	for _, s := range steps {
		if got := c.do(s.args...); got != s.want {
			t.Errorf("%v -> %q, want %q", s.args, got, s.want)
		}
	}
}

func TestServer_Expiry(t *testing.T) {
	_, clk, dial := start(t)
	c := dial()
	if got := c.do("SET", "session", "abc", "EX", "10"); got != "+OK" {
		t.Fatalf("SET EX -> %q", got)
	}
	clk.Add(9 * time.Second)
	if got := c.do("GET", "session"); got != "$abc" {
		t.Errorf("before expiry -> %q", got)
	}
	clk.Add(time.Second)
	if got := c.do("GET", "session"); got != "$<nil>" {
		t.Errorf("after expiry -> %q, want nil", got)
	}
	if got := c.do("EXISTS", "session"); got != ":0" {
		t.Errorf("EXISTS after expiry -> %q", got)
	}
	c.do("SET", "session", "new", "EX", "5")
	c.do("SET", "session", "plain") // plain SET clears the TTL
	clk.Add(time.Hour)
	if got := c.do("GET", "session"); got != "$plain" {
		t.Errorf("SET without EX must remove the old TTL, got %q", got)
	}
}

func TestServer_Pipelining(t *testing.T) {
	_, _, dial := start(t)
	c := dial()
	var batch strings.Builder
	for i := range 100 {
		batch.WriteString(cmd("SET", fmt.Sprint("k", i), fmt.Sprint(i)))
	}
	batch.WriteString(cmd("GET", "k99"))
	if _, err := c.conn.Write([]byte(batch.String())); err != nil {
		t.Fatal(err)
	}
	for i := range 100 {
		if got := c.read(); got != "+OK" {
			t.Fatalf("reply %d = %q", i, got)
		}
	}
	if got := c.read(); got != "$99" {
		t.Errorf("last pipelined reply = %q", got)
	}
}

func TestServer_ConcurrentIncr(t *testing.T) {
	_, _, dial := start(t)
	var wg sync.WaitGroup
	for range 20 {
		c := dial()
		wg.Go(func() {
			for range 100 {
				c.do("INCR", "counter")
			}
		})
	}
	wg.Wait()
	if got := dial().do("GET", "counter"); got != "$2000" {
		t.Errorf("counter = %q, want $2000 (lost updates?)", got)
	}
}

func TestServer_ProtocolErrorClosesConnection(t *testing.T) {
	_, _, dial := start(t)
	c := dial()
	c.conn.Write([]byte("*1\r\n$abc\r\n"))
	if got := c.read(); got != "-ERR Protocol error" {
		t.Errorf("reply = %q", got)
	}
	if _, err := ReadValue(c.r); err == nil {
		t.Error("connection should be closed after a protocol error")
	}
}

func TestServer_CloseDisconnectsClientsAndLeaksNothing(t *testing.T) {
	before := runtime.NumGoroutine()
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	s := NewServer()
	done := make(chan error, 1)
	go func() { done <- s.Serve(l) }()

	var conns []net.Conn
	for range 5 {
		c, err := net.Dial("tcp", l.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		conns = append(conns, c)
	}
	time.Sleep(50 * time.Millisecond)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, ErrServerClosed) {
		t.Errorf("Serve = %v", err)
	}
	for _, c := range conns {
		c.SetReadDeadline(time.Now().Add(time.Second))
		if _, err := c.Read(make([]byte, 1)); err == nil {
			t.Error("client connection still open after Close")
		}
		c.Close()
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("goroutine leak: %d before, %d after", before, runtime.NumGoroutine())
		}
		time.Sleep(10 * time.Millisecond)
	}
}
