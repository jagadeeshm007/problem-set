// Package pubsub is an in-process, topic-based publish/subscribe broker.
package pubsub

// Broker fans messages out to subscribers of a topic.
// All methods are safe for concurrent use, in any combination, at any time.
type Broker[T any] struct {
	// TODO: your fields
}

// NewBroker creates a broker. Each subscriber's channel has `buffer` capacity (minimum 0).
func NewBroker[T any](buffer int) *Broker[T] {
	// TODO: implement
	return &Broker[T]{}
}

// Subscribe returns a channel of messages for topic and a function that unsubscribes.
//   - unsubscribe closes the channel. It is idempotent and safe to call after Close.
//   - After Close, Subscribe returns an already-closed channel.
func (b *Broker[T]) Subscribe(topic string) (msgs <-chan T, unsubscribe func()) {
	// TODO: implement
	return nil, func() {}
}

// Publish sends msg to every current subscriber of topic and returns how many received it.
// Publish NEVER blocks: if a subscriber's buffer is full, that subscriber misses the message
// and the drop counter increases. Messages from one publisher arrive in order.
// After Close, Publish returns 0.
func (b *Broker[T]) Publish(topic string, msg T) int {
	// TODO: implement
	return 0
}

// Dropped returns how many deliveries were skipped because a buffer was full.
func (b *Broker[T]) Dropped() uint64 {
	// TODO: implement
	return 0
}

// Subscribers returns the number of active subscribers on topic.
func (b *Broker[T]) Subscribers(topic string) int {
	// TODO: implement
	return 0
}

// Close unsubscribes everyone (closing their channels). It is idempotent.
func (b *Broker[T]) Close() {
	// TODO: implement
}
