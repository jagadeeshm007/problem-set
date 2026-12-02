package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// logSink captures JSON log lines.
type logSink struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *logSink) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *logSink) records(t *testing.T) []map[string]any {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(s.buf.String()), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("log line is not JSON: %q", line)
		}
		out = append(out, m)
	}
	return out
}

func newApp(t *testing.T, ready func() error) (http.Handler, *logSink) {
	sink := &logSink{}
	logger := slog.New(slog.NewJSONHandler(sink, nil))
	if ready == nil {
		ready = func() error { return nil }
	}
	return NewApp(logger, ready), sink
}

func get(h http.Handler, path string, hdr ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestChainOrder(t *testing.T) {
	var order []string
	mw := func(name string) Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name+">")
				next.ServeHTTP(w, r)
				order = append(order, "<"+name)
			})
		}
	}
	h := Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { order = append(order, "h") }), mw("A"), mw("B"))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if got := strings.Join(order, " "); got != "A> B> h <B <A" {
		t.Errorf("order = %q, want \"A> B> h <B <A\"", got)
	}
}

func TestRequestID(t *testing.T) {
	var seen string
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { seen = RequestIDFrom(r.Context()) }))

	rec := get(h, "/")
	if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(seen) || rec.Header().Get("X-Request-ID") != seen {
		t.Errorf("generated id %q (header %q): want 16 hex chars echoed in the header", seen, rec.Header().Get("X-Request-ID"))
	}
	first := seen
	get(h, "/")
	if seen == first {
		t.Error("ids must be unique per request")
	}

	get(h, "/", "X-Request-ID", "abc-123")
	if seen != "abc-123" {
		t.Errorf("incoming id not reused: %q", seen)
	}
	get(h, "/", "X-Request-ID", "<script>alert(1)</script>")
	if strings.Contains(seen, "<") {
		t.Errorf("unsafe incoming id must be replaced, got %q", seen)
	}
	if RequestIDFrom(httptest.NewRequest("GET", "/", nil).Context()) != "" {
		t.Error("RequestIDFrom without middleware should be empty")
	}
}

func TestHealthAndReadiness(t *testing.T) {
	notReady := errors.New("db not connected")
	var mu sync.Mutex
	state := notReady
	app, _ := newApp(t, func() error { mu.Lock(); defer mu.Unlock(); return state })

	if rec := get(app, "/healthz"); rec.Code != 200 || rec.Body.String() != "ok" {
		t.Errorf("/healthz = %d %q", rec.Code, rec.Body)
	}
	rec := get(app, "/readyz")
	if rec.Code != 503 || !strings.Contains(rec.Body.String(), "db not connected") {
		t.Errorf("/readyz not ready = %d %q", rec.Code, rec.Body)
	}
	mu.Lock()
	state = nil
	mu.Unlock()
	if rec := get(app, "/readyz"); rec.Code != 200 || rec.Body.String() != "ready" {
		t.Errorf("/readyz ready = %d %q", rec.Code, rec.Body)
	}
}

func TestHello(t *testing.T) {
	app, _ := newApp(t, nil)
	tests := []struct {
		path       string
		wantStatus int
		wantKey    string
		wantVal    string
	}{
		{"/api/hello", 200, "message", "hello, world"},
		{"/api/hello?name=Gopher", 200, "message", "hello, Gopher"},
		{"/api/hello?name=" + strings.Repeat("x", 51), 400, "error", ""},
	}
	for _, tc := range tests {
		rec := get(app, tc.path)
		var body map[string]string
		json.NewDecoder(rec.Body).Decode(&body)
		if rec.Code != tc.wantStatus || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
			t.Errorf("%s -> %d (%s)", tc.path, rec.Code, rec.Header().Get("Content-Type"))
		}
		if tc.wantVal != "" && body[tc.wantKey] != tc.wantVal {
			t.Errorf("%s -> %v", tc.path, body)
		}
		if tc.wantVal == "" && body[tc.wantKey] == "" {
			t.Errorf("%s -> want an %q field, got %v", tc.path, tc.wantKey, body)
		}
	}
	if rec := httptest.NewRecorder(); true {
		app.ServeHTTP(rec, httptest.NewRequest("POST", "/api/hello", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST /api/hello = %d, want 405", rec.Code)
		}
	}
}

func TestStaticEmbed(t *testing.T) {
	app, _ := newApp(t, nil)
	rec := get(app, "/static/") // the file server serves index.html for a directory
	body, _ := io.ReadAll(rec.Body)
	if rec.Code != 200 || !strings.Contains(string(body), "It works") {
		t.Errorf("/static/ = %d %q", rec.Code, body)
	}
	rec = get(app, "/static/style.css")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "font-family") || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/css") {
		t.Errorf("/static/style.css = %d %q (%s)", rec.Code, rec.Body, rec.Header().Get("Content-Type"))
	}
	if rec := get(app, "/static/missing.css"); rec.Code != 404 {
		t.Errorf("missing static file = %d, want 404", rec.Code)
	}
}

func TestLoggingRecord(t *testing.T) {
	app, sink := newApp(t, nil)
	rec := get(app, "/api/hello?name=log", "X-Request-ID", "req-42")
	recs := sink.records(t)
	if len(recs) != 1 {
		t.Fatalf("want exactly 1 log record per request, got %d: %v", len(recs), recs)
	}
	r := recs[0]
	if r["msg"] != "request" || r["level"] != "INFO" || r["method"] != "GET" || r["path"] != "/api/hello" ||
		r["status"] != float64(200) || r["request_id"] != "req-42" || r["bytes"] != float64(rec.Body.Len()) {
		t.Errorf("log record = %v", r)
	}
	if _, ok := r["duration_ms"].(float64); !ok {
		t.Errorf("duration_ms missing or not a number: %v", r["duration_ms"])
	}
}

func TestRecover(t *testing.T) {
	app, sink := newApp(t, nil)
	rec := get(app, "/api/panic", "X-Request-ID", "boom-1")
	if rec.Code != 500 || strings.TrimSpace(rec.Body.String()) != `{"error":"internal error"}` {
		t.Errorf("panic response = %d %q", rec.Code, rec.Body)
	}
	var panicRec, reqRec map[string]any
	for _, r := range sink.records(t) {
		switch r["msg"] {
		case "panic":
			panicRec = r
		case "request":
			reqRec = r
		}
	}
	if panicRec == nil || panicRec["level"] != "ERROR" || panicRec["request_id"] != "boom-1" || panicRec["panic"] == nil {
		t.Errorf("panic log record = %v", panicRec)
	}
	if reqRec == nil || reqRec["status"] != float64(500) {
		t.Errorf("the request log should still be written with status 500, got %v", reqRec)
	}

	// The server must keep working after a panic.
	if rec := get(app, "/healthz"); rec.Code != 200 {
		t.Errorf("after panic /healthz = %d", rec.Code)
	}
}

func TestRecover_ErrAbortHandlerPropagates(t *testing.T) {
	h := Recover(slog.New(slog.NewTextHandler(io.Discard, nil)))(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	}))
	defer func() {
		if r := recover(); r != http.ErrAbortHandler {
			t.Errorf("recovered %v, want http.ErrAbortHandler to be re-panicked", r)
		}
	}()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	t.Error("Recover swallowed http.ErrAbortHandler")
}
