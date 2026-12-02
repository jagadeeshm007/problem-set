package crawler

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var errNotFound = errors.New("404 not found")

// fakeWeb is an in-memory web. It counts fetches and tracks concurrency.
type fakeWeb struct {
	pages  map[string][]string
	delays map[string]time.Duration
	block  bool // if true, every fetch except the first waits for ctx cancellation

	mu       sync.Mutex
	fetched  map[string]int
	inFlight int
	maxSeen  int
	calls    atomic.Int32
}

func (w *fakeWeb) Fetch(ctx context.Context, url string) ([]string, error) {
	w.mu.Lock()
	if w.fetched == nil {
		w.fetched = map[string]int{}
	}
	w.fetched[url]++
	w.inFlight++
	w.maxSeen = max(w.maxSeen, w.inFlight)
	w.mu.Unlock()
	defer func() { w.mu.Lock(); w.inFlight--; w.mu.Unlock() }()

	if w.block && w.calls.Add(1) > 1 {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if d := w.delays[url]; d > 0 {
		select {
		case <-time.After(d):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	links, ok := w.pages[url]
	if !ok {
		return nil, errNotFound
	}
	return links, nil
}

func u(path string) string { return "https://site.test/" + path }

func newGraph() *fakeWeb {
	return &fakeWeb{pages: map[string][]string{
		u("a"): {u("b"), u("c")},
		u("b"): {u("d"), u("a")},
		u("c"): {u("d"), u("e")},
		u("d"): {u("f")},
		// e is missing -> errNotFound
		u("f"): {u("g")},
		u("g"): {},
	}}
}

type urlDepth struct {
	URL   string
	Depth int
	Err   bool
}

func summarize(rs []Result) []urlDepth {
	out := make([]urlDepth, len(rs))
	for i, r := range rs {
		out[i] = urlDepth{r.URL, r.Depth, r.Err != nil}
	}
	return out
}

func TestCrawl_DepthLimitAndOrder(t *testing.T) {
	web := newGraph()
	got, err := Crawl(t.Context(), u("a"), web, Options{MaxDepth: 2, Concurrency: 4})
	if err != nil {
		t.Fatal(err)
	}
	want := []urlDepth{
		{u("a"), 0, false}, {u("b"), 1, false}, {u("c"), 1, false},
		{u("d"), 2, false}, {u("e"), 2, true},
	}
	if !slices.Equal(summarize(got), want) {
		t.Errorf("got  %v\nwant %v", summarize(got), want)
	}
	for url, n := range web.fetched {
		if n != 1 {
			t.Errorf("%s fetched %d times, want 1", url, n)
		}
	}
	if web.fetched[u("f")] != 0 {
		t.Error("f is at depth 3 and must not be fetched")
	}
}

func TestCrawl_DepthZero(t *testing.T) {
	got, err := Crawl(t.Context(), u("a"), newGraph(), Options{MaxDepth: 0, Concurrency: 1})
	if err != nil {
		t.Fatal(err)
	}
	if want := []urlDepth{{u("a"), 0, false}}; !slices.Equal(summarize(got), want) {
		t.Errorf("got %v, want %v", summarize(got), want)
	}
}

func TestCrawl_FullGraph(t *testing.T) {
	got, err := Crawl(t.Context(), u("a"), newGraph(), Options{MaxDepth: 10, Concurrency: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 7 {
		t.Errorf("got %d results, want 7 (a..g): %v", len(got), summarize(got))
	}
}

// x3 is reachable at depth 2 (a->b->x3) and depth 3 (a->x1->x2->x3).
// b is slow, so a naive concurrent DFS reaches x3 via the long path first.
func TestCrawl_ShortestDepthWins(t *testing.T) {
	web := &fakeWeb{
		pages: map[string][]string{
			u("a"):  {u("b"), u("x1")},
			u("b"):  {u("x3")},
			u("x1"): {u("x2")},
			u("x2"): {u("x3")},
			u("x3"): {},
		},
		delays: map[string]time.Duration{u("b"): 100 * time.Millisecond},
	}
	got, err := Crawl(t.Context(), u("a"), web, Options{MaxDepth: 2, Concurrency: 8})
	if err != nil {
		t.Fatal(err)
	}
	want := []urlDepth{
		{u("a"), 0, false}, {u("b"), 1, false}, {u("x1"), 1, false},
		{u("x2"), 2, false}, {u("x3"), 2, false},
	}
	if !slices.Equal(summarize(got), want) {
		t.Errorf("got  %v\nwant %v", summarize(got), want)
	}
}

func TestCrawl_SameHost(t *testing.T) {
	web := &fakeWeb{pages: map[string][]string{
		u("a"):                 {u("b"), "https://other.test/x"},
		u("b"):                 {},
		"https://other.test/x": {},
	}}
	got, _ := Crawl(t.Context(), u("a"), web, Options{MaxDepth: 3, Concurrency: 2, SameHost: true})
	if len(got) != 2 {
		t.Errorf("SameHost: got %v, want only a and b", summarize(got))
	}
	got, _ = Crawl(t.Context(), u("a"), web, Options{MaxDepth: 3, Concurrency: 2, SameHost: false})
	if len(got) != 3 {
		t.Errorf("SameHost=false: got %v, want 3 results", summarize(got))
	}
}

func TestCrawl_ConcurrencyLimit(t *testing.T) {
	web := &fakeWeb{pages: map[string][]string{}, delays: map[string]time.Duration{}}
	var children []string
	for i := range 30 {
		c := u(fmt.Sprint("child", i))
		children = append(children, c)
		web.pages[c] = nil
		web.delays[c] = 20 * time.Millisecond
	}
	web.pages[u("root")] = children

	start := time.Now()
	got, err := Crawl(t.Context(), u("root"), web, Options{MaxDepth: 1, Concurrency: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 31 {
		t.Fatalf("got %d results, want 31", len(got))
	}
	if web.maxSeen > 5 {
		t.Errorf("max concurrent fetches = %d, want <= 5", web.maxSeen)
	}
	if web.maxSeen < 2 {
		t.Errorf("max concurrent fetches = %d: fetches are not running in parallel", web.maxSeen)
	}
	if d := time.Since(start); d > 400*time.Millisecond {
		t.Errorf("took %v; 30 x 20ms at concurrency 5 should be ~120ms", d)
	}
}

func TestCrawl_Cancel(t *testing.T) {
	web := newGraph()
	web.block = true
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := Crawl(ctx, u("a"), web, Options{MaxDepth: 5, Concurrency: 2})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("Crawl took %v to notice cancellation", d)
	}
}

func TestCrawl_InvalidOptions(t *testing.T) {
	for _, o := range []Options{{MaxDepth: -1, Concurrency: 1}, {MaxDepth: 1, Concurrency: 0}} {
		if _, err := Crawl(t.Context(), u("a"), newGraph(), o); !errors.Is(err, ErrInvalidOptions) {
			t.Errorf("Crawl(%+v) err = %v, want ErrInvalidOptions", o, err)
		}
	}
}
