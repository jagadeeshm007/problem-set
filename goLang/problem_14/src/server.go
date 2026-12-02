package miniredis

import (
	"errors"
	"net"
	"time"
)

// ErrServerClosed is returned by Serve after Close.
var ErrServerClosed = errors.New("miniredis: server closed")

// Server stores string keys in memory and answers RESP2 commands sent as arrays of bulk strings.
//
// Commands (case-insensitive names):
//
//	PING [msg]            → +PONG, or msg as a bulk string
//	ECHO msg              → bulk msg
//	SET key value [EX s]  → +OK            (EX: expire after s seconds; s must be a positive integer)
//	GET key               → bulk value, or null bulk if missing/expired
//	DEL key [key ...]     → :number of keys removed
//	EXISTS key [key ...]  → :number of keys that exist
//	INCR key              → :new value     (missing = 0; non-integer → -ERR value is not an integer or out of range)
//
// Errors are RESP errors and the connection stays open:
//
//	-ERR unknown command 'foo'
//	-ERR wrong number of arguments for 'get' command      (command name lowercased)
//	-ERR syntax error                                      (bad SET options)
//
// A protocol error (garbage on the wire) gets "-ERR Protocol error" and the connection is closed.
// Clients may pipeline: send many commands at once; replies come back in order.
type Server struct {
	// Now is the clock used for expiry. NewServer sets it to time.Now; tests replace it.
	Now func() time.Time

	// TODO: your fields
}

// NewServer returns a server with an empty keyspace.
func NewServer() *Server {
	// TODO: implement
	return &Server{Now: time.Now}
}

// Serve accepts connections on l until Close is called, then returns ErrServerClosed.
func (s *Server) Serve(l net.Listener) error {
	// TODO: implement
	return ErrServerClosed
}

// Close stops the listener, closes every client connection, and waits for all
// connection goroutines to exit.
func (s *Server) Close() error {
	// TODO: implement
	return nil
}
