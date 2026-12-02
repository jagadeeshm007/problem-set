package stream

import (
	"context"
	"time"
)

// Handler processes one message. Returning an error means "not processed".
type Handler func(ctx context.Context, m Message) error

// Options configures a Consumer.
type Options struct {
	Group        string
	Topic        string
	DLQTopic     string        // where poison messages go after retries are exhausted
	MaxRetries   int           // retries AFTER the first attempt (so attempts = MaxRetries+1)
	RetryBackoff time.Duration // fixed wait between attempts
	PollInterval time.Duration // wait when a partition has nothing new
	BatchSize    int           // max messages per Fetch (default 100)
}

// Consumer gives AT-LEAST-ONCE processing:
//   - one goroutine per partition; within a partition messages are handled strictly in offset order
//   - start from the group's committed offset
//   - commit a message's offset+1 only AFTER the handler succeeded (or the message went to the DLQ)
//   - handler error → retry (MaxRetries, RetryBackoff); still failing → Produce to DLQTopic
//     (same key, id, value) and move on, so one poison message never blocks its partition forever
//   - ctx cancelled → stop promptly; a message whose processing was interrupted is NOT committed
//     (it will be redelivered to the next consumer)
type Consumer struct {
	// TODO: your fields
}

// NewConsumer creates a consumer. It does not start until Run.
func NewConsumer(b *Broker, opts Options, h Handler) *Consumer {
	// TODO: implement
	return &Consumer{}
}

// Run consumes until ctx is cancelled, then waits for all partition goroutines to exit
// and returns nil. (Return an error only for invalid configuration, e.g. unknown topic.)
func (c *Consumer) Run(ctx context.Context) error {
	// TODO: implement
	return nil
}

// Dedup makes a handler idempotent: Seen(id) atomically checks AND records an id.
// It remembers at most capacity ids (oldest forgotten first) so memory stays bounded.
type Dedup struct {
	// TODO: your fields
}

// NewDedup creates a Dedup remembering up to capacity ids.
func NewDedup(capacity int) *Dedup {
	// TODO: implement
	return &Dedup{}
}

// Seen reports whether id was already recorded; if not, records it.
func (d *Dedup) Seen(id string) bool {
	// TODO: implement
	return false
}
