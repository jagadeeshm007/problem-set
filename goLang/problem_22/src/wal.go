// Package lsm is a tiny log-structured storage engine: a write-ahead log for durability,
// a sorted in-memory memtable, immutable sorted SSTable files on disk, Bloom filters to skip
// files, and compaction. This is the design behind LevelDB/RocksDB, Cassandra and ClickHouse parts.
package lsm

import "errors"

// ErrCorrupt means a WAL record in the MIDDLE of the log failed its checksum.
// (A damaged/partial LAST record is a torn write from a crash: stop there, it is not an error.)
var ErrCorrupt = errors.New("lsm: corrupt log record")

// Op is a log operation.
type Op byte

const (
	OpPut Op = 1
	OpDel Op = 2
)

// Record is one logical write.
type Record struct {
	Op    Op
	Key   []byte
	Value []byte // empty for OpDel
}

// WAL record format on disk (the tests write raw bytes, so follow it exactly):
//
//	[4 bytes length N, big-endian uint32][4 bytes CRC-32 (IEEE) of the payload, big-endian][N bytes payload]
//	payload = [1 byte Op][4 bytes key length, big-endian][key][value]
type WAL struct {
	// TODO: your fields
}

// OpenWAL opens (creating if needed) the log at path for appending.
func OpenWAL(path string) (*WAL, error) {
	// TODO: implement
	return &WAL{}, nil
}

// Append writes one record. When it returns, the bytes must have reached the file (a write syscall),
// so a crash of THIS process can't lose it. (fsync on every append is optional: see question.md.)
func (w *WAL) Append(r Record) error {
	// TODO: implement
	return nil
}

// Close closes the file.
func (w *WAL) Close() error {
	// TODO: implement
	return nil
}

// ReplayWAL calls fn for every intact record in order. A missing file replays nothing.
// A truncated or checksum-failing FINAL record is ignored (torn write). A bad record followed by
// more data returns ErrCorrupt (wrapped).
func ReplayWAL(path string, fn func(Record) error) error {
	// TODO: implement
	return nil
}
