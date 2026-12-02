package tests

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	nk "devops/problem_12/src"
)

func TestContainsAndOverlaps(t *testing.T) {
	for _, tc := range []struct {
		cidr, ip string
		want     bool
	}{{"10.0.0.0/16", "10.0.255.1", true}, {"10.0.0.0/16", "10.1.0.1", false}, {"192.168.1.0/24", "192.168.1.255", true}, {"0.0.0.0/0", "8.8.8.8", true}} {
		if got, err := nk.Contains(tc.cidr, tc.ip); err != nil || got != tc.want {
			t.Errorf("Contains(%s,%s) = %v,%v", tc.cidr, tc.ip, got, err)
		}
	}
	if _, err := nk.Contains("10.0.0.0/33", "10.0.0.1"); err == nil {
		t.Error("invalid CIDR must error")
	}
	for _, tc := range []struct {
		a, b string
		want bool
	}{{"10.0.0.0/16", "10.0.128.0/17", true}, {"10.0.0.0/24", "10.0.1.0/24", false}, {"172.16.0.0/12", "172.31.255.0/24", true}, {"10.0.0.0/8", "11.0.0.0/8", false}} {
		if got, err := nk.Overlaps(tc.a, tc.b); err != nil || got != tc.want {
			t.Errorf("Overlaps(%s,%s) = %v,%v", tc.a, tc.b, got, err)
		}
	}
}

func TestSubnet(t *testing.T) {
	for _, tc := range []struct {
		cidr         string
		newbits, num int
		want         string
	}{{"10.0.0.0/16", 8, 2, "10.0.2.0/24"}, {"10.0.0.0/16", 4, 15, "10.0.240.0/20"}, {"10.1.0.0/16", 8, 0, "10.1.0.0/24"}, {"192.168.0.0/24", 2, 3, "192.168.0.192/26"}} {
		if got, err := nk.Subnet(tc.cidr, tc.newbits, tc.num); err != nil || got != tc.want {
			t.Errorf("Subnet(%s,%d,%d) = %q,%v want %q", tc.cidr, tc.newbits, tc.num, got, err, tc.want)
		}
	}
	if _, err := nk.Subnet("10.0.0.0/16", 8, 256); err == nil {
		t.Error("netnum 256 doesn't fit in 8 bits")
	}
	if _, err := nk.Subnet("10.0.0.0/30", 3, 0); err == nil {
		t.Error("/33 is impossible")
	}
}

func TestHostCounts(t *testing.T) {
	for cidr, want := range map[string]uint64{"10.0.0.0/24": 254, "10.0.0.0/16": 65534, "10.0.0.0/31": 2, "10.0.0.5/32": 1, "10.0.0.0/30": 2} {
		if got, err := nk.UsableHosts(cidr); err != nil || got != want {
			t.Errorf("UsableHosts(%s) = %d,%v want %d", cidr, got, err, want)
		}
	}
	if _, err := nk.UsableHosts("2001:db8::/64"); err == nil {
		t.Error("IPv6 should error")
	}
	for cidr, want := range map[string]uint64{"10.0.0.0/24": 251, "10.0.0.0/28": 11, "10.0.0.0/16": 65531} {
		if got, err := nk.AWSUsableHosts(cidr); err != nil || got != want {
			t.Errorf("AWSUsableHosts(%s) = %d,%v want %d", cidr, got, err, want)
		}
	}
	for _, bad := range []string{"10.0.0.0/29", "10.0.0.0/15"} {
		if _, err := nk.AWSUsableHosts(bad); err == nil {
			t.Errorf("AWSUsableHosts(%s) should error (AWS allows /16../28)", bad)
		}
	}
}

func TestSummarize(t *testing.T) {
	tests := []struct{ in, want []string }{
		{[]string{"10.0.0.0/25", "10.0.0.128/25", "10.0.1.0/24"}, []string{"10.0.0.0/23"}},
		{[]string{"10.0.1.0/24", "10.0.0.0/24", "10.0.0.64/26"}, []string{"10.0.0.0/23"}},
		{[]string{"10.0.1.0/24", "10.0.2.0/24"}, []string{"10.0.1.0/24", "10.0.2.0/24"}}, // adjacent but not alignable
		{[]string{"192.168.0.0/24", "10.0.0.0/8", "10.5.0.0/16"}, []string{"10.0.0.0/8", "192.168.0.0/24"}},
	}
	for _, tc := range tests {
		if got, err := nk.Summarize(tc.in); err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("Summarize(%v) = %v,%v want %v", tc.in, got, err, tc.want)
		}
	}
}

func TestFindFreeSubnet(t *testing.T) {
	used := []string{"10.0.0.0/24", "10.0.1.0/25", "10.0.3.0/24"}
	if got, err := nk.FindFreeSubnet("10.0.0.0/16", used, 24); err != nil || got != "10.0.2.0/24" {
		t.Errorf("free /24 = %q,%v want 10.0.2.0/24", got, err)
	}
	if got, err := nk.FindFreeSubnet("10.0.0.0/16", used, 25); err != nil || got != "10.0.1.128/25" {
		t.Errorf("free /25 = %q,%v want 10.0.1.128/25", got, err)
	}
	if _, err := nk.FindFreeSubnet("10.0.0.0/30", []string{"10.0.0.0/30"}, 31); err != nk.ErrNoSpace {
		t.Errorf("full vpc: err = %v, want ErrNoSpace", err)
	}
}

