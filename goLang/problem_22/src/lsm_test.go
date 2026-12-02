package lsm

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func rawRecord(op Op, k, v string) []byte {
	payload := []byte{byte(op)}
	payload = binary.BigEndian.AppendUint32(payload, uint32(len(k)))
	payload = append(payload, k...)
	payload = append(payload, v...)
	out := binary.BigEndian.AppendUint32(nil, uint32(len(payload)))
	out = binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(payload))
	return append(out, payload...)
}

func replayAll(t *testing.T, path string) ([]Record, error) {
	t.Helper()
	var got []Record
	err := ReplayWAL(path, func(r Record) error { got = append(got, r); return nil })
	return got, err
}

func TestWAL_FormatAndReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")
	w, err := OpenWAL(path)
	if err != nil {
		t.Fatal(err)
	}
	w.Append(Record{Op: OpPut, Key: []byte("a"), Value: []byte("1")})
	w.Append(Record{Op: OpDel, Key: []byte("bb")})
	w.Close()
	raw, _ := os.ReadFile(path)
	want := append(rawRecord(OpPut, "a", "1"), rawRecord(OpDel, "bb", "")...)
	if !bytes.Equal(raw, want) {
		t.Fatalf("on-disk bytes differ from the documented format\n got %x\nwant %x", raw, want)
	}
	got, err := replayAll(t, path)
	if err != nil || len(got) != 2 || string(got[0].Key) != "a" || string(got[0].Value) != "1" || got[1].Op != OpDel {
		t.Fatalf("replay = %+v, %v", got, err)
	}
	if got, err := replayAll(t, filepath.Join(t.TempDir(), "missing.log")); err != nil || len(got) != 0 {
		t.Errorf("missing file: %v %v", got, err)
	}
}

func TestWAL_TornTailIsIgnored(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")
	good := append(rawRecord(OpPut, "k1", "v1"), rawRecord(OpPut, "k2", "v2")...)
	torn := rawRecord(OpPut, "k3", "v3")
	for cut := 1; cut < len(torn); cut++ {
		os.WriteFile(path, append(slices.Clone(good), torn[:cut]...), 0o644)
		got, err := replayAll(t, path)
		if err != nil || len(got) != 2 {
			t.Fatalf("torn tail cut at %d: got %d records, err %v (want 2, nil)", cut, len(got), err)
		}
	}
	bad := slices.Clone(torn)
	bad[len(bad)-1] ^= 0xFF // checksum mismatch on the final record = torn write too
	os.WriteFile(path, append(slices.Clone(good), bad...), 0o644)
	if got, err := replayAll(t, path); err != nil || len(got) != 2 {
		t.Fatalf("bad final record: %d %v", len(got), err)
	}
}

func TestWAL_CorruptionInTheMiddle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")
	first := rawRecord(OpPut, "k1", "v1")
	first[len(first)-1] ^= 0xFF
	os.WriteFile(path, append(first, rawRecord(OpPut, "k2", "v2")...), 0o644)
	if _, err := replayAll(t, path); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("err = %v, want ErrCorrupt", err)
	}
}

func TestBloom(t *testing.T) {
	const n = 10_000
	b := NewBloom(n, 0.01)
	for i := range n {
		b.Add(fmt.Appendf(nil, "key-%d", i))
	}
	for i := range n {
		if !b.MayContain(fmt.Appendf(nil, "key-%d", i)) {
			t.Fatalf("false negative for key-%d", i)
		}
	}
	fp := 0
	for i := range n {
		if b.MayContain(fmt.Appendf(nil, "other-%d", i)) {
			fp++
		}
	}
	if rate := float64(fp) / n; rate > 0.02 {
		t.Errorf("false-positive rate %.3f, want <= 0.02 for p=0.01", rate)
	}
	raw, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) > 14_000 {
		t.Errorf("filter is %d bytes; ~12KB expected for n=10k p=1%% (did you size it with the formula?)", len(raw))
	}
	b2, err := UnmarshalBloom(raw)
	if err != nil || !b2.MayContain([]byte("key-42")) {
		t.Fatalf("roundtrip failed: %v", err)
	}
}

