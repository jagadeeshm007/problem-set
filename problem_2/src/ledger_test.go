package ledger

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func mustOpen(t *testing.T, l *Ledger, id AccountID, amt Cents) {
	t.Helper()
	if err := l.Open(id, amt); err != nil {
		t.Fatalf("Open(%q, %d): %v", id, amt, err)
	}
}

func wantBalance(t *testing.T, l *Ledger, id AccountID, want Cents) {
	t.Helper()
	got, err := l.Balance(id)
	if err != nil {
		t.Fatalf("Balance(%q): %v", id, err)
	}
	if got != want {
		t.Errorf("Balance(%q) = %d, want %d", id, got, want)
	}
}

func TestCentsString(t *testing.T) {
	tests := map[Cents]string{
		0:      "$0.00",
		5:      "$0.05",
		99:     "$0.99",
		1234:   "$12.34",
		100000: "$1000.00",
		-5:     "-$0.05",
		-1234:  "-$12.34",
	}
	for in, want := range tests {
		if got := in.String(); got != want {
			t.Errorf("Cents(%d).String() = %q, want %q", in, got, want)
		}
	}
}

func TestTxKindString(t *testing.T) {
	tests := map[TxKind]string{
		Deposit: "deposit", Withdrawal: "withdrawal",
		TransferIn: "transfer_in", TransferOut: "transfer_out",
		TxKind(9): "TxKind(9)",
	}
	for in, want := range tests {
		if got := in.String(); got != want {
			t.Errorf("TxKind(%d).String() = %q, want %q", int(in), got, want)
		}
	}
}

func TestOpen(t *testing.T) {
	l := New()
	mustOpen(t, l, "alice", 100)
	wantBalance(t, l, "alice", 100)

	if err := l.Open("alice", 0); !errors.Is(err, ErrAccountExists) {
		t.Errorf("duplicate Open err = %v, want ErrAccountExists", err)
	}
	if err := l.Open("bob", -1); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("negative Open err = %v, want ErrInvalidAmount", err)
	}
	if err := l.Open("zero", 0); err != nil {
		t.Errorf("Open with 0 should work, got %v", err)
	}
}

func TestUnknownAccountErrorsMentionID(t *testing.T) {
	l := New()
	_, err := l.Balance("ghost")
	if !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("err = %v, want ErrAccountNotFound", err)
	}
	if !strings.Contains(err.Error(), "ghost") {
		t.Errorf("error %q should mention the account id (wrap it with %%w)", err)
	}
	for name, err := range map[string]error{
		"Deposit":  l.Deposit("ghost", 1),
		"Withdraw": l.Withdraw("ghost", 1),
	} {
		if !errors.Is(err, ErrAccountNotFound) {
			t.Errorf("%s err = %v, want ErrAccountNotFound", name, err)
		}
	}
	if _, err := l.History("ghost"); !errors.Is(err, ErrAccountNotFound) {
		t.Errorf("History err = %v, want ErrAccountNotFound", err)
	}
}

func TestDepositWithdraw(t *testing.T) {
	l := New()
	mustOpen(t, l, "a", 0)
	if err := l.Deposit("a", 500); err != nil {
		t.Fatal(err)
	}
	if err := l.Withdraw("a", 200); err != nil {
		t.Fatal(err)
	}
	wantBalance(t, l, "a", 300)

	for _, bad := range []Cents{0, -10} {
		if err := l.Deposit("a", bad); !errors.Is(err, ErrInvalidAmount) {
			t.Errorf("Deposit(%d) err = %v, want ErrInvalidAmount", bad, err)
		}
		if err := l.Withdraw("a", bad); !errors.Is(err, ErrInvalidAmount) {
			t.Errorf("Withdraw(%d) err = %v, want ErrInvalidAmount", bad, err)
		}
	}
	wantBalance(t, l, "a", 300)
}

func TestWithdrawInsufficientFunds(t *testing.T) {
	l := New()
	mustOpen(t, l, "a", 100)
	err := l.Withdraw("a", 150)

	var ife *InsufficientFundsError
	if !errors.As(err, &ife) {
		t.Fatalf("err = %v (%T), want *InsufficientFundsError", err, err)
	}
	want := InsufficientFundsError{Account: "a", Balance: 100, Requested: 150}
	if *ife != want {
		t.Errorf("error fields = %+v, want %+v", *ife, want)
	}
	if !strings.Contains(strings.ToLower(err.Error()), "insufficient") {
		t.Errorf("message %q should contain 'insufficient'", err)
	}
	wantBalance(t, l, "a", 100)
}

