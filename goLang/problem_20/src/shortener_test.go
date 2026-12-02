package shortener

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

func openStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.Context(), filepath.Join(t.TempDir(), "links.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestBase62(t *testing.T) {
	tests := map[uint64]string{0: "0", 9: "9", 10: "a", 61: "Z", 62: "10", 3843: "ZZ", 1<<64 - 1: "lYGhA16ahyf"}
	for in, want := range tests {
		if got := Base62(in); got != want {
			t.Errorf("Base62(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestOpen_MigrationIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.db")
	for range 2 {
		s, err := Open(t.Context(), path)
		if err != nil {
			t.Fatalf("Open: %v", err)
		}
		if _, err := s.Create(t.Context(), "https://go.dev", ""); err != nil {
			t.Fatalf("Create after Open: %v", err)
		}
		s.Close()
	}
}

func TestCreateAndGet(t *testing.T) {
	s := openStore(t)
	ctx := t.Context()
	l, err := s.Create(ctx, "https://example.com/a?b=c", "")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9a-zA-Z]{7}$`).MatchString(l.Code) {
		t.Errorf("generated code %q, want 7 base62 chars", l.Code)
	}
	if l.URL != "https://example.com/a?b=c" || l.Hits != 0 || time.Since(l.CreatedAt) > time.Minute {
		t.Errorf("Create returned %+v", l)
	}
	got, err := s.Get(ctx, l.Code)
	if err != nil || got.URL != l.URL || got.Code != l.Code {
		t.Errorf("Get = %+v, %v", got, err)
	}

	if _, err := s.Create(ctx, "https://go.dev", "go-docs"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, "https://other.dev", "go-docs"); !errors.Is(err, ErrConflict) {
		t.Errorf("duplicate code err = %v, want ErrConflict", err)
	}
	if _, err := s.Get(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get missing err = %v, want ErrNotFound (map sql.ErrNoRows!)", err)
	}
}

func TestValidation(t *testing.T) {
	s := openStore(t)
	for _, u := range []string{"", "not a url", "ftp://x.com/file", "/relative", "https://", "javascript:alert(1)"} {
		if _, err := s.Create(t.Context(), u, ""); !errors.Is(err, ErrInvalidURL) {
			t.Errorf("Create(%q) err = %v, want ErrInvalidURL", u, err)
		}
	}
	for _, c := range []string{"ab", strings.Repeat("x", 33), "has space", "semi;colon", "drop'table"} {
		if _, err := s.Create(t.Context(), "https://ok.dev", c); !errors.Is(err, ErrBadCode) {
			t.Errorf("Create(code=%q) err = %v, want ErrBadCode", c, err)
		}
	}
}

func TestResolveCountsHitsAtomically(t *testing.T) {
	s := openStore(t)
	ctx := t.Context()
	s.Create(ctx, "https://hot.example", "hot")
	var wg sync.WaitGroup
	errs := make(chan error, 100)
	for range 100 {
		wg.Go(func() {
			u, err := s.Resolve(ctx, "hot")
			if err != nil {
				errs <- err
			} else if u != "https://hot.example" {
				errs <- fmt.Errorf("Resolve = %q", u)
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent Resolve: %v (hint: SQLITE_BUSY? configure busy_timeout / connection limits)", err)
	}
	l, _ := s.Get(ctx, "hot")
	if l.Hits != 100 {
		t.Errorf("hits = %d, want 100 (lost updates: read-modify-write race?)", l.Hits)
	}
	if _, err := s.Resolve(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Resolve missing err = %v", err)
	}
}

func TestTop(t *testing.T) {
	s := openStore(t)
	ctx := t.Context()
	for code, hits := range map[string]int{"aaa": 3, "bbb": 5, "ccc": 3, "ddd": 0} {
		s.Create(ctx, "https://"+code+".dev", code)
		for range hits {
			s.Resolve(ctx, code)
		}
	}
	top, err := s.Top(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, l := range top {
		got = append(got, fmt.Sprintf("%s:%d", l.Code, l.Hits))
	}
	if strings.Join(got, " ") != "bbb:5 aaa:3 ccc:3" {
		t.Errorf("Top = %v", got)
	}
}

func TestRenameIsTransactional(t *testing.T) {
	s := openStore(t)
	ctx := t.Context()
	s.Create(ctx, "https://one.dev", "one")
	s.Create(ctx, "https://two.dev", "two")

	if err := s.Rename(ctx, "one", "two"); !errors.Is(err, ErrConflict) {
		t.Errorf("rename onto existing = %v, want ErrConflict", err)
	}
	if l, err := s.Get(ctx, "one"); err != nil || l.URL != "https://one.dev" {
		t.Errorf("failed rename must leave 'one' intact: %+v %v", l, err)
	}
	if err := s.Rename(ctx, "ghost", "x-new"); !errors.Is(err, ErrNotFound) {
		t.Errorf("rename missing = %v, want ErrNotFound", err)
	}
	if err := s.Rename(ctx, "one", "uno"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(ctx, "one"); !errors.Is(err, ErrNotFound) {
		t.Error("old code should be gone")
	}
	if l, _ := s.Get(ctx, "uno"); l.URL != "https://one.dev" {
		t.Errorf("new code = %+v", l)
	}
}

func TestContextCancellation(t *testing.T) {
	s := openStore(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.Create(ctx, "https://x.dev", ""); !errors.Is(err, context.Canceled) {
		t.Errorf("Create with cancelled ctx = %v, want context.Canceled (use the *Context methods)", err)
	}
}

func TestHTTP(t *testing.T) {
	s := openStore(t)
	h := NewHandler(s)
	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	rec := do("POST", "/links", `{"url":"https://go.dev/doc","code":"godoc"}`)
	if rec.Code != 201 {
		t.Fatalf("POST = %d %s", rec.Code, rec.Body)
	}
	var l Link
	json.NewDecoder(rec.Body).Decode(&l)
	if l.Code != "godoc" || l.URL != "https://go.dev/doc" {
		t.Errorf("created %+v", l)
	}
	if rec := do("POST", "/links", `{"url":"https://x.dev","code":"godoc"}`); rec.Code != 409 {
		t.Errorf("conflict = %d", rec.Code)
	}
	for _, body := range []string{`{"url":"nope"}`, `not json`, `{"url":"https://x.dev","code":"a"}`} {
		if rec := do("POST", "/links", body); rec.Code != 400 {
			t.Errorf("POST %s = %d, want 400", body, rec.Code)
		}
	}

	rec = do("GET", "/godoc", "")
	if rec.Code != 302 || rec.Header().Get("Location") != "https://go.dev/doc" {
		t.Errorf("redirect = %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := do("GET", "/missing", ""); rec.Code != 404 {
		t.Errorf("missing = %d", rec.Code)
	}

	rec = do("GET", "/links/top?n=1", "")
	var top struct{ Links []Link }
	json.NewDecoder(rec.Body).Decode(&top)
	if rec.Code != 200 || len(top.Links) != 1 || top.Links[0].Hits != 1 {
		t.Errorf("top = %d %+v", rec.Code, top)
	}
	for _, q := range []string{"n=abc", "n=0", "n=101"} {
		if rec := do("GET", "/links/top?"+q, ""); rec.Code != 400 {
			t.Errorf("top?%s = %d, want 400", q, rec.Code)
		}
	}
}
