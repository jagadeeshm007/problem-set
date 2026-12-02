// Package pglab: Postgres concurrency, indexing and API patterns you defend in interviews.
// Tests start a throwaway postgres:17-alpine container (or use $PG_URL) and run schema.sql before each test.
package pglab

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrLastOnCall        = errors.New("at least one doctor must stay on call")
)

// betweenReadAndWrite is a test hook. If your implementation READS a value and later WRITES based on it,
// call betweenReadAndWrite() in between. The tests make it sleep so a race window is guaranteed to open.
// (An approach without a separate read never needs to call it.)
var betweenReadAndWrite = func() {}

// Task 1 — lost update. Subtract amount from accounts.balance_paise. Never let the balance go negative
// (return ErrInsufficientFunds and change nothing). Must be correct with 50 concurrent callers.
func Withdraw(ctx context.Context, db *pgxpool.Pool, accountID, amountPaise int64) error {
	// TODO: implement
	return nil
}

// Task 2 — write skew. Set on_call=false for (shiftID, doctor), but only if at least one OTHER doctor
// on that shift stays on call; otherwise ErrLastOnCall. Two doctors going off call at the same moment
// must not leave the shift empty. (Two valid fixes: lock the rows you read, or SERIALIZABLE + retry on 40001.)
func GoOffCall(ctx context.Context, db *pgxpool.Pool, shiftID, doctor string) error {
	// TODO: implement
	return nil
}

// Task 3 lives in indexes.sql.

type Event struct {
	ID        int64
	UserID    int64
	Type      string
	CreatedAt time.Time
}

// Cursor marks the last row of the previous page. The zero Cursor means "first page".
type Cursor struct {
	CreatedAt time.Time
	ID        int64
}

// Task 4 — keyset pagination. Return up to limit events of userID ordered by (created_at DESC, id DESC),
// strictly after cur. next is the cursor of the last returned row, or the zero Cursor when there are no more.
// No OFFSET: rows inserted while a client pages must not cause duplicates or skipped rows.
func ListUserEvents(ctx context.Context, db *pgxpool.Pool, userID int64, cur Cursor, limit int) (events []Event, next Cursor, err error) {
	// TODO: implement
	return nil, Cursor{}, nil
}

// Task 5 — idempotent create. Insert a payment for key. If the key already exists (including a concurrent
// insert racing with you), insert nothing and return the existing id with created=false.
func CreatePayment(ctx context.Context, db *pgxpool.Pool, key string, userID, amountPaise int64) (id int64, created bool, err error) {
	// TODO: implement
	return 0, false, nil
}
