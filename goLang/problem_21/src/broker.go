// Package stream: Kafka consumer semantics without Kafka.
//
// THIS FILE IS PROVIDED: an in-memory, partitioned, append-only log with consumer-group
// offset commits, a tiny stand-in for Kafka. Read it; don't change it. Your code goes in consumer.go.
package stream

import (
	"context"
	"hash/fnv"
	"slices"
	"sync"
)

// Message is one record in a partition.
type Message struct {
	Topic     string
	Partition int
	Offset    int64
	Key       string
	ID        string // unique per logical event (the idempotency key)
	Value     []byte
}

type gtp struct {
	group, topic string
	partition    int
}

// Broker is safe for concurrent use.
type Broker struct {
	mu      sync.Mutex
	topics  map[string][][]Message
	commits map[gtp]int64
}

// NewBroker returns an empty broker.
func NewBroker() *Broker {
	return &Broker{topics: map[string][][]Message{}, commits: map[gtp]int64{}}
}

// CreateTopic creates a topic with n partitions (no-op if it exists).
func (b *Broker) CreateTopic(topic string, partitions int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.topics[topic]; !ok {
		b.topics[topic] = make([][]Message, partitions)
	}
}

// Partitions returns the partition count of topic (0 if missing).
func (b *Broker) Partitions(topic string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.topics[topic])
}

// Produce appends a message to partition hash(key) % partitions, like Kafka's default partitioner,
// so all messages with the same key stay in order in one partition. Creates a 1-partition topic if missing.
func (b *Broker) Produce(topic, key, id string, value []byte) Message {
	b.mu.Lock()
	defer b.mu.Unlock()
	parts, ok := b.topics[topic]
	if !ok {
		parts = make([][]Message, 1)
		b.topics[topic] = parts
	}
	h := fnv.New32a()
	h.Write([]byte(key))
	p := int(h.Sum32() % uint32(len(parts)))
	m := Message{Topic: topic, Partition: p, Offset: int64(len(parts[p])), Key: key, ID: id, Value: slices.Clone(value)}
	parts[p] = append(parts[p], m)
	return m
}

// Fetch returns up to max messages from partition starting at offset. It never blocks:
// an empty result means "nothing new yet".
func (b *Broker) Fetch(ctx context.Context, topic string, partition int, offset int64, max int) ([]Message, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	log := b.topics[topic][partition]
	if offset >= int64(len(log)) {
		return nil, nil
	}
	end := min(int64(len(log)), offset+int64(max))
	return slices.Clone(log[offset:end]), nil
}

// Commit records that group has processed everything BEFORE offset in that partition
// (Kafka semantics: the committed offset is the NEXT offset to read).
func (b *Broker) Commit(group, topic string, partition int, offset int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.commits[gtp{group, topic, partition}] = offset
}

// Committed returns the committed offset (0 if none).
func (b *Broker) Committed(group, topic string, partition int) int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.commits[gtp{group, topic, partition}]
}

// Messages returns a copy of every message in topic (all partitions), for tests and DLQ inspection.
func (b *Broker) Messages(topic string) []Message {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []Message
	for _, p := range b.topics[topic] {
		out = append(out, p...)
	}
	return out
}
