package kvstore

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type apiClient struct {
	t *testing.T
	h http.Handler
}

func (c apiClient) do(method, path, body string) *httptest.ResponseRecorder {
	c.t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var v T
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	return v
}

func newClient(t *testing.T) apiClient { return apiClient{t, NewHandler(NewStore())} }

func TestAPI_PutGet(t *testing.T) {
	c := newClient(t)
	if rec := c.do("PUT", "/kv/greeting", `{"value":"hello"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("PUT status = %d, want 204; body: %s", rec.Code, rec.Body)
	}
	rec := c.do("GET", "/kv/greeting", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200", rec.Code)
	}
	got := decode[map[string]string](t, rec)
	if got["key"] != "greeting" || got["value"] != "hello" {
		t.Errorf("GET body = %v", got)
	}
}

func TestAPI_NotFound(t *testing.T) {
	c := newClient(t)
	for _, method := range []string{"GET", "DELETE"} {
		rec := c.do(method, "/kv/missing", "")
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s missing: status %d, want 404", method, rec.Code)
			continue
		}
		if body := decode[map[string]string](t, rec); body["error"] == "" {
			t.Errorf("%s missing: want JSON {\"error\": \"...\"}, got %v", method, body)
		}
	}
}

func TestAPI_Delete(t *testing.T) {
	c := newClient(t)
	c.do("PUT", "/kv/k", `{"value":"v"}`)
	if rec := c.do("DELETE", "/kv/k", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE status = %d, want 204", rec.Code)
	}
	if rec := c.do("GET", "/kv/k", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET after delete = %d, want 404", rec.Code)
	}
}

func TestAPI_ListKeys(t *testing.T) {
	c := newClient(t)
	rec := c.do("GET", "/kv", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if body := strings.TrimSpace(rec.Body.String()); body != `{"keys":[]}` {
		t.Errorf("empty list body = %s, want {\"keys\":[]} (not null!)", body)
	}

	c.do("PUT", "/kv/b", `{"value":"2"}`)
	c.do("PUT", "/kv/a", `{"value":"1"}`)
	got := decode[map[string][]string](t, c.do("GET", "/kv", ""))
	if fmt.Sprint(got["keys"]) != "[a b]" {
		t.Errorf("keys = %v, want [a b]", got["keys"])
	}
}

func TestAPI_BadRequests(t *testing.T) {
	c := newClient(t)
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"invalid json", "PUT", "/kv/k", `{"value":`, http.StatusBadRequest},
		{"unknown field", "PUT", "/kv/k", `{"value":"v","colour":"red"}`, http.StatusBadRequest},
		{"wrong type", "PUT", "/kv/k", `{"value":42}`, http.StatusBadRequest},
		{"negative ttl", "PUT", "/kv/k", `{"value":"v","ttl_seconds":-1}`, http.StatusBadRequest},
		{"too large", "PUT", "/kv/k", `{"value":"` + strings.Repeat("x", MaxBodyBytes) + `"}`, http.StatusRequestEntityTooLarge},
		{"method not allowed", "POST", "/kv/k", `{"value":"v"}`, http.StatusMethodNotAllowed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if rec := c.do(tc.method, tc.path, tc.body); rec.Code != tc.want {
				t.Errorf("status = %d, want %d; body: %.200s", rec.Code, tc.want, rec.Body)
			}
		})
	}
	if rec := c.do("GET", "/kv/k", ""); rec.Code != http.StatusNotFound {
		t.Error("a rejected PUT must not store anything")
	}
}

func TestAPI_ConcurrentClients(t *testing.T) {
	c := newClient(t)
	var wg sync.WaitGroup
	for g := range 20 {
		wg.Go(func() {
			for i := range 50 {
				key := fmt.Sprintf("/kv/k%d", (g+i)%5)
				c.do("PUT", key, fmt.Sprintf(`{"value":"%d","ttl_seconds":60}`, i))
				c.do("GET", key, "")
				c.do("GET", "/kv", "")
			}
		})
	}
	wg.Wait()
}
