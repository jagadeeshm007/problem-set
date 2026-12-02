# Problem 22 — Storage Engine: Write-Ahead Log + LSM Tree + Bloom Filters

**Week 7 · Hard · ~3h**

## Why this one is for you
Kafka is a log. ClickHouse MergeTree parts are sorted immutable files merged in the background. RocksDB (under
CockroachDB, TiKV, Kafka Streams state stores) is an LSM tree. "How does a database survive a crash?" and "why
are LSM writes fast but reads need Bloom filters?" are classic senior questions. Building one makes write
amplification, compaction and torn writes concrete instead of buzzwords.

## What you implement
1. **`wal.go`**: the exact record format in the doc comment, append, and replay that tolerates a **torn final
   record** (a crash mid-write) but reports corruption in the middle of the log.
2. **`bloom.go`**: size from (n, p), Kirsch–Mitzenmacher double hashing, (un)marshal.
3. **`db.go`**: memtable → SSTable flush (atomic rename), reads newest-first with Bloom skips, tombstones,
   range scans, crash recovery from the WAL, and full compaction.
You choose the SSTable file layout (sorted records + a footer with the Bloom filter is plenty; a sparse index is a stretch).

## Concepts
Durability vs `fsync` (what survives a *process* crash vs a *power* loss) · checksums · write-ahead logging ·
sorted runs · tombstones and why deletes need them · read/write/space amplification · Bloom filter math ·
atomic file replacement (`os.Rename`) · k-way merge for compaction and scans (you did it in problem 18)

<details><summary>Hint 1 — memtable</summary>

A `map[string]entry` plus sorting keys at flush/scan time is fine to start. A skiplist (or `slices.BinarySearch`
into a sorted slice) is the real thing. `entry` needs a `deleted bool` for tombstones.
</details>

<details><summary>Hint 2 — SSTable</summary>

Write `[record][record]...[bloom bytes][8-byte bloom offset]`. Records sorted by key, same encoding as the WAL
payload. On Open, load each file's records (or just its Bloom filter + an index of offsets) and name files with an
increasing sequence number (`000007.sst`) so "newest" is the highest number.
</details>

<details><summary>Hint 3 — compaction</summary>

Merge all tables newest-first: the first time you see a key wins. Drop it if it's a tombstone (safe here because
you compact *everything*. In leveled compaction you may only drop tombstones at the bottom level, so ask why).
Write the new file, rename it in, then delete the old ones.
</details>

## Interview drill
1. Why does an LSM tree have higher read amplification than a B-tree, and how do Bloom filters and compaction fight it?
2. `write()` returned. Is the data durable? What about after `fsync`? What does group commit buy you?
3. Size-tiered vs leveled compaction: which favors writes, which favors reads and space?
4. Why can't you drop a tombstone during a partial compaction?
5. How do ClickHouse parts / Kafka segments resemble this design?

## Stretch
- `fsync` policy option (every write / every N ms / never) + a benchmark comparing them.
- Sparse index + binary search so Get reads one block instead of loading whole files.
- Leveled compaction with size ratios.
