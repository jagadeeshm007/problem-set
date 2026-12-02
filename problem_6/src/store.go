// Package kvstore is an in-memory key-value store with expiry, served over HTTP.
package kvstore

import (
	"context"
	"time"
)

// Store is safe for concurrent use.
type Store struct {
	// TODO: your fields
}

// NewStore returns an empty store.
func NewStore() *Store {
	// TODO: implement
	return &Store{}
}

// Set stores a COPY of value under key. ttl <= 0 means the key never expires.
// Setting an existing key replaces its value and ttl.
func (s *Store) Set(key string, value []byte, ttl time.Duration) {
	// TODO: implement
}

// Get returns a COPY of the value, or false if the key is missing or expired.
func (s *Store) Get(key string) ([]byte, bool) {
	// TODO: implement
	return nil, false
}

// Delete removes key and reports whether a live (non-expired) key was removed.
func (s *Store) Delete(key string) bool {
	// TODO: implement
	return false
}

// Keys returns all live keys, sorted.
func (s *Store) Keys() []string {
	// TODO: implement
	return nil
}

// Len returns the number of stored entries, INCLUDING expired ones not yet purged.
func (s *Store) Len() int {
	// TODO: implement
	return 0
}

// Purge deletes all expired entries and returns how many were removed.
func (s *Store) Purge() int {
	// TODO: implement
	return 0
}

// StartJanitor calls Purge every interval in a background goroutine.
// It returns immediately. The goroutine exits when ctx is cancelled.
func (s *Store) StartJanitor(ctx context.Context, interval time.Duration) {
	// TODO: implement
}
