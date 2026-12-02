# Problem 20 — URL Shortener on database/sql (capstone)

**Day 10 · Hard · ~2h30m**

## Story
The classic system-design warm-up ("design bit.ly"), but you actually **build** it, the right way:
`database/sql` with context everywhere, a migration, unique constraints mapped to domain errors,
atomic counters, a transaction, and an HTTP API. You've worked with PostgreSQL and ClickHouse. This
covers the Go side of database access that interviewers poke at: connection pools, `sql.ErrNoRows`,
transactions, and lost updates.

## What you implement — `src/shortener.go`
Everything with a `TODO`. Requirements that the tests check:
- `Open` runs `CREATE TABLE IF NOT EXISTS ...` and works for **concurrent** use. SQLite allows one writer
  at a time, so either `db.SetMaxOpenConns(1)` or a busy timeout DSN
  (`file.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)`). Know why.
- **Never** build SQL with string concatenation. Use `?` placeholders. (The tests include `drop'table`.)
- `sql.ErrNoRows` → `ErrNotFound`. A UNIQUE constraint violation → `ErrConflict`.
- `Resolve` increments hits **atomically**: `UPDATE ... SET hits = hits + 1 ... RETURNING url`
  (SQLite ≥ 3.35 supports `RETURNING`), not read-then-write.
- `Rename` uses a **transaction** (`BeginTx`, `defer tx.Rollback()`, `Commit`).
- Every call uses the `...Context` variants and honors cancellation.

## Go concepts you'll use
`database/sql` (`QueryRowContext`, `ExecContext`, `BeginTx`, `Scan`, `sql.ErrNoRows`) · connection pool settings ·
driver registration via blank import · `crypto/rand` for codes · `net/url` validation · domain error mapping ·
`errors.Is` · HTTP + JSON (problems 6, 16)

<details><summary>Hint 1 — schema</summary>

```sql
CREATE TABLE IF NOT EXISTS links (
  code       TEXT PRIMARY KEY,
  url        TEXT NOT NULL,
  hits       INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL            -- unix nanos or seconds; you choose
);
CREATE INDEX IF NOT EXISTS links_hits ON links(hits DESC, code);
```
</details>

<details><summary>Hint 2 — detecting a unique violation</summary>

The modernc driver returns `*sqlite.Error` with `Code()`. The simplest portable trick is checking the message for
`UNIQUE constraint failed`. Better: `errors.As(err, &se)` and compare to `sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY`
(package `modernc.org/sqlite/lib`).
</details>

<details><summary>Hint 3 — random code with retry</summary>

`binary.BigEndian.Uint64` of 8 `crypto/rand` bytes → `Base62` → take 7 chars (left-pad if shorter).
`INSERT` and retry up to 5 times on `ErrConflict`.
</details>

## Stretch goals
- `make attempt P=20 NAME=postgres`: swap in `pgx` against a Docker Postgres (`docker run -p 5432:5432 -e POSTGRES_PASSWORD=x postgres:17`).
  Which SQL changes (placeholders `$1`, `ON CONFLICT`)?
- At 10k redirects/sec, a write per hit is too much. Batch hit counts in memory and flush every second. What's lost on crash?
- Add an expiry column + cleanup job (problem 13's scheduler!).
- Explain isolation levels: which anomaly would a read-then-write `Resolve` hit under READ COMMITTED in Postgres?
