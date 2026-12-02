# Problem 1 — Text Statistics Engine

**Day 1 · Medium · ~1h15m**

## Story
You're building the analytics backend for a writing app. Given any stream of text
(a file, an HTTP body, stdin), report lines, words, characters and the most frequent words.
The stream can be huge, so you must not read it all into one string.

## What you implement — `src/textstats.go`

```go
func Tokenize(s string) []string
func Analyze(r io.Reader, topN int) (Stats, error)
```

### Rules
1. **Word** = a maximal run of runes where `unicode.IsLetter(r) || unicode.IsDigit(r)`.
   Everything else separates words. Words are lowercased.
   `"go1.25 rocks"` → `["go1" "25" "rocks"]`, `"don't"` → `["don" "t"]`.
2. **Lines**: `"a\nb"` and `"a\nb\n"` are both 2 lines. `""` is 0 lines. `\r\n` counts as one line ending.
3. **Chars** counts **runes** (`"héllo"` is 5, not 6), without the line endings.
4. **Top**: the `topN` most frequent words, ordered by count (highest first), then alphabetically.
   `topN == 0` → empty `Top`. `topN < 0` → return `ErrInvalidTopN`.
5. Must handle a single line longer than 64KB. Hint: what is `bufio.Scanner`'s default limit?
6. If the reader fails, return the error **wrapped** so that `errors.Is(err, original)` works.

## Go concepts you'll use
`io.Reader` · `bufio.Scanner` / `bufio.Reader` · `strings` · `unicode` · `unicode/utf8` · maps ·
slices · `slices.SortFunc` + `cmp.Compare` · `fmt.Errorf("%w")` · `errors.Is`

## Testing concepts shown in the test file
Table-driven tests with `t.Run` · `testing/iotest` (fake failing readers) · **fuzzing** (`FuzzTokenize`) ·
**benchmarks** (`b.Loop`) · **Example tests** (examples that are compiled and run as tests)

<details><summary>Hint 1 (open only if stuck)</summary>

`strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })`
does almost all of Tokenize.
</details>

<details><summary>Hint 2</summary>

`scanner.Buffer(make([]byte, 0, 64*1024), maxSize)` raises the line limit. Alternatively,
`bufio.Reader.ReadString('\n')` has no limit. Which one is safer against a 10GB single line?
</details>

<details><summary>Hint 3</summary>

Sort with a two-key comparator:
`slices.SortFunc(xs, func(a, b WordCount) int { return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Word, b.Word)) })`
</details>

## Stretch goals (to discuss in review)
- Does `Tokenize` allocate a new string per word? Measure with `make bench P=1`, then try to reduce allocations.
- For top-N with millions of unique words, sorting everything is O(n log n). Use `container/heap` for O(n log k).
- Run `make fuzz P=1` for 30s. Did it find anything?
