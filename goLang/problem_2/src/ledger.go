// Package ledger is an in-memory, concurrency-safe bank ledger.
package ledger

import "errors"

// Sentinel errors. Callers check them with errors.Is.
var (
	ErrAccountNotFound = errors.New("account not found")
	ErrAccountExists   = errors.New("account already exists")
	ErrInvalidAmount   = errors.New("invalid amount")
	ErrSameAccount     = errors.New("cannot transfer to the same account")
)

// AccountID identifies an account.
type AccountID string

// Cents is money in the smallest unit. Never use float64 for money.
type Cents int64

// String formats c as dollars: 1234 -> "$12.34", -5 -> "-$0.05".
func (c Cents) String() string {
	// TODO: implement
	return ""
}

// InsufficientFundsError is returned when an account cannot cover a debit.
// Callers inspect it with errors.As.
type InsufficientFundsError struct {
	Account   AccountID
	Balance   Cents
	Requested Cents
}

func (e *InsufficientFundsError) Error() string {
	// TODO: implement — must contain the word "insufficient"
	return ""
}

// TxKind is the type of a transaction.
type TxKind int

const (
	Deposit TxKind = iota
	Withdrawal
	TransferIn
	TransferOut
)

// String returns "deposit", "withdrawal", "transfer_in", "transfer_out",
// or "TxKind(N)" for unknown values.
func (k TxKind) String() string {
	// TODO: implement
	return ""
}

// Transaction is one entry in an account's history.
type Transaction struct {
	Kind         TxKind
	Amount       Cents     // always positive
	Counterparty AccountID // set only for transfers
	Balance      Cents     // account balance after this transaction
}

// Ledger holds accounts. All methods are safe for concurrent use.
type Ledger struct {
	// TODO: your fields
}

// New returns an empty ledger.
func New() *Ledger {
	// TODO: implement
	return &Ledger{}
}

// Open creates an account. initial must be >= 0; if > 0 it is recorded as a Deposit.
func (l *Ledger) Open(id AccountID, initial Cents) error {
	// TODO: implement
	return nil
}

// Balance returns the current balance of id.
func (l *Ledger) Balance(id AccountID) (Cents, error) {
	// TODO: implement
	return 0, nil
}

// Deposit adds amt (> 0) to id.
func (l *Ledger) Deposit(id AccountID, amt Cents) error {
	// TODO: implement
	return nil
}

// Withdraw removes amt (> 0) from id. Balances may never go negative.
func (l *Ledger) Withdraw(id AccountID, amt Cents) error {
	// TODO: implement
	return nil
}

// Transfer moves amt from one account to another atomically:
// either both balances change or neither does.
func (l *Ledger) Transfer(from, to AccountID, amt Cents) error {
	// TODO: implement
	return nil
}

// History returns a copy of id's transactions, oldest first.
func (l *Ledger) History(id AccountID) ([]Transaction, error) {
	// TODO: implement
	return nil, nil
}
