# Problem 24 — Postgres Lab: Isolation, Indexes, Keyset Pagination, Idempotency

**Week 8 · Medium-Hard · ~3h** · needs Docker (tests start `postgres:17-alpine`) or set `PG_URL=postgres://...`

## Why
ClickHouse and Redis are on your resume, but in every backend loop the database is Postgres, and the questions are
always the same: "two requests withdraw at once," "why is this query slow," "paginate a 100M-row table," "the client
retried the payment." Here you hit each bug against a real database, then fix it.

## What you implement
| Task | Where | The bug you must prevent |
|---|---|---|
| 1 `Withdraw` | `src/lab.go` | **Lost update**: read balance → compute → write races with other withdrawals |
| 2 `GoOffCall` | `src/lab.go` | **Write skew**: two doctors both see "someone else is on call" and both leave |
| 3 indexes | `src/indexes.sql` | Three queries doing Seq Scans over 200k rows (one also sorts) |
| 4 `ListUserEvents` | `src/lab.go` | OFFSET pagination: slow on deep pages, duplicates/skips when rows are inserted |
| 5 `CreatePayment` | `src/lab.go` | Double charge when the client retries or two requests race |

`schema.sql` is PROVIDED. The tests inject a sleep through `betweenReadAndWrite()` (see its comment), so a race
window is **guaranteed** to open: a naive solution fails every time, not just sometimes.

## Concepts
READ COMMITTED vs REPEATABLE READ vs SERIALIZABLE (SSI) · atomic conditional UPDATE · `SELECT … FOR UPDATE` ·
serialization failures (SQLSTATE `40001`) and retry loops · B-tree column order and `DESC` · partial indexes ·
expression indexes · `EXPLAIN (ANALYZE, BUFFERS)` · row-value comparison `(a, b) < ($1, $2)` · `ON CONFLICT` · pgx v5
(`pgxpool`, `pgx.BeginTxFunc`, `pgx.CollectRows`, `*pgconn.PgError`)

<details><summary>Hint 1 — Withdraw</summary>

You don't need a transaction. One statement can check and subtract at the same time; then look at `RowsAffected()`.
</details>

<details><summary>Hint 2 — write skew</summary>

`FOR UPDATE` on the rows you counted works here, but not when the conflicting row doesn't exist yet (phantoms).
SERIALIZABLE catches both. Then a loser gets `40001` and you must re-run the WHOLE transaction.
Use `errors.As(err, &pgErr)` and check `pgErr.Code`.
</details>

<details><summary>Hint 3 — indexes</summary>

Query 1 wants rows of one user already in `created_at DESC` order, so think about which column goes first.
Query 2 touches ~1% of rows, so a partial index suits it. Query 3 filters on `payload->>'sku'` (note the double parentheses).
Check them yourself: `EXPLAIN SELECT …` before and after.
</details>

<details><summary>Hint 4 — keyset + idempotency</summary>

Fetch `limit+1` rows to know whether a next page exists. Ties in `created_at` are why the cursor holds the id too.
For payments: `INSERT … ON CONFLICT (idempotency_key) DO NOTHING RETURNING id`. Zero rows means it already existed,
so SELECT it.
</details>

## Interview drill
1. Which isolation level prevents lost updates in Postgres? Which prevents write skew? What does each cost?
2. `FOR UPDATE` vs `FOR NO KEY UPDATE` vs `FOR SHARE` vs advisory locks.
3. Why can't an index on `(created_at, user_id)` serve query 1 well? When does Postgres ignore your index?
4. OFFSET 1,000,000: what does the database actually do? How do you jump to page 500 with keyset pagination (you mostly don't)?
5. Idempotency keys in a distributed system: where do you store them, for how long, and what do you return for a
   retry that arrives while the first request is still in flight?
6. Your Kafka→Parquet pipeline was idempotent. Compare that to idempotency at the API layer.

## Stretch
- Run task 2 with `FOR UPDATE` instead, then add a doctor (an INSERT) concurrently. Does it still hold?
- `EXPLAIN (ANALYZE, BUFFERS)` the keyset query at page 1 vs page 900, against an OFFSET version.
- Store the payment request hash with the key: same key + different body → 422.