func TestTransfer(t *testing.T) {
	l := New()
	mustOpen(t, l, "a", 1000)
	mustOpen(t, l, "b", 0)

	if err := l.Transfer("a", "b", 300); err != nil {
		t.Fatal(err)
	}
	wantBalance(t, l, "a", 700)
	wantBalance(t, l, "b", 300)

	t.Run("insufficient leaves both unchanged", func(t *testing.T) {
		var ife *InsufficientFundsError
		if err := l.Transfer("b", "a", 301); !errors.As(err, &ife) {
			t.Fatalf("err = %v, want *InsufficientFundsError", err)
		}
		wantBalance(t, l, "a", 700)
		wantBalance(t, l, "b", 300)
	})
	t.Run("unknown destination leaves source unchanged", func(t *testing.T) {
		if err := l.Transfer("a", "nobody", 100); !errors.Is(err, ErrAccountNotFound) {
			t.Fatalf("err = %v, want ErrAccountNotFound", err)
		}
		wantBalance(t, l, "a", 700)
	})
	t.Run("same account", func(t *testing.T) {
		if err := l.Transfer("a", "a", 1); !errors.Is(err, ErrSameAccount) {
			t.Fatalf("err = %v, want ErrSameAccount", err)
		}
	})
	t.Run("invalid amount", func(t *testing.T) {
		if err := l.Transfer("a", "b", 0); !errors.Is(err, ErrInvalidAmount) {
			t.Fatalf("err = %v, want ErrInvalidAmount", err)
		}
	})
}

func TestHistory(t *testing.T) {
	l := New()
	mustOpen(t, l, "a", 100)
	mustOpen(t, l, "b", 0)
	_ = l.Deposit("a", 50)
	_ = l.Withdraw("a", 500) // fails: must NOT be recorded
	_ = l.Withdraw("a", 30)
	_ = l.Transfer("a", "b", 20)

	got, err := l.History("a")
	if err != nil {
		t.Fatal(err)
	}
	want := []Transaction{
		{Kind: Deposit, Amount: 100, Balance: 100},
		{Kind: Deposit, Amount: 50, Balance: 150},
		{Kind: Withdrawal, Amount: 30, Balance: 120},
		{Kind: TransferOut, Amount: 20, Counterparty: "b", Balance: 100},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("History(a) =\n%+v\nwant\n%+v", got, want)
	}

	gotB, _ := l.History("b")
	wantB := []Transaction{{Kind: TransferIn, Amount: 20, Counterparty: "a", Balance: 20}}
	if !reflect.DeepEqual(gotB, wantB) {
		t.Errorf("History(b) = %+v, want %+v", gotB, wantB)
	}

	t.Run("returns a copy", func(t *testing.T) {
		got[0].Amount = 999_999
		again, _ := l.History("a")
		if again[0].Amount != 100 {
			t.Error("mutating the returned slice changed the ledger's internal history")
		}
	})
}

// Run with -race (make test does). Money must be conserved under concurrency.
func TestConcurrentTransfersConserveMoney(t *testing.T) {
	l := New()
	ids := []AccountID{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
	for _, id := range ids {
		mustOpen(t, l, id, 1000)
	}

	var wg sync.WaitGroup
	for g := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewPCG(uint64(g), 42))
			for range 200 {
				from, to := ids[rng.IntN(len(ids))], ids[rng.IntN(len(ids))]
				_ = l.Transfer(from, to, Cents(rng.IntN(300)+1)) // errors are expected
				_, _ = l.Balance(from)
			}
		}()
	}
	wg.Wait()

	var total Cents
	for _, id := range ids {
		b, err := l.Balance(id)
		if err != nil {
			t.Fatal(err)
		}
		if b < 0 {
			t.Errorf("account %s went negative: %d", id, b)
		}
		total += b
	}
	if total != 10_000 {
		t.Errorf("total money = %d, want 10000 (money was created or destroyed)", total)
	}
}