func mustGet(t *testing.T, db *DB, k, want string) {
	t.Helper()
	v, err := db.Get([]byte(k))
	if err != nil || string(v) != want {
		t.Fatalf("Get(%q) = %q, %v; want %q", k, v, err, want)
	}
}

func mustMissing(t *testing.T, db *DB, k string) {
	t.Helper()
	if v, err := db.Get([]byte(k)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get(%q) = %q, %v; want ErrNotFound", k, v, err)
	}
}

func TestDB_BasicAndTombstonesAcrossFlush(t *testing.T) {
	db, err := Open(t.TempDir(), Options{MemtableBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.Put([]byte("a"), []byte("1"))
	db.Put([]byte("b"), []byte("2"))
	db.Put([]byte("a"), []byte("1b"))
	mustGet(t, db, "a", "1b")
	if err := db.Flush(); err != nil {
		t.Fatal(err)
	}
	if db.SSTables() != 1 {
		t.Fatalf("SSTables = %d after one flush", db.SSTables())
	}
	db.Delete([]byte("a")) // tombstone in memtable must hide the SSTable value
	mustMissing(t, db, "a")
	db.Flush() // ...and still hide it once the tombstone itself is on disk
	mustMissing(t, db, "a")
	mustGet(t, db, "b", "2")
	mustMissing(t, db, "zzz")
	v, _ := db.Get([]byte("b"))
	v[0] = 'X'
	mustGet(t, db, "b", "2") // Get returns a copy
}

func TestDB_AutoFlushAndScan(t *testing.T) {
	db, _ := Open(t.TempDir(), Options{MemtableBytes: 2048})
	defer db.Close()
	want := map[string]string{}
	rng := rand.New(rand.NewPCG(1, 2))
	for i := range 3000 {
		k := fmt.Sprintf("user:%04d", rng.IntN(800))
		if i%7 == 0 {
			db.Delete([]byte(k))
			delete(want, k)
			continue
		}
		v := fmt.Sprintf("v%d", i)
		db.Put([]byte(k), []byte(v))
		want[k] = v
	}
	if db.SSTables() < 5 {
		t.Fatalf("SSTables = %d: memtable should auto-flush past MemtableBytes", db.SSTables())
	}
	for k, v := range want {
		mustGet(t, db, k, v)
	}
	got, err := db.Scan([]byte("user:0100"), []byte("user:0200"))
	if err != nil {
		t.Fatal(err)
	}
	var wantKeys []string
	for k := range want {
		if k >= "user:0100" && k < "user:0200" {
			wantKeys = append(wantKeys, k)
		}
	}
	slices.Sort(wantKeys)
	if len(got) != len(wantKeys) {
		t.Fatalf("Scan returned %d pairs, want %d", len(got), len(wantKeys))
	}
	for i, kv := range got {
		if string(kv.Key) != wantKeys[i] || string(kv.Value) != want[wantKeys[i]] {
			t.Fatalf("Scan[%d] = %s=%s, want %s=%s", i, kv.Key, kv.Value, wantKeys[i], want[wantKeys[i]])
		}
	}
	if all, _ := db.Scan(nil, nil); len(all) != len(want) {
		t.Errorf("full scan = %d, want %d", len(all), len(want))
	}
}

func TestDB_BloomSkipsFiles(t *testing.T) {
	db, _ := Open(t.TempDir(), Options{MemtableBytes: 1 << 20})
	defer db.Close()
	for f := range 5 {
		for i := range 200 {
			db.Put(fmt.Appendf(nil, "f%d-k%d", f, i), []byte("x"))
		}
		db.Flush()
	}
	before := db.BloomSkips()
	for i := range 100 {
		mustMissing(t, db, fmt.Sprintf("absent-%d", i))
	}
	if skips := db.BloomSkips() - before; skips < 450 {
		t.Errorf("only %d of 500 SSTable lookups were skipped by Bloom filters", skips)
	}
}

func copyDir(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	entries, _ := os.ReadDir(src)
	for _, e := range entries {
		in, _ := os.Open(filepath.Join(src, e.Name()))
		out, _ := os.Create(filepath.Join(dst, e.Name()))
		io.Copy(out, in)
		in.Close()
		out.Close()
	}
	return dst
}

func TestDB_CrashRecovery(t *testing.T) {
	dir := t.TempDir()
	db, _ := Open(dir, Options{MemtableBytes: 1 << 20})
	db.Put([]byte("flushed"), []byte("yes"))
	db.Flush()
	db.Put([]byte("only-in-wal"), []byte("1"))
	db.Delete([]byte("flushed"))
	// "crash": copy the files as they are on disk right now, without Close.
	crashed := copyDir(t, dir)
	db.Close()

	// Simulate a torn final write too.
	f, _ := os.OpenFile(filepath.Join(crashed, "wal.log"), os.O_APPEND|os.O_WRONLY, 0)
	f.Write(rawRecord(OpPut, "torn", "x")[:7])
	f.Close()

	db2, err := Open(crashed, Options{MemtableBytes: 1 << 20})
	if err != nil {
		t.Fatalf("reopen after crash: %v", err)
	}
	defer db2.Close()
	mustGet(t, db2, "only-in-wal", "1")
	mustMissing(t, db2, "flushed")
	mustMissing(t, db2, "torn")
	db2.Put([]byte("after"), []byte("ok")) // log must still be appendable after the torn tail
	mustGet(t, db2, "after", "ok")
}

func TestDB_ReopenAndCompact(t *testing.T) {
	dir := t.TempDir()
	db, _ := Open(dir, Options{MemtableBytes: 1 << 20})
	for round := range 4 {
		for i := range 300 {
			db.Put(fmt.Appendf(nil, "k%03d", i), fmt.Appendf(nil, "r%d", round))
		}
		db.Flush()
	}
	for i := range 150 {
		db.Delete(fmt.Appendf(nil, "k%03d", i))
	}
	db.Flush()
	db.Close()

	db, err := Open(dir, Options{MemtableBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if db.SSTables() != 5 {
		t.Fatalf("reopened with %d SSTables, want 5", db.SSTables())
	}
	sizeBefore := dirSize(t, dir)
	if err := db.Compact(); err != nil {
		t.Fatal(err)
	}
	if db.SSTables() != 1 {
		t.Fatalf("after Compact: %d SSTables, want 1", db.SSTables())
	}
	if after := dirSize(t, dir); after*3 > sizeBefore {
		t.Errorf("compaction kept too much: %d -> %d bytes (old versions and tombstones should be gone)", sizeBefore, after)
	}
	mustMissing(t, db, "k010")
	mustGet(t, db, "k200", "r3")
	if ssts, _ := filepath.Glob(filepath.Join(dir, "*.sst")); len(ssts) != 1 {
		t.Errorf("old SSTable files not deleted: %v", ssts)
	}
	all, _ := db.Scan(nil, nil)
	if len(all) != 150 {
		t.Errorf("live keys after compaction = %d, want 150", len(all))
	}
}

func dirSize(t *testing.T, dir string) int64 {
	var n int64
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if info, err := e.Info(); err == nil {
			n += info.Size()
		}
	}
	return n
}

func BenchmarkPut(b *testing.B) {
	db, _ := Open(b.TempDir(), Options{MemtableBytes: 4 << 20})
	defer db.Close()
	v := bytes.Repeat([]byte("v"), 100)
	for i := 0; b.Loop(); i++ {
		db.Put(fmt.Appendf(nil, "key-%d", i), v)
	}
}
