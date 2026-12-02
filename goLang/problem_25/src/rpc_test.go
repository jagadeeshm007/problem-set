package rpc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// fakeOrders fails the first failN calls with failCode, can panic, or delegates to next.
type fakeOrders struct {
	calls    atomic.Int32
	failN    int32
	failCode codes.Code
	panicOn  string
	next     *OrdersClient // if set, GetOrder calls it (a frontend → backend hop)
}

func (f *fakeOrders) GetOrder(ctx context.Context, r *GetOrderRequest) (*Order, error) {
	n := f.calls.Add(1)
	if r.ID == f.panicOn && f.panicOn != "" {
		panic("nil map write in handler")
	}
	if n <= f.failN {
		return nil, status.Error(f.failCode, "try again")
	}
	if f.next != nil {
		return f.next.GetOrder(ctx, r)
	}
	return &Order{ID: r.ID, Status: "PAID", AmountPaise: 49900}, nil
}

func (f *fakeOrders) CreateOrder(ctx context.Context, r *CreateOrderRequest) (*Order, error) {
	n := f.calls.Add(1)
	if n <= f.failN {
		return nil, status.Error(f.failCode, "try again")
	}
	return &Order{ID: "new", AmountPaise: r.AmountPaise}, nil
}

func serve(t *testing.T, impl OrdersServer, server []grpc.UnaryServerInterceptor, client ...grpc.UnaryClientInterceptor) *OrdersClient {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	s := grpc.NewServer(grpc.ChainUnaryInterceptor(server...))
	RegisterOrdersServer(s, impl)
	go s.Serve(lis)
	t.Cleanup(s.Stop)
	cc, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(client...))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cc.Close() })
	return &OrdersClient{CC: cc}
}

