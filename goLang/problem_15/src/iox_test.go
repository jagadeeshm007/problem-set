package iox

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"hash/crc32"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

func TestCountingWriter(t *testing.T) {
	var buf bytes.Buffer
	cw := &CountingWriter{W: &buf}
	io.WriteString(cw, "hello ")
	io.Copy(cw, strings.NewReader("world"))
	if cw.N != 11 || buf.String() != "hello world" {
		t.Errorf("N=%d buf=%q", cw.N, buf.String())
	}
	var _ io.Writer = cw
}

func TestLimitWriter(t *testing.T) {
	var buf bytes.Buffer
	w := LimitWriter(&buf, 8)
	if n, err := w.Write([]byte("abcde")); n != 5 || err != nil {
		t.Fatalf("first write = %d, %v", n, err)
	}
	n, err := w.Write([]byte("fghij"))
	if n != 3 || !errors.Is(err, ErrWriteLimit) {
		t.Errorf("crossing write = %d, %v; want 3, ErrWriteLimit", n, err)
	}
	if n, err := w.Write([]byte("x")); n != 0 || !errors.Is(err, ErrWriteLimit) {
		t.Errorf("after limit = %d, %v", n, err)
	}
	if buf.String() != "abcdefgh" {
		t.Errorf("buf = %q", buf.String())
	}
}

func TestUpperReader(t *testing.T) {
	in := "Hello, Gophers! ünïcode stays: 123 xyz"
	want := []byte("HELLO, GOPHERS! üNïCODE STAYS: 123 XYZ") // only ASCII a-z change
	if err := iotest.TestReader(UpperReader(strings.NewReader(in)), want); err != nil {
		t.Error(err)
	}
	// One byte at a time must also work, and must not lose data.
	got, err := io.ReadAll(UpperReader(iotest.OneByteReader(strings.NewReader("abc"))))
	if err != nil || string(got) != "ABC" {
		t.Errorf("OneByteReader: %q, %v", got, err)
	}
	// Errors from the source are propagated.
	boom := errors.New("boom")
	if _, err := io.ReadAll(UpperReader(iotest.ErrReader(boom))); !errors.Is(err, boom) {
		t.Errorf("err = %v, want boom", err)
	}
}

func TestHashAll(t *testing.T) {
	data := strings.Repeat("the quick brown fox ", 10_000)
	sum := sha256.Sum256([]byte(data))
	got, err := HashAll(iotest.HalfReader(strings.NewReader(data)))
	if err != nil {
		t.Fatal(err)
	}
	want := Digest{SHA256: hex.EncodeToString(sum[:]), CRC32: crc32.ChecksumIEEE([]byte(data)), Size: int64(len(data))}
	if got != want {
		t.Errorf("HashAll = %+v\nwant %+v", got, want)
	}
	boom := errors.New("disk error")
	if _, err := HashAll(io.MultiReader(strings.NewReader("x"), iotest.ErrReader(boom))); !errors.Is(err, boom) {
		t.Errorf("err = %v, want disk error", err)
	}
}

func TestGzip_RoundTrip(t *testing.T) {
	data := strings.Repeat("compress me please ", 50_000) // ~1MB
	rc := Gzip(strings.NewReader(data))
	defer rc.Close()
	zr, err := gzip.NewReader(rc)
	if err != nil {
		t.Fatalf("output is not gzip: %v", err)
	}
	out, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != data {
		t.Error("round trip mismatch")
	}
}

func TestGzip_SourceErrorSurfaces(t *testing.T) {
	boom := errors.New("upstream died")
	rc := Gzip(io.MultiReader(strings.NewReader("partial data"), iotest.ErrReader(boom)))
	defer rc.Close()
	if _, err := io.ReadAll(rc); !errors.Is(err, boom) {
		t.Errorf("err = %v, want the source error (hint: PipeWriter.CloseWithError)", err)
	}
}

func TestGzip_EarlyCloseDoesNotLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 20 {
		rc := Gzip(strings.NewReader(strings.Repeat("x", 1<<20)))
		rc.Read(make([]byte, 10))
		rc.Close()
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("goroutine leak: %d before, %d after", before, runtime.NumGoroutine())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestStatusRecorder(t *testing.T) {
	tests := []struct {
		name       string
		h          http.HandlerFunc
		wantStatus int
		wantBytes  int64
	}{
		{"implicit 200", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "hello") }, 200, 5},
		{"explicit 404", func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }, 404, 19},
		{"no body", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }, 204, 0},
		{"nothing at all", func(w http.ResponseWriter, r *http.Request) {}, 200, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			sr := &StatusRecorder{ResponseWriter: rec}
			tc.h(sr, httptest.NewRequest("GET", "/", nil))
			if sr.Status == 0 {
				sr.Status = 200 // tolerate lazy defaulting only if nothing was written
				if tc.wantBytes > 0 {
					t.Error("Status must be set to 200 on the first Write")
				}
			}
			if sr.Status != tc.wantStatus || sr.Bytes != tc.wantBytes {
				t.Errorf("Status=%d Bytes=%d, want %d %d", sr.Status, sr.Bytes, tc.wantStatus, tc.wantBytes)
			}
			if rec.Code != tc.wantStatus {
				t.Errorf("underlying writer got %d", rec.Code)
			}
		})
	}
}

func TestStatusRecorder_UnwrapForFlush(t *testing.T) {
	rec := httptest.NewRecorder()
	sr := &StatusRecorder{ResponseWriter: rec}
	if u, ok := any(sr).(interface{ Unwrap() http.ResponseWriter }); !ok || u.Unwrap() != rec {
		t.Fatal("StatusRecorder must have Unwrap() http.ResponseWriter returning the wrapped writer")
	}
	if err := http.NewResponseController(sr).Flush(); err != nil {
		t.Errorf("Flush through ResponseController failed: %v", err)
	}
	if !rec.Flushed {
		t.Error("underlying recorder was not flushed")
	}
}
