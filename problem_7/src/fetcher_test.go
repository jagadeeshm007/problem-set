package crawler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func newSite(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><body>
			<a href="/about">About</a>
			<A HREF='docs/intro#install'>Docs</A>
			<a class="x" href="https://example.com/ext">External</a>
			<a href="mailto:hi@example.com">Mail</a>
			<a href="javascript:void(0)">JS</a>
			<a href="/about#team">About again</a>
			<p>no link here</p>
		</body></html>`)
	})
	mux.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<a href="/">home</a><a href="/docs/intro">docs</a>`)
	})
	mux.HandleFunc("/docs/intro", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<a href="../about">up</a><a href="/missing">broken</a>`)
	})
	srv := httptest.NewServer(mux) // unknown paths -> 404
	t.Cleanup(srv.Close)
	return srv
}

func TestHTTPFetcher_ExtractsAndResolvesLinks(t *testing.T) {
	srv := newSite(t)
	f := &HTTPFetcher{Client: srv.Client()}
	got, err := f.Fetch(t.Context(), srv.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{srv.URL + "/about", srv.URL + "/docs/intro", "https://example.com/ext"}
	if !slices.Equal(got, want) {
		t.Errorf("links =\n %q\nwant\n %q", got, want)
	}
}

func TestHTTPFetcher_RelativeParent(t *testing.T) {
	srv := newSite(t)
	got, err := (&HTTPFetcher{}).Fetch(t.Context(), srv.URL+"/docs/intro")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{srv.URL + "/about", srv.URL + "/missing"}; !slices.Equal(got, want) {
		t.Errorf("links = %q, want %q", got, want)
	}
}

func TestHTTPFetcher_Non2xxIsError(t *testing.T) {
	srv := newSite(t)
	_, err := (&HTTPFetcher{}).Fetch(t.Context(), srv.URL+"/missing")
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("err = %v, want an error mentioning 404", err)
	}
}

func TestCrawl_EndToEndHTTP(t *testing.T) {
	srv := newSite(t)
	got, err := Crawl(t.Context(), srv.URL+"/", &HTTPFetcher{}, Options{MaxDepth: 3, Concurrency: 4, SameHost: true})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, r := range got {
		lines = append(lines, fmt.Sprintf("%s d=%d err=%v", strings.TrimPrefix(r.URL, srv.URL), r.Depth, r.Err != nil))
	}
	want := []string{
		"/ d=0 err=false",
		"/about d=1 err=false",
		"/docs/intro d=1 err=false",
		"/missing d=2 err=true",
	}
	if !slices.Equal(lines, want) {
		t.Errorf("crawl =\n %s\nwant\n %s", strings.Join(lines, "\n "), strings.Join(want, "\n "))
	}
}