// ---------- load balancer ----------

type backend struct {
	srv     *httptest.Server
	hits    atomic.Int32
	healthy atomic.Bool
	xff     atomic.Value
}

func newBackend(id string) *backend {
	b := &backend{}
	b.healthy.Store(true)
	b.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			if b.healthy.Load() {
				w.WriteHeader(200)
			} else {
				w.WriteHeader(503)
			}
			return
		}
		b.hits.Add(1)
		b.xff.Store(r.Header.Get("X-Forwarded-For"))
		io.WriteString(w, id)
	}))
	return b
}

func lb(t *testing.T, bs ...*backend) *nk.Balancer {
	t.Helper()
	var urls []string
	for _, b := range bs {
		urls = append(urls, b.srv.URL)
		t.Cleanup(b.srv.Close)
	}
	l, err := nk.NewBalancer(urls, nk.Options{HealthPath: "/healthz", HealthInterval: 20 * time.Millisecond, Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func do(h http.Handler, method string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, "/api", strings.NewReader("x"))
	req.RemoteAddr = "203.0.113.9:5555"
	h.ServeHTTP(rec, req)
	return rec
}

func TestBalancer_RoundRobin(t *testing.T) {
	a, b, c := newBackend("a"), newBackend("b"), newBackend("c")
	l := lb(t, a, b, c)
	var seq []string
	for range 6 {
		rec := do(l, "GET")
		seq = append(seq, rec.Body.String())
	}
	if strings.Join(seq, "") != "abcabc" {
		t.Errorf("sequence %v, want a b c a b c", seq)
	}
	if got, _ := a.xff.Load().(string); !strings.Contains(got, "203.0.113.9") {
		t.Errorf("backend X-Forwarded-For = %q", got)
	}
}

func TestBalancer_RetriesIdempotentOnDeadBackend(t *testing.T) {
	a, b, c := newBackend("a"), newBackend("b"), newBackend("c")
	l := lb(t, a, b, c)
	b.srv.Close() // b dies
	for i := range 9 {
		if rec := do(l, "GET"); rec.Code != 200 {
			t.Fatalf("GET %d = %d; a dead backend must be retried transparently", i, rec.Code)
		}
	}
	if h := l.Healthy(); slices.Contains(h, b.srv.URL) || len(h) != 2 {
		t.Errorf("Healthy() = %v; the dead backend must be marked unhealthy", h)
	}
}

func TestBalancer_NoRetryForPOST(t *testing.T) {
	a, b := newBackend("a"), newBackend("b")
	l := lb(t, a, b)
	a.srv.Close()
	rec := do(l, "POST") // round robin starts at a (dead)
	if rec.Code != http.StatusBadGateway || b.hits.Load() != 0 {
		t.Errorf("POST to dead backend = %d (b hits %d); want 502 and NO retry (not idempotent)", rec.Code, b.hits.Load())
	}
}

func TestBalancer_ActiveHealthChecks(t *testing.T) {
	a, b := newBackend("a"), newBackend("b")
	l := lb(t, a, b)
	l.Start(t.Context())

	b.healthy.Store(false)
	waitFor(t, func() bool { return len(l.Healthy()) == 1 })
	for range 4 {
		if rec := do(l, "GET"); rec.Body.String() != "a" {
			t.Fatalf("unhealthy b still received traffic")
		}
	}
	b.healthy.Store(true)
	waitFor(t, func() bool { return len(l.Healthy()) == 2 })

	a.healthy.Store(false)
	b.healthy.Store(false)
	waitFor(t, func() bool { return len(l.Healthy()) == 0 })
	if rec := do(l, "GET"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("no healthy backends = %d, want 503", rec.Code)
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("condition not reached")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestBalancer_Concurrent(t *testing.T) {
	bs := []*backend{newBackend("a"), newBackend("b"), newBackend("c")}
	l := lb(t, bs...)
	var wg sync.WaitGroup
	for range 30 {
		wg.Go(func() {
			for range 10 {
				if rec := do(l, "GET"); rec.Code != 200 {
					t.Errorf("status %d", rec.Code)
				}
			}
		})
	}
	wg.Wait()
	for i, b := range bs {
		if n := b.hits.Load(); n < 90 || n > 110 {
			t.Errorf("backend %d got %d of 300 requests; round robin should be ~even", i, n)
		}
	}
}

func TestNewBalancer_Validation(t *testing.T) {
	for _, in := range [][]string{nil, {"::not a url"}} {
		if _, err := nk.NewBalancer(in, nk.Options{}); err == nil {
			t.Errorf("NewBalancer(%v) should fail", in)
		}
	}
}
