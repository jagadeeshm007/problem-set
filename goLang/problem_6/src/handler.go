package kvstore

import "net/http"

// MaxBodyBytes is the largest request body accepted (413 above this).
const MaxBodyBytes = 1 << 20 // 1 MiB

// NewHandler exposes s as a JSON REST API. See question.md for the contract.
func NewHandler(s *Store) http.Handler {
	// TODO: implement
	return http.NewServeMux()
}
