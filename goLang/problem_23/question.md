# Problem 23 — Raft: Leader Election + Log Replication

**Week 7 · Hard · ~3h**

## Why
etcd (under every Kubernetes cluster you run), Consul, CockroachDB, TiKV and Kafka's KRaft all use Raft.
"How does a replicated log stay consistent when the leader dies?" is the deepest distributed-systems question
you'll get, and almost nobody has implemented the answer. After this you can explain terms, quorums, the
up-to-date check and the "only commit entries from your own term" rule from experience.

## Design (read `src/types.go`)
Tick-driven like `etcd/raft`: no goroutines, no clocks. `Tick()`, `Step(msg)` and `Propose(data)` **return** the
messages to send, and the test harness delivers them through a simulated network with random ordering, drops,
crashes and partitions. After **every** step it checks the safety properties:
- **Election safety**: at most one leader per term
- **State machine safety**: no two nodes ever commit different entries at the same index

## What you implement — `src/node.go`
Everything in the `Step` doc comment (Raft paper §5.1–5.4, Figure 2). Skip snapshots and membership changes.

## Concepts
Terms as logical clocks · randomized election timeouts · RequestVote + the log up-to-date rule · AppendEntries
consistency check (prevLogIndex/prevLogTerm) · conflict truncation · nextIndex backoff · majority commit ·
Figure 8 (never commit a previous-term entry by counting replicas) · deterministic simulation testing

<details><summary>Hint 1 — state</summary>

`term, votedFor, log []Entry` (persistent) · `state, leader, commit` · leader: `next, match map[int]uint64` ·
timers: `elapsed, timeout int`. `lastIndex() = len(log)`, `termAt(i)` returns 0 for i == 0.
</details>

<details><summary>Hint 2 — becoming leader</summary>

Set `next[p] = lastIndex()+1`, `match[p] = 0`, and broadcast MsgApp immediately (an empty heartbeat with the
right prevLogIndex/prevLogTerm). Many implementations also append a no-op entry in the new term, so earlier
entries get committed sooner (§8). Optional here.
</details>

<details><summary>Hint 3 — commit rule</summary>

For N from lastIndex down to commit+1: if `log[N].Term == term` and a majority (counting self) has `match >= N`,
set `commit = N` and stop. Followers learn it through the next MsgApp's `Commit`.
</details>

## Interview drill
1. Why randomize election timeouts? What happens with fixed ones?
2. Why must a voter refuse candidates with less up-to-date logs? Which property breaks otherwise?
3. Explain Figure 8: why can't a leader commit an old-term entry just because a majority has it?
4. How does Raft compare to Kafka's ISR replication? To Paxos?
5. etcd recommends 3 or 5 members, not 4 or 6. Why?

## Stretch
- Persistence: write term/vote/log through your problem 22 WAL before replying (and a restart test).
- Snapshots + `InstallSnapshot`. PreVote (avoids disruptive rejoining nodes).
- Run it for real: wrap each Node in a goroutine with channels and `time.Ticker`.
