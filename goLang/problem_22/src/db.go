package lsm

import "errors"

var ErrNotFound = errors.New("lsm: key not found")

type Options struct {
	// MemtableBytes: flush the memtable to a new SSTable once keys+values exceed this many bytes.
	MemtableBytes int
}

type KV struct {
	Key, Value []byte
}

// DB layout inside dir (you choose file contents; the tests only rely on these names):
//
//	dir/wal.log        the current write-ahead log
//	dir/*.sst          SSTables, one per flush/compaction (newest wins on reads)
//
// Rules:
//   - Put/Delete append to the WAL FIRST, then update the memtable.
//   - Delete writes a tombstone (it must hide older values that live in SSTables).
//   - Flush writes the memtable as a new sorted SSTable (with a Bloom filter), then starts an empty WAL.
//     Write the file under a temp name and os.Rename it, so a crash never leaves a half-written .sst.
//   - Get: memtable, then SSTables newest → oldest, skipping files whose Bloom filter says no.
//   - Open replays wal.log into the memtable (crash recovery) and loads the existing SSTables.
//   - Compact merges all SSTables into ONE, keeping only the newest version of each key and dropping tombstones.
type DB struct {
	// TODO: your fields
}

func Open(dir string, opts Options) (*DB, error) {
	// TODO: implement
	return &DB{}, nil
}

func (db *DB) Put(key, value []byte) error {
	// TODO: implement
	return nil
}

func (db *DB) Delete(key []byte) error {
	// TODO: implement
	return nil
}

// Get returns a copy of the value, or ErrNotFound (also for deleted keys).
func (db *DB) Get(key []byte) ([]byte, error) {
	// TODO: implement
	return nil, ErrNotFound
}

// Scan returns live pairs with start <= key < end (nil end = no upper bound), sorted by key.
func (db *DB) Scan(start, end []byte) ([]KV, error) {
	// TODO: implement
	return nil, nil
}

func (db *DB) Flush() error {
	// TODO: implement
	return nil
}

func (db *DB) Compact() error {
	// TODO: implement
	return nil
}

// SSTables reports how many .sst files are live.
func (db *DB) SSTables() int {
	// TODO: implement
	return 0
}

// BloomSkips counts SSTables skipped thanks to Bloom filters during Get (for the tests and your curiosity).
func (db *DB) BloomSkips() int {
	// TODO: implement
	return 0
}

// Close flushes nothing: the WAL already holds unflushed data. It closes files.
func (db *DB) Close() error {
	// TODO: implement
	return nil
}
