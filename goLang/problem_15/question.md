# Problem 15 — io Composition & Embedding

**Day 8 · Medium · ~1h15m**

## Story
Your streaming pipeline writes client events as Parquet to GCS and S3. Under the hood that's
**readers and writers wrapped in readers and writers**: count bytes for billing, cap upload size,
hash while uploading (checksum validation), and compress on the fly without loading 10GB into RAM.
Middleware that logs the status code needs to *wrap* `http.ResponseWriter`. Go's tiny `io` interfaces
make all of this composable, if you know the contracts.

## What you implement — `src/iox.go`
`CountingWriter`, `LimitWriter`, `UpperReader`, `HashAll`, `Gzip` (io.Pipe + goroutine), `StatusRecorder` (embedding).

## The contracts the tests enforce
- **io.Reader**: may return `n > 0` *and* an error. Callers must process the n bytes first. `iotest.TestReader` checks your reader thoroughly.
- **io.Writer**: must return a non-nil error if `n < len(p)`.
- **Embedding**: `StatusRecorder` gets `Header()` for free from the embedded writer, but you must override
  `WriteHeader` and `Write`. Add `Unwrap()` so `http.ResponseController` can find `Flush`/`Hijack` (Go 1.20+).
- **io.Pipe**: the writer goroutine blocks until someone reads. If the reader closes early, the writer
  gets an error, so check it and exit. Use `CloseWithError` to pass errors downstream.

## Go concepts you'll use
`io.Reader`/`io.Writer` contracts · `io.MultiWriter` · `io.Pipe` · `compress/gzip` · `crypto/sha256` ·
`hash/crc32` · `testing/iotest` · struct **embedding** & method overriding · `http.ResponseController`

<details><summary>Hint 1 — UpperReader</summary>

Call the inner `Read(p)`, then uppercase `p[:n]` in place, then return `n, err` unchanged.
</details>

<details><summary>Hint 2 — Gzip</summary>

```go
pr, pw := io.Pipe()
go func() {
    zw := gzip.NewWriter(pw)
    _, err := io.Copy(zw, r)
    if err == nil { err = zw.Close() }
    pw.CloseWithError(err) // nil -> io.EOF for the reader
}()
return pr
```
</details>

## Stretch goals
- Why does embedding `http.ResponseWriter` *hide* optional interfaces like `http.Flusher` from type assertions?
  How did the Go team solve it (`Unwrap` + `ResponseController`)?
- Write `RateLimitedReader(r, bytesPerSec)` using problem 5's token bucket.
- Benchmark `HashAll` with a 1GB file. Is it CPU-bound or IO-bound? Profile it with `make profile P=15`.
