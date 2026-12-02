# Problem 8 — Log Analyzer CLI

**Day 4 · Medium-Hard · ~1h30m**

## Story
On-call engineers keep grepping gigabytes of access logs to answer "which endpoint is slow?".
Build `logstat`: a fast, well-behaved Unix CLI that parses the logs and prints per-path latency
percentiles, as text for humans or JSON for scripts.

## Input
```
2026-03-01T10:00:00Z level=INFO method=GET path=/api/users status=200 latency=120ms
```
RFC 3339 timestamp, then `key=value` pairs in **any order**. Required: `level path status latency`.
`method` is optional, unknown keys are ignored, and `latency` is a Go duration (`120ms`, `1.5s`).
Blank lines are skipped. Other unparseable lines count as **malformed** (they are not fatal).

## What you implement
**`src/logstat.go`**: `ParseLine`, `Percentile` (nearest-rank), `Analyze` (see the doc comments).

**`src/cli.go`**: `Run(args, stdin, stdout, stderr) int`

```
logstat [-json] [-top N] [-since RFC3339] [file ...]
```
- No files (or `-`) → read stdin. Several files → treated as one concatenated log.
- `-top N` → only the first N paths (0 = all).
- `-since` → ignore entries before this time.
- Exit codes: **0** ok · **2** usage error (unknown flag, `-top` < 0, bad `-since`) · **1** runtime error (file can't be opened).
- On error, print a message to **stderr** and nothing to stdout.

Text output (`Duration.String()` formats the durations):
```
total=6 errors=1 malformed=1
/api/users count=3 errors=0 p50=120ms p95=300ms max=300ms
/api/orders count=2 errors=1 p50=250ms p95=1.5s max=1.5s
```
JSON output (`-json`), durations in whole milliseconds:
```json
{"total":6,"errors":1,"malformed":1,"paths":[{"path":"/api/users","count":3,"errors":0,"p50_ms":120,"p95_ms":300,"max_ms":300}]}
```

Try it: `make run P=8 ARGS="problem_8/testdata/sample.log"`

## Go concepts you'll use
`strings.Fields` / `strings.Cut` · `strconv.Atoi` · `time.Parse(time.RFC3339, …)` · `time.ParseDuration` ·
`bufio.Scanner` · `io.MultiReader` · `os.Open` + `defer Close` · **`flag.NewFlagSet` with `ContinueOnError`** ·
`encoding/json` struct tags · `fmt.Fprintf` to an `io.Writer` · testable `main` (the `Run` pattern) ·
`t.TempDir` · `math.Ceil`

<details><summary>Hint 1 — parsing</summary>

```go
fields := strings.Fields(line)
ts, err := time.Parse(time.RFC3339, fields[0])
for _, f := range fields[1:] {
    k, v, ok := strings.Cut(f, "=")
    ...
}
```
Track which required keys you saw, e.g. with a `seen` bitmask or a small map.
</details>

<details><summary>Hint 2 — testable flags</summary>

```go
fs := flag.NewFlagSet("logstat", flag.ContinueOnError)
fs.SetOutput(stderr)
jsonOut := fs.Bool("json", false, "output JSON")
if err := fs.Parse(args); err != nil { return 2 }
files := fs.Args()
```
Never call `os.Exit` or use the global `flag` package inside `Run`. That would make it untestable.
</details>

<details><summary>Hint 3 — JSON shape</summary>

Make a separate output struct with `json:"p50_ms"` tags, and convert with `d.Milliseconds()`.
Keep the domain types (`Report`) free of serialization concerns.
</details>

## Stretch goals
- `make bench P=8`: how many allocations does `ParseLine` make? Can you reach ≤ 2?
- Process a 1 GB file. Storing every latency for percentiles is O(n) memory. Research t-digest / HDR histograms.
- Read multiple files concurrently while keeping the output deterministic.
