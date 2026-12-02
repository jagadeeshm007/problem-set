package generic

import "errors"

// ErrInvalidCapacity is returned by NewLRU for capacity < 1.
var ErrInvalidCapacity = errors.New("lru: capacity must be >= 1")

// LRU is a fixed-capacity cache that evicts the least recently used entry.
// Get and Put must be O(1). It is NOT required to be safe for concurrent use.
type LRU[K comparable, V any] struct {
	// TODO: your fields
}

// NewLRU returns an empty cache holding at most capacity entries.
func NewLRU[K comparable, V any](capacity int) (*LRU[K, V], error) {
	// TODO: implement
	return &LRU[K, V]{}, nil
}

// Get returns the value for k and marks it most recently used.
func (c *LRU[K, V]) Get(k K) (V, bool) {
	// TODO: implement
	var zero V
	return zero, false
}

// Put inserts or updates k and marks it most recently used,
// evicting the least recently used entry if the cache is full.
func (c *LRU[K, V]) Put(k K, v V) {
	// TODO: implement
}

// Len returns the number of entries.
func (c *LRU[K, V]) Len() int {
	// TODO: implement
	return 0
}

// Keys returns the keys from most to least recently used.
func (c *LRU[K, V]) Keys() []K {
	// TODO: implement
	return nil
}
