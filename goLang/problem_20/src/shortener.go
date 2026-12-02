// Package shortener is a URL-shortener backed by database/sql (SQLite via the pure-Go
// modernc.org/sqlite driver, so no CGO and no server needed). The same code works on
// Postgres with a different driver and placeholders.
package shortener

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

var (
	ErrNotFound   = errors.New("shortener: not found")
	ErrConflict   = errors.New("shortener: code already taken")
	ErrInvalidURL = errors.New("shortener: invalid url")
	ErrBadCode    = errors.New("shortener: custom code must be 3-32 chars of [A-Za-z0-9_-]")
)

// Link is one short link.
type Link struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	Hits      int64     `json:"hits"`
	CreatedAt time.Time `json:"created_at"`
}

// Store persists links. Safe for concurrent use.
type Store struct {
	db *sql.DB
	// TODO: more fields if you need them (e.g. a code generator you can swap in tests)
}

// Open opens (or creates) the database at path, runs the migration (idempotent: running it
// twice is fine), and configures it for concurrent use. path is a file path, e.g. "/tmp/x.db".
func Open(ctx context.Context, path string) (*Store, error) {
	// TODO: implement
	return &Store{}, nil
}

// Close closes the database.
func (s *Store) Close() error {
	// TODO: implement
	return nil
}

// Base62 encodes n with the alphabet 0-9a-zA-Z (0 → "0").
func Base62(n uint64) string {
	// TODO: implement
	return ""
}

// Create stores url under code. code == "" means generate a random 7-char base62 code
// (retry on collision). URLs must be absolute http/https with a host.
func (s *Store) Create(ctx context.Context, url, code string) (Link, error) {
	// TODO: implement
	return Link{}, nil
}

// Resolve returns the URL for code and increments its hit counter ATOMICALLY
// (100 concurrent resolves must add exactly 100).
func (s *Store) Resolve(ctx context.Context, code string) (string, error) {
	// TODO: implement
	return "", nil
}

// Get returns a link without counting a hit.
func (s *Store) Get(ctx context.Context, code string) (Link, error) {
	// TODO: implement
	return Link{}, nil
}

// Top returns the n most-hit links (ties: code ascending).
func (s *Store) Top(ctx context.Context, n int) ([]Link, error) {
	// TODO: implement
	return nil, nil
}

// Rename changes a link's code in ONE TRANSACTION: it fails with ErrNotFound if old doesn't exist,
// ErrConflict if new is taken, and leaves the database unchanged on any error.
func (s *Store) Rename(ctx context.Context, old, new string) error {
	// TODO: implement
	return nil
}

// NewHandler exposes the store:
//
//	POST /links      {"url":"...","code":"optional"} → 201 Link JSON | 400 invalid | 409 conflict
//	GET  /{code}     → 302 with Location: url | 404
//	GET  /links/top?n=5 → 200 {"links":[...]}   (n defaults to 10, max 100; bad n → 400)
//
// Errors are JSON {"error":"..."}.
func NewHandler(s *Store) http.Handler {
	// TODO: implement
	return http.NotFoundHandler()
}
