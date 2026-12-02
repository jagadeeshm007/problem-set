// Package rpc — PROVIDED: read it, don't edit it.
//
// This file stands in for what protoc-gen-go-grpc would generate (a ServiceDesc, a client, a server interface),
// with a JSON codec instead of protobuf, so the problem needs no protoc. Interceptors don't care about the codec.
// It also provides a tiny tracing model, the subset of OpenTelemetry you need to see how propagation works.
package rpc

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/encoding"
)

// ---- domain ----

var (
	ErrNotFound        = errors.New("not found")
	ErrInvalidArgument = errors.New("invalid argument")
)

type GetOrderRequest struct{ ID string }
type CreateOrderRequest struct{ AmountPaise int64 }
type Order struct {
	ID          string
	Status      string
	AmountPaise int64
}

// ---- "generated" service code ----

const (
	MethodGetOrder    = "/orders.v1.Orders/GetOrder"    // idempotent
	MethodCreateOrder = "/orders.v1.Orders/CreateOrder" // NOT idempotent
)

type OrdersServer interface {
	GetOrder(context.Context, *GetOrderRequest) (*Order, error)
	CreateOrder(context.Context, *CreateOrderRequest) (*Order, error)
}

func unary[Req any](method string, call func(OrdersServer, context.Context, *Req) (*Order, error)) grpc.MethodDesc {
	return grpc.MethodDesc{
		MethodName: method[len("/orders.v1.Orders/"):],
		Handler: func(srv any, ctx context.Context, dec func(any) error, ic grpc.UnaryServerInterceptor) (any, error) {
			in := new(Req)
			if err := dec(in); err != nil {
				return nil, err
			}
			h := func(ctx context.Context, req any) (any, error) { return call(srv.(OrdersServer), ctx, req.(*Req)) }
			if ic == nil {
				return h(ctx, in)
			}
			return ic(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: method}, h)
		},
	}
}

var ordersDesc = grpc.ServiceDesc{
	ServiceName: "orders.v1.Orders",
	HandlerType: (*OrdersServer)(nil),
	Methods: []grpc.MethodDesc{
		unary(MethodGetOrder, OrdersServer.GetOrder),
		unary(MethodCreateOrder, OrdersServer.CreateOrder),
	},
}

func RegisterOrdersServer(s *grpc.Server, impl OrdersServer) { s.RegisterService(&ordersDesc, impl) }

type OrdersClient struct{ CC grpc.ClientConnInterface }

func (c OrdersClient) GetOrder(ctx context.Context, in *GetOrderRequest, opts ...grpc.CallOption) (*Order, error) {
	out := new(Order)
	return out, c.CC.Invoke(ctx, MethodGetOrder, in, out, append(opts, grpc.CallContentSubtype("json"))...)
}

func (c OrdersClient) CreateOrder(ctx context.Context, in *CreateOrderRequest, opts ...grpc.CallOption) (*Order, error) {
	out := new(Order)
	return out, c.CC.Invoke(ctx, MethodCreateOrder, in, out, append(opts, grpc.CallContentSubtype("json"))...)
}

type jsonCodec struct{}

func (jsonCodec) Marshal(v any) ([]byte, error)   { return json.Marshal(v) }
func (jsonCodec) Unmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }
func (jsonCodec) Name() string                    { return "json" }
func init()                                       { encoding.RegisterCodec(jsonCodec{}) }

// ---- tracing model ----

type SpanContext struct {
	TraceID [16]byte
	SpanID  [8]byte
	Sampled bool
}

type Span struct {
	SpanContext
	ParentID   [8]byte // zero for a root span
	Name       string  // the full gRPC method
	Kind       string  // "client" or "server"
	Code       codes.Code
	Start, End time.Time
}

type Recorder struct {
	mu    sync.Mutex
	spans []Span
}

func (r *Recorder) Record(s Span) { r.mu.Lock(); r.spans = append(r.spans, s); r.mu.Unlock() }
func (r *Recorder) Spans() []Span {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Span(nil), r.spans...)
}

type spanKey struct{}

func ContextWithSpan(ctx context.Context, sc SpanContext) context.Context {
	return context.WithValue(ctx, spanKey{}, sc)
}

func SpanFromContext(ctx context.Context) (SpanContext, bool) {
	sc, ok := ctx.Value(spanKey{}).(SpanContext)
	return sc, ok
}

func NewTraceID() (id [16]byte) { rand.Read(id[:]); return }
func NewSpanID() (id [8]byte)   { rand.Read(id[:]); return }
