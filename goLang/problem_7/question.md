# Problem 7 — Concurrent Web Crawler

**Day 4 · Hard · ~2h**

## Story
The SEO team wants a tool that crawls a site up to N links deep, reports broken pages,
and never hits the site with more than C requests at once. It must work against the real
web *and* be unit-testable without a network.

## Part A — `src/crawler.go`: `Crawl`
```go
func Crawl(ctx context.Context, start string, f Fetcher, opts Options) ([]Result, error)
```
1. **Breadth-first.** `Result.Depth` must be the **shortest** distance from start. The tests make
   one branch slow on purpose, so a "just spawn a goroutine per link" crawler reports the wrong depth.
2. Each URL is fetched **at most once**, even when many pages link to it at the same moment.
3. At most `Concurrency` simultaneous `Fetch` calls, and they must actually run in parallel.
4. Fetch errors are recorded in the `Result` and don't stop the crawl.
5. `SameHost` compares `url.Parse(link).Host` with the start URL's host.
6. Cancellation returns promptly with `ctx.Err()`.
7. Results sorted by URL.

## Part B — `src/fetcher.go`: `HTTPFetcher`
- GET the page with `http.NewRequestWithContext`. Non-2xx → error mentioning the status.
- Read at most `MaxPageBytes` (`io.LimitReader`), and always close the body.
- Extract `href` from `<a>` tags (case-insensitive, `"` or `'` quotes). A `regexp` is fine for this exercise.
- Resolve relative links against the page URL (`base.ResolveReference`), drop `#fragment`,
  keep only http/https, dedupe in first-seen order.

## Go concepts you'll use
Interfaces as seams for testing (`Fetcher`) · BFS by levels · `sync.Mutex`-protected visited set ·
semaphore pattern (`make(chan struct{}, n)`) · `context` · `net/http` client · `net/url` ·
`regexp` · `io.LimitReader` · `defer resp.Body.Close()` · `httptest.NewServer` · `sort`/`slices`

<details><summary>Hint 1 — level-synchronous BFS</summary>

```
frontier := []string{start}; visited := {start}
for depth := 0; depth <= MaxDepth && len(frontier) > 0; depth++ {
    fetch every URL in frontier concurrently (bounded), collect their links
    next := links not yet visited (mark them visited now)
    frontier = next
}
```
Every URL at depth d is discovered before any URL at depth d+1 is fetched, so the depth is shortest by construction.
</details>

<details><summary>Hint 2 — bounding concurrency</summary>

`sem := make(chan struct{}, opts.Concurrency)`. Before a fetch, `sem <- struct{}{}`; after it, `<-sem`.
Or use problem 4's `Process`!
</details>

<details><summary>Hint 3 — regexp</summary>

`(?i)<a\s[^>]*?href\s*=\s*["']([^"']+)["']`. Remember that `regexp.MustCompile` belongs at package level, not inside Fetch.
</details>

## Stretch goals
- Level-synchronous BFS waits for the slowest page in each level. Design a version that keeps all
  C workers busy but still reports the shortest depth. (Hint: a depth can be *lowered* later.)
- Respect `robots.txt`, or add a per-host politeness delay (reuse problem 5's limiter).
- Replace the regexp with `golang.org/x/net/html` tokenization. Why is a regexp fragile for HTML?
- Add `cmd/crawl/main.go` with flags so you can crawl a real site.
