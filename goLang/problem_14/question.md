# Problem 14 — Mini Redis: RESP Protocol + TCP Server

**Day 7 · Hard · ~2h**

## Why this one is for you
You run a 21-node Redis fleet at millions of commands per second. Interviewers will ask "what happens on the
wire?", "why is Redis single-threaded and still fast?", and "what's pipelining?". After you've built a server that
speaks the real protocol, you can answer from experience.

## Part A — `src/resp.go`: the RESP2 codec
`ReadValue` / `WriteValue` for all 5 types, including nulls and nested arrays. Rules:
- Every line ends with `\r\n` (a bare `\n` is a protocol error).
- Bulk strings are **binary safe**: read exactly N bytes (`io.ReadFull`) and don't split on `\r\n`.
- **Validate lengths before allocating.** `$99999999999` must be rejected, not `make([]byte, 99999999999)`.
  That's a real class of DoS bug. `make fuzz P=14` will probe your parser.
- Clean EOF → `io.EOF`. EOF in the middle of a value → `io.ErrUnexpectedEOF`. Garbage → wraps `ErrProtocol`.

## Part B — `src/server.go`: the server
PING, ECHO, SET [EX], GET, DEL, EXISTS, INCR, with exact Redis error strings (see the doc comment).
One goroutine per connection, a `bufio.Reader`/`Writer` per connection, and **flush only when there's no
more buffered input** (`r.Buffered() == 0`), which makes pipelining fast. `Close` must disconnect clients and
leave zero goroutines behind.

Try it with the real client if you have one: `redis-cli -p <port> SET a 1`.

## Go concepts you'll use
`net.Listen`/`Accept` · per-connection goroutines · `bufio` · `io.ReadFull` · `strconv` ·
tracking live `net.Conn`s in a map for shutdown · `sync.WaitGroup` · `sync.RWMutex` vs `Mutex` · fuzzing ·
lazy expiry with an injected clock

<details><summary>Hint 1 — reading a line</summary>

`line, err := r.ReadString('\n')`, then check `strings.HasSuffix(line, "\r\n")`. Map `io.EOF` to
`io.ErrUnexpectedEOF` when you've already read the type byte.
</details>

<details><summary>Hint 2 — the Accept loop and Close</summary>

`Close`: set `closed=true`, `l.Close()`, close every tracked conn, `wg.Wait()`. In Serve, when `Accept` fails:
`if s.isClosed() { return ErrServerClosed }`.
</details>

<details><summary>Hint 3 — command dispatch</summary>

A `map[string]func(args []string) Value` keyed by lowercased name, plus an arity table → clean and extensible.
</details>

## Stretch goals
- Active expiry like Redis: sample 20 keys with a TTL every 100ms and delete the expired ones.
- `MULTI`/`EXEC` transactions, or `INCRBY`, `EXPIRE`, `TTL`.
- Shard the keyspace into 16 maps with separate locks and benchmark with 50 clients. When does it win?
- Read about Redis 6+ I/O threads. Why did Redis still keep command execution single-threaded?
