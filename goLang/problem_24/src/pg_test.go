package pglab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	pgURL   string
	skipWhy string
)

func TestMain(m *testing.M) {
	pgURL = os.Getenv("PG_URL")
	var container string
	if pgURL == "" {
		out, err := exec.Command("docker", "run", "-d", "--rm", "-e", "POSTGRES_PASSWORD=pg", "-p", "127.0.0.1::5432", "postgres:17-alpine").Output()
		if err != nil {
			skipWhy = "docker unavailable (set PG_URL to use your own Postgres): " + err.Error()
		} else {
			container = strings.TrimSpace(string(out))
			port, _ := exec.Command("docker", "port", container, "5432/tcp").Output()
			pgURL = "postgres://postgres:pg@" + strings.TrimSpace(strings.Split(string(port), "\n")[0]) + "/postgres?sslmode=disable"
		}
	}
	code := m.Run()
	if container != "" {
		exec.Command("docker", "rm", "-f", container).Run()
	}
	os.Exit(code)
}

var schemaOnce sync.Once

func setup(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if skipWhy != "" {
		t.Skip(skipWhy)
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(pgURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 20
	var db *pgxpool.Pool
	deadline := time.Now().Add(60 * time.Second)
	for {
		db, err = pgxpool.NewWithConfig(ctx, cfg)
		if err == nil {
			if err = db.Ping(ctx); err == nil {
				break
			}
			db.Close()
		}
		if time.Now().After(deadline) {
			t.Fatalf("postgres not ready: %v", err)
		}
		time.Sleep(300 * time.Millisecond)
	}
	t.Cleanup(db.Close)
	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, string(schema)); err != nil {
		t.Fatal(err)
	}
	betweenReadAndWrite = func() { time.Sleep(20 * time.Millisecond) }
	t.Cleanup(func() { betweenReadAndWrite = func() {} })
	return db
}

func TestWithdraw(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	db.Exec(ctx, `INSERT INTO accounts VALUES (1, 10000)`)
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, poor := 0, 0
	for range 150 {
		wg.Go(func() {
			err := Withdraw(ctx, db, 1, 100)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, ErrInsufficientFunds):
				poor++
			default:
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
	wg.Wait()
	var bal int64
	db.QueryRow(ctx, `SELECT balance_paise FROM accounts WHERE id = 1`).Scan(&bal)
	if ok != 100 || poor != 50 || bal != 0 {
		t.Fatalf("succeeded=%d insufficient=%d balance=%d; want 100, 50, 0 (lost updates or overdraft)", ok, poor, bal)
	}
	if err := Withdraw(ctx, db, 1, 1); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("withdraw from empty account: %v", err)
	}
}

func TestGoOffCall_WriteSkew(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	for trial := range 5 {
		shift := fmt.Sprint("night-", trial)
		db.Exec(ctx, `INSERT INTO on_call VALUES ($1,'alice',true), ($1,'bob',true), ($1,'carol',false)`, shift)
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i, doc := range []string{"alice", "bob"} {
			wg.Go(func() { errs[i] = GoOffCall(ctx, db, shift, doc) })
		}
		wg.Wait()
		var n int
		db.QueryRow(ctx, `SELECT count(*) FROM on_call WHERE shift_id=$1 AND on_call`, shift).Scan(&n)
		okCount := 0
		for _, err := range errs {
			if err == nil {
				okCount++
			} else if !errors.Is(err, ErrLastOnCall) {
				t.Fatalf("unexpected error (did you forget to retry serialization failures?): %v", err)
			}
		}
		if n != 1 || okCount != 1 {
			t.Fatalf("trial %d: %d doctors on call, %d requests succeeded; want exactly 1 and 1 (write skew)", trial, n, okCount)
		}
	}
	if err := GoOffCall(ctx, db, "night-0", "carol"); err != nil {
		t.Fatalf("carol is already off call; going off again should be fine while someone else is on: %v", err)
	}
}

func seedEvents(t *testing.T, db *pgxpool.Pool) {
	t.Helper()
	_, err := db.Exec(context.Background(), `
	INSERT INTO events (user_id, type, payload, created_at)
	SELECT (g % 2000) + 1,
	       CASE WHEN g % 100 = 0 THEN 'refund' WHEN g % 10 = 0 THEN 'purchase' ELSE 'view' END,
	       jsonb_build_object('sku', 'SKU-' || (g % 50000), 'qty', g % 5),
	       now() - (g || ' seconds')::interval
	FROM generate_series(1, 200000) g`)
	if err != nil {
		t.Fatal(err)
	}
}

type planNode struct {
	NodeType string     `json:"Node Type"`
	Plans    []planNode `json:"Plans"`
}

func nodeTypes(p planNode, acc *[]string) {
	*acc = append(*acc, p.NodeType)
	for _, c := range p.Plans {
		nodeTypes(c, acc)
	}
}

func TestIndexes(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	seedEvents(t, db)
	ddl, err := os.ReadFile("indexes.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, string(ddl)); err != nil {
		t.Fatalf("indexes.sql: %v", err)
	}
	db.Exec(ctx, `ANALYZE events`)
	queries := []struct {
		name, sql string
		noSort    bool
	}{
		{"latest events of a user", `SELECT id, type, created_at FROM events WHERE user_id = 42 ORDER BY created_at DESC LIMIT 20`, true},
		{"refunds in the last hour", `SELECT count(*) FROM events WHERE type = 'refund' AND created_at > now() - interval '1 hour'`, false},
		{"events for one sku", `SELECT id FROM events WHERE payload->>'sku' = 'SKU-777'`, false},
	}
	for _, q := range queries {
		var raw []byte
		if err := db.QueryRow(ctx, "EXPLAIN (FORMAT JSON) "+q.sql).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var plans []struct{ Plan planNode }
		json.Unmarshal(raw, &plans)
		var types []string
		nodeTypes(plans[0].Plan, &types)
		for _, nt := range types {
			if nt == "Seq Scan" || (q.noSort && (nt == "Sort" || nt == "Incremental Sort")) {
				t.Errorf("%s: plan uses %s: %v", q.name, nt, types)
			}
		}
	}
}

func TestKeysetPagination(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// 95 events of user 7, with timestamp TIES (every 3 share one) to force the id tie-breaker; noise for user 8
	for i := range 95 {
		db.Exec(ctx, `INSERT INTO events (user_id,type,payload,created_at) VALUES (7,'view','{}',$1), (8,'view','{}',$1)`, base.Add(time.Duration(i/3)*time.Minute))
	}
	var want []int64
	rows, _ := db.Query(ctx, `SELECT id FROM events WHERE user_id=7 ORDER BY created_at DESC, id DESC`)
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		want = append(want, id)
	}
	rows.Close()

	var got []int64
	cur := Cursor{}
	for page := 0; ; page++ {
		evs, next, err := ListUserEvents(ctx, db, 7, cur, 10)
		if err != nil {
			t.Fatal(err)
		}
		if page > 20 {
			t.Fatal("too many pages (cursor not advancing?)")
		}
		for _, e := range evs {
			if e.UserID != 7 {
				t.Fatalf("got an event of user %d", e.UserID)
			}
			got = append(got, e.ID)
		}
		if page == 1 { // new events arrive while the client is paging: they must not shift later pages
			db.Exec(ctx, `INSERT INTO events (user_id,type,payload,created_at) VALUES (7,'view','{}',$1)`, base.Add(time.Hour))
		}
		if next == (Cursor{}) {
			if len(evs) > 10 {
				t.Fatal("page larger than limit")
			}
			break
		}
		if len(evs) != 10 {
			t.Fatalf("page %d has %d rows but a next cursor", page, len(evs))
		}
		cur = next
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("paged ids differ from the full ordered query:\n got  %v\n want %v", got, want)
	}
}

func TestCreatePaymentIdempotent(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	ids := make([]int64, 30)
	created := make([]bool, 30)
	for i := range 30 {
		wg.Go(func() {
			var err error
			ids[i], created[i], err = CreatePayment(ctx, db, "order-123-attempt", 9, 49900)
			if err != nil {
				t.Errorf("CreatePayment: %v", err)
			}
		})
	}
	wg.Wait()
	n := 0
	for i := range ids {
		if created[i] {
			n++
		}
		if ids[i] == 0 || ids[i] != ids[0] {
			t.Fatalf("callers got different ids: %v", ids)
		}
	}
	var rows int
	db.QueryRow(ctx, `SELECT count(*) FROM payments`).Scan(&rows)
	if n != 1 || rows != 1 {
		t.Fatalf("created=true for %d callers, %d rows; want 1 and 1", n, rows)
	}
	id2, c2, err := CreatePayment(ctx, db, "another-key", 9, 100)
	if err != nil || !c2 || id2 == ids[0] {
		t.Fatalf("a new key should create a new payment: id=%d created=%v err=%v", id2, c2, err)
	}
}