func ctxT(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestTraceparent(t *testing.T) {
	sc, err := ParseTraceparent("00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	if err != nil || !sc.Sampled || fmt.Sprintf("%x", sc.TraceID) != "4bf92f3577b34da6a3ce929d0e0e4736" || fmt.Sprintf("%x", sc.SpanID) != "00f067aa0ba902b7" {
		t.Fatalf("parse valid: %+v %v", sc, err)
	}
	if got := FormatTraceparent(sc); got != "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01" {
		t.Fatalf("format = %q", got)
	}
	sc, err = ParseTraceparent("00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-00")
	if err != nil || sc.Sampled {
		t.Fatalf("unsampled: %+v %v", sc, err)
	}
	if FormatTraceparent(sc)[53:] != "00" {
		t.Fatal("unsampled must format flags 00")
	}
	for _, bad := range []string{
		"",
		"00-4BF92F3577B34DA6A3CE929D0E0E4736-00f067aa0ba902b7-01", // uppercase
		"00-00000000000000000000000000000000-00f067aa0ba902b7-01", // zero trace id
		"00-4bf92f3577b34da6a3ce929d0e0e4736-0000000000000000-01", // zero parent id
		"ff-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01", // forbidden version
		"00-4bf92f3577b34da6a3ce929d0e0e473-00f067aa0ba902b7-01",  // short trace id
		"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01-x",
		"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902bg-01", // non-hex
		"00_4bf92f3577b34da6a3ce929d0e0e4736_00f067aa0ba902b7_01",
	} {
		if _, err := ParseTraceparent(bad); !errors.Is(err, ErrBadTraceparent) {
			t.Errorf("ParseTraceparent(%q) err = %v, want ErrBadTraceparent", bad, err)
		}
	}
}

func TestTracePropagatesAcrossTwoHops(t *testing.T) {
	rec := &Recorder{}
	backend := serve(t, &fakeOrders{}, []grpc.UnaryServerInterceptor{ServerTracing(rec)}, ClientTracing(rec))
	frontend := serve(t, &fakeOrders{next: backend}, []grpc.UnaryServerInterceptor{ServerTracing(rec)}, ClientTracing(rec))

	root := SpanContext{TraceID: NewTraceID(), SpanID: NewSpanID(), Sampled: true}
	if _, err := frontend.GetOrder(ContextWithSpan(ctxT(t), root), &GetOrderRequest{ID: "o1"}); err != nil {
		t.Fatal(err)
	}
	spans := rec.Spans()
	if len(spans) != 4 {
		t.Fatalf("want 4 spans (client+server per hop), got %d: %+v", len(spans), spans)
	}
	byParent := map[[8]byte]Span{}
	for _, s := range spans {
		if s.TraceID != root.TraceID {
			t.Fatalf("span %s/%s has a different trace id", s.Kind, s.Name)
		}
		if s.Name != MethodGetOrder || s.Code != codes.OK || s.End.Before(s.Start) || !s.Sampled {
			t.Errorf("bad span: %+v", s)
		}
		byParent[s.ParentID] = s
	}
	// walk root → client → server → client → server
	parent := root.SpanID
	for i, kind := range []string{"client", "server", "client", "server"} {
		s, ok := byParent[parent]
		if !ok || s.Kind != kind {
			t.Fatalf("hop %d: no %s span whose parent is %x (spans: %+v)", i, kind, parent, spans)
		}
		parent = s.SpanID
	}
}

func TestServerTracingBadOrMissingHeader(t *testing.T) {
	rec := &Recorder{}
	c := serve(t, &fakeOrders{}, []grpc.UnaryServerInterceptor{ServerTracing(rec)})
	ctx := metadata.AppendToOutgoingContext(ctxT(t), "traceparent", "garbage")
	c.GetOrder(ctx, &GetOrderRequest{ID: "x"})
	c.GetOrder(ctxT(t), &GetOrderRequest{ID: "y"})
	spans := rec.Spans()
	if len(spans) != 2 {
		t.Fatalf("want 2 server spans, got %d", len(spans))
	}
	for _, s := range spans {
		if s.Kind != "server" || s.ParentID != ([8]byte{}) || s.TraceID == ([16]byte{}) || s.SpanID == ([8]byte{}) {
			t.Errorf("want a fresh root span, got %+v", s)
		}
	}
	if spans[0].TraceID == spans[1].TraceID {
		t.Error("two independent roots share a trace id")
	}
}

func TestRetryBackoffWithJitter(t *testing.T) {
	var sleeps []time.Duration
	p := RetryPolicy{MaxAttempts: 5, BaseBackoff: 100 * time.Millisecond, MaxBackoff: 400 * time.Millisecond,
		Idempotent: func(m string) bool { return m == MethodGetOrder },
		Sleep:      func(_ context.Context, d time.Duration) error { sleeps = append(sleeps, d); return nil }}
	srv := &fakeOrders{failN: 4, failCode: codes.Unavailable}
	c := serve(t, srv, nil, Retry(p))
	o, err := c.GetOrder(ctxT(t), &GetOrderRequest{ID: "o1"})
	if err != nil || o.ID != "o1" {
		t.Fatalf("want success on the 5th attempt: %v", err)
	}
	if srv.calls.Load() != 5 || len(sleeps) != 4 {
		t.Fatalf("calls=%d sleeps=%v; want 5 calls and 4 sleeps", srv.calls.Load(), sleeps)
	}
	caps := []time.Duration{100, 200, 400, 400}
	jitter := false
	for i, d := range sleeps {
		c := caps[i] * time.Millisecond
		if d < 0 || d > c {
			t.Errorf("sleep %d = %v, want within [0, %v]", i, d, c)
		}
		if d < c*95/100 {
			jitter = true
		}
	}
	if !jitter {
		t.Errorf("sleeps %v look like plain exponential backoff; add full jitter", sleeps)
	}
}

func TestRetryGivesUp(t *testing.T) {
	noSleep := func(context.Context, time.Duration) error { return nil }
	idem := func(string) bool { return true }
	cases := []struct {
		name      string
		srv       *fakeOrders
		p         RetryPolicy
		create    bool
		wantCalls int32
		wantCode  codes.Code
	}{
		{"exhausts attempts", &fakeOrders{failN: 99, failCode: codes.Unavailable}, RetryPolicy{MaxAttempts: 3, BaseBackoff: time.Millisecond, MaxBackoff: time.Millisecond, Idempotent: idem, Sleep: noSleep}, false, 3, codes.Unavailable},
		{"resource exhausted is retryable", &fakeOrders{failN: 1, failCode: codes.ResourceExhausted}, RetryPolicy{MaxAttempts: 3, BaseBackoff: time.Millisecond, MaxBackoff: time.Millisecond, Idempotent: idem, Sleep: noSleep}, false, 2, codes.OK},
		{"invalid argument is final", &fakeOrders{failN: 99, failCode: codes.InvalidArgument}, RetryPolicy{MaxAttempts: 3, BaseBackoff: time.Millisecond, MaxBackoff: time.Millisecond, Idempotent: idem, Sleep: noSleep}, false, 1, codes.InvalidArgument},
		{"non-idempotent method is never retried", &fakeOrders{failN: 99, failCode: codes.Unavailable}, RetryPolicy{MaxAttempts: 3, BaseBackoff: time.Millisecond, MaxBackoff: time.Millisecond, Idempotent: func(m string) bool { return m == MethodGetOrder }, Sleep: noSleep}, true, 1, codes.Unavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := serve(t, tc.srv, nil, Retry(tc.p))
			var err error
			if tc.create {
				_, err = c.CreateOrder(ctxT(t), &CreateOrderRequest{AmountPaise: 100})
			} else {
				_, err = c.GetOrder(ctxT(t), &GetOrderRequest{ID: "x"})
			}
			if tc.srv.calls.Load() != tc.wantCalls || status.Code(err) != tc.wantCode {
				t.Fatalf("calls=%d code=%v; want %d, %v", tc.srv.calls.Load(), status.Code(err), tc.wantCalls, tc.wantCode)
			}
		})
	}
}

