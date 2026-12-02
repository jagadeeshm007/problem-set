# Problem 12 — Consistent Hashing Ring

**Day 6 · Medium-Hard · ~1h15m**

## Story
You shard a cache across 5 Redis nodes with `hash(key) % 5`. Then you add a 6th node and
**~83% of keys move**: the cache hit rate falls off a cliff and the database melts. Consistent hashing
moves only **~1/6** of the keys. It's a classic system-design interview topic (designing a distributed
cache or a load balancer), and here you build it.

## What you implement — `src/ring.go`
- Each real node gets `replicas` **virtual nodes** at `hash("node#i")`, so load spreads evenly.
- `Get(key)`: the first virtual node clockwise from `hash(key)`, wrapping around. **O(log n)**
  (a sorted slice + `sort.Search` / `slices.BinarySearch`).
- `GetN(key, n)`: distinct real nodes clockwise, for replication.
- Concurrency-safe (`sync.RWMutex`: Get is read-heavy).

Tests check exact placement with a predictable hash, load balance (±25%), that only ~1/6 of keys
move when a node is added (and only *to* the new node), and that everything is race-free.

## Go concepts you'll use
`hash/crc32` · sorted slices + binary search · maps for position → node · `sync.RWMutex` ·
function types (`HashFunc`) · modular wrap-around · benchmarks

<details><summary>Hint 1 — data layout</summary>

`positions []uint32` (sorted) + `owner map[uint32]string` + `nodes map[string]struct{}`.
Remove = rebuild `positions` without that node's entries (fine for rare topology changes).
</details>

<details><summary>Hint 2 — wrap-around</summary>

`i, _ := slices.BinarySearch(positions, h)`. If `i == len(positions)`, use `i = 0`.
</details>

## Stretch goals
- Hash collisions between two virtual nodes: what happens today? Make it deterministic.
- Implement **rendezvous (HRW) hashing** and compare distribution and movement. When would you pick it instead?
- Bounded-load consistent hashing (Google 2017): no node gets more than `(1+ε)` × the average load.
