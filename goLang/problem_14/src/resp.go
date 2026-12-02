// Package miniredis is a tiny Redis-compatible server speaking RESP2 over TCP.
package miniredis

import (
	"bufio"
	"errors"
)

// ErrProtocol is wrapped by every parse error caused by malformed input.
var ErrProtocol = errors.New("resp: protocol error")

// MaxBulkLen is the largest bulk string accepted (Redis uses 512MB; we use 1MiB).
const MaxBulkLen = 1 << 20

// Kind is the RESP2 type, identified by its first byte on the wire.
type Kind byte

const (
	SimpleString Kind = '+' // +OK\r\n
	Error        Kind = '-' // -ERR message\r\n
	Integer      Kind = ':' // :42\r\n
	BulkString   Kind = '$' // $5\r\nhello\r\n      null: $-1\r\n
	Array        Kind = '*' // *2\r\n<elem><elem>   null: *-1\r\n
)

// Value is any RESP2 value. Str holds simple/error/bulk text, Int holds integers,
// Elems holds array elements. Null marks a null bulk string or null array.
type Value struct {
	Kind  Kind
	Str   string
	Int   int64
	Elems []Value
	Null  bool
}

// ReadValue parses exactly one value from r.
//   - clean EOF before any byte → io.EOF
//   - EOF in the middle of a value → io.ErrUnexpectedEOF
//   - malformed input (bad type byte, bad length, missing \r\n, bulk > MaxBulkLen,
//     negative lengths other than -1) → an error wrapping ErrProtocol
//
// It must never panic and never allocate based on an attacker's length before validating it.
func ReadValue(r *bufio.Reader) (Value, error) {
	// TODO: implement
	return Value{}, ErrProtocol
}

// WriteValue serializes v to w (the caller flushes).
func WriteValue(w *bufio.Writer, v Value) error {
	// TODO: implement
	return nil
}
