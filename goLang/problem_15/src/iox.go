// Package iox is a toolbox of small io.Reader / io.Writer adapters: Go's
// "accept interfaces, compose small pieces" philosophy in practice.
package iox

import (
	"errors"
	"io"
	"net/http"
)

// ErrWriteLimit is returned once a LimitWriter's budget is exhausted.
var ErrWriteLimit = errors.New("iox: write limit exceeded")

// CountingWriter forwards writes to W and counts bytes successfully written.
type CountingWriter struct {
	W io.Writer
	N int64
}

func (c *CountingWriter) Write(p []byte) (int, error) {
	// TODO: implement
	return 0, nil
}

// LimitWriter returns a writer that passes through at most n bytes in total.
// A write that would cross the limit writes the bytes that fit, then returns ErrWriteLimit.
func LimitWriter(w io.Writer, n int64) io.Writer {
	// TODO: implement
	return w
}

// UpperReader returns a reader yielding r's bytes with ASCII a–z uppercased.
// It must obey the io.Reader contract (the tests use testing/iotest.TestReader).
func UpperReader(r io.Reader) io.Reader {
	// TODO: implement
	return r
}

// Digest is the result of HashAll.
type Digest struct {
	SHA256 string // lowercase hex
	CRC32  uint32 // IEEE
	Size   int64
}

// HashAll reads r ONCE and computes SHA-256, CRC-32 and the size at the same time
// (hint: io.MultiWriter). Read errors are returned.
func HashAll(r io.Reader) (Digest, error) {
	// TODO: implement
	return Digest{}, nil
}

// Gzip returns a reader of the gzip-compressed bytes of r, compressing in a goroutine
// connected through io.Pipe. No full buffering in memory: works for 10GB inputs.
// An error reading r must surface from the returned reader's Read.
// Closing the returned reader early must stop the goroutine (no leak).
func Gzip(r io.Reader) io.ReadCloser {
	// TODO: implement
	return io.NopCloser(r)
}

// StatusRecorder wraps an http.ResponseWriter (by EMBEDDING it) and records the status code
// and the number of body bytes written. Status defaults to 200 if the handler never calls WriteHeader.
// Unwrap must return the wrapped writer, so http.ResponseController can reach Flush etc.
type StatusRecorder struct {
	http.ResponseWriter
	Status int
	Bytes  int64
}

// TODO: implement WriteHeader, Write and Unwrap on *StatusRecorder.
