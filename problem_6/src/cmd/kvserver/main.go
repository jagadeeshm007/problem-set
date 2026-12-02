// Command kvserver runs the kvstore HTTP API.
//
//	make run P=6                     # listens on :8080
//	make run P=6 ARGS="-addr :9090"
//
// Try it:
//
//	curl -X PUT localhost:8080/kv/hello -d '{"value":"world","ttl_seconds":30}'
//	curl localhost:8080/kv/hello
package main

import "log"

func main() {
	// TODO:
	//  1. parse an -addr flag (default ":8080") with the flag package
	//  2. build store + handler, and start the janitor with a context
	//  3. run an http.Server with ReadHeaderTimeout set (why does this matter? look up "Slowloris")
	//  4. on SIGINT/SIGTERM (signal.NotifyContext), call srv.Shutdown with a 5s timeout
	//     so in-flight requests finish, then exit cleanly
	log.Println("kvserver: not implemented yet, see problem_6/question.md")
}