func TestRetryRespectsDeadline(t *testing.T) {
	srv := &fakeOrders{failN: 99, failCode: codes.Unavailable}
	c := serve(t, srv, nil, Retry(RetryPolicy{MaxAttempts: 10, BaseBackoff: 10 * time.Second, MaxBackoff: 10 * time.Second,
		Idempotent: func(string) bool { return true } /* Sleep: nil → your default */}))
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := c.GetOrder(ctx, &GetOrderRequest{ID: "x"})
	if el := time.Since(start); el > time.Second {
		t.Fatalf("retry slept %v past a 100ms deadline", el)
	}
	if code := status.Code(err); code != codes.Unavailable && code != codes.DeadlineExceeded {
		t.Fatalf("code = %v", code)
	}
}

func TestToStatus(t *testing.T) {
	if ToStatus(nil) != nil {
		t.Fatal("nil must stay nil")
	}
	already := status.Error(codes.PermissionDenied, "nope")
	cases := []struct {
		in   error
		code codes.Code
		msg  string
	}{
		{fmt.Errorf("order o9: %w", ErrNotFound), codes.NotFound, "order o9: not found"},
		{fmt.Errorf("amount -5: %w", ErrInvalidArgument), codes.InvalidArgument, "amount -5: invalid argument"},
		{fmt.Errorf("query: %w", context.Canceled), codes.Canceled, ""},
		{context.DeadlineExceeded, codes.DeadlineExceeded, ""},
		{already, codes.PermissionDenied, "nope"},
		{errors.New("pq: password authentication failed for user admin"), codes.Internal, "internal error"},
	}
	for _, tc := range cases {
		st, ok := status.FromError(ToStatus(tc.in))
		if !ok || st.Code() != tc.code || (tc.msg != "" && st.Message() != tc.msg) {
			t.Errorf("ToStatus(%v) = %v %q, want %v %q", tc.in, st.Code(), st.Message(), tc.code, tc.msg)
		}
	}
}

// Last on purpose: without Recovery, the panic crashes the whole test binary, just like a real server.
func TestRecovery(t *testing.T) {
	rec := &Recorder{}
	c := serve(t, &fakeOrders{panicOn: "boom"}, []grpc.UnaryServerInterceptor{ServerTracing(rec), Recovery()})
	_, err := c.GetOrder(ctxT(t), &GetOrderRequest{ID: "boom"})
	if st, _ := status.FromError(err); st.Code() != codes.Internal || st.Message() != "internal error" {
		t.Fatalf("panic → %v, want Internal \"internal error\" (don't leak the panic value)", err)
	}
	if _, err := c.GetOrder(ctxT(t), &GetOrderRequest{ID: "ok"}); err != nil {
		t.Fatalf("server should keep serving after a panic: %v", err)
	}
	if spans := rec.Spans(); len(spans) != 2 || spans[0].Code != codes.Internal {
		t.Fatalf("the tracing span should record Internal for the recovered panic: %+v", spans)
	}
}
