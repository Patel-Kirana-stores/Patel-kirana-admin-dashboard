package ledger

import (
	"errors"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func mustNew(t testing.TB, d Draft) Entry {
	t.Helper()
	e, err := New(d)
	if err != nil {
		t.Fatalf("New(%+v): %v", d, err)
	}
	return e
}

func reversalDraft(n, original uint64) ReversalDraft {
	return ReversalDraft{
		ID:        entryID(n),
		Original:  entryID(original),
		Reason:    "wrong customer",
		CreatedAt: testutil.T0,
		CreatedBy: owner,
		Role:      auth.RoleOwner,
		DeviceID:  deviceA,
	}
}

func TestBook_AppendKeepsRunningBalance(t *testing.T) {
	t.Parallel()
	b := NewBook(storeA, custA)
	steps := []struct {
		d    Draft
		want money.Paise
	}{
		{draft(1, KindUdhaar, 11000), 11000},
		{draft(2, KindReceived, 10000), 1000},
		{draft(3, KindUdhaar, 2050), 3050},
	}
	for _, s := range steps {
		if err := b.Append(mustNew(t, s.d)); err != nil {
			t.Fatal(err)
		}
		if got := b.Balance(); got != s.want {
			t.Fatalf("after %s: Balance() = %d, want %d", s.d.ID, got, s.want)
		}
		if got := Balance(b.Entries()); got != b.Balance() {
			t.Fatalf("running balance %d != sum %d", b.Balance(), got)
		}
	}
}

func TestBook_AppendRejects(t *testing.T) {
	t.Parallel()
	first := mustNew(t, draft(1, KindUdhaar, 11000))
	otherStore := first
	otherStore.ID, otherStore.StoreID = entryID(2), storeB
	otherCustomer := first
	otherCustomer.ID, otherCustomer.CustomerID = entryID(3), custB
	invalid := first
	invalid.ID, invalid.Amount = entryID(4), 0
	orphanReversal := Entry{
		ID: entryID(5), StoreID: storeA, CustomerID: custA, Kind: KindReversal,
		Direction: Decrease, Amount: 11000, ReversesEntryID: entryID(99),
		Note: "x", CreatedAt: testutil.T0, CreatedBy: owner, DeviceID: deviceA,
	}
	wrongAmount := orphanReversal
	wrongAmount.ReversesEntryID, wrongAmount.Amount = first.ID, 10000
	sameDirection := orphanReversal
	sameDirection.ReversesEntryID, sameDirection.Direction = first.ID, Increase

	tests := []struct {
		name string
		e    Entry
		err  error
	}{
		{"duplicate id", first, ErrDuplicateID},
		{"another store", otherStore, ErrWrongBook},
		{"another customer", otherCustomer, ErrWrongBook},
		{"invalid entry", invalid, ErrAmountInvalid},
		{"reversal of unknown entry", orphanReversal, ErrNotFound},
		{"reversal with different amount", wrongAmount, ErrReversalMismatch},
		{"reversal with same direction", sameDirection, ErrReversalMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := NewBook(storeA, custA)
			if err := b.Append(first); err != nil {
				t.Fatal(err)
			}
			if err := b.Append(tt.e); !errors.Is(err, tt.err) {
				t.Fatalf("Append() = %v, want %v", err, tt.err)
			}
			if got := b.Balance(); got != 11000 || len(b.Entries()) != 1 {
				t.Fatalf("rejected entry changed the book: balance %d, %d entries", got, len(b.Entries()))
			}
		})
	}
}

func TestReverse_RestoresBalanceExactly(t *testing.T) {
	t.Parallel()
	b := NewBook(storeA, custA)
	for _, d := range []Draft{draft(1, KindUdhaar, 11000), draft(2, KindReceived, 3000)} {
		if err := b.Append(mustNew(t, d)); err != nil {
			t.Fatal(err)
		}
	}
	r, err := b.Reverse(reversalDraft(3, 1))
	if err != nil {
		t.Fatal(err)
	}
	if b.Balance() != -3000 {
		t.Fatalf("Balance() = %d, want -3000", b.Balance())
	}
	if r.Kind != KindReversal || r.Direction != Decrease || r.Amount != 11000 ||
		r.ReversesEntryID != entryID(1) || r.Note != "wrong customer" {
		t.Fatalf("unexpected reversal %+v", r)
	}
	if by, ok := b.ReversedBy(entryID(1)); !ok || by != r.ID {
		t.Fatalf("ReversedBy = %s, %v", by, ok)
	}
	if _, ok := b.ReversedBy(entryID(2)); ok {
		t.Fatal("entry 2 should not be reversed")
	}
}

func TestReverse_RejectsSecondReversalOfSameEntry(t *testing.T) {
	t.Parallel()
	b := NewBook(storeA, custA)
	if err := b.Append(mustNew(t, draft(1, KindUdhaar, 11000))); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Reverse(reversalDraft(2, 1)); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Reverse(reversalDraft(3, 1)); !errors.Is(err, ErrAlreadyReversed) {
		t.Fatalf("second Reverse() = %v, want ErrAlreadyReversed", err)
	}
	if b.Balance() != 0 {
		t.Fatalf("Balance() = %d, want 0", b.Balance())
	}
}

func TestReverse_Rejects(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		mutate func(*ReversalDraft)
		err    error
	}{
		{"helper", func(d *ReversalDraft) { d.Role = auth.RoleHelper }, auth.ErrForbidden},
		{"no role", func(d *ReversalDraft) { d.Role = "" }, auth.ErrForbidden},
		{"blank reason", func(d *ReversalDraft) { d.Reason = " \t " }, ErrReasonRequired},
		{"unknown entry", func(d *ReversalDraft) { d.Original = entryID(42) }, ErrNotFound},
		{"reversing a reversal", func(d *ReversalDraft) { d.Original = entryID(2) }, ErrReverseReversal},
		{"reused id", func(d *ReversalDraft) { d.ID, d.Original = entryID(1), entryID(3) }, ErrDuplicateID},
		{"missing device", func(d *ReversalDraft) { d.Original, d.DeviceID = entryID(3), ids.DeviceID{} }, ErrMissingID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := NewBook(storeA, custA)
			for _, d := range []Draft{draft(1, KindUdhaar, 11000)} {
				if err := b.Append(mustNew(t, d)); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := b.Reverse(reversalDraft(2, 1)); err != nil {
				t.Fatal(err)
			}
			if err := b.Append(mustNew(t, draft(3, KindUdhaar, 500))); err != nil {
				t.Fatal(err)
			}
			d := reversalDraft(10, 3)
			tt.mutate(&d)
			if _, err := b.Reverse(d); !errors.Is(err, tt.err) {
				t.Fatalf("Reverse() = %v, want %v", err, tt.err)
			}
			if b.Balance() != 500 {
				t.Fatalf("rejected reversal changed the balance to %d", b.Balance())
			}
		})
	}
}

func TestLoad(t *testing.T) {
	t.Parallel()
	src := NewBook(storeA, custA)
	if err := src.Append(mustNew(t, draft(1, KindUdhaar, 11000))); err != nil {
		t.Fatal(err)
	}
	if _, err := src.Reverse(reversalDraft(2, 1)); err != nil {
		t.Fatal(err)
	}
	got, err := Load(storeA, custA, src.Entries())
	if err != nil {
		t.Fatal(err)
	}
	if got.Balance() != src.Balance() || len(got.Entries()) != 2 {
		t.Fatalf("loaded book differs: %d vs %d", got.Balance(), src.Balance())
	}

	// A reversal stored before its target is history out of order.
	entries := src.Entries()
	if _, err := Load(storeA, custA, []Entry{entries[1], entries[0]}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Load(out of order) = %v, want ErrNotFound", err)
	}
}

func TestEntries_ReturnsACopy(t *testing.T) {
	t.Parallel()
	b := NewBook(storeA, custA)
	if err := b.Append(mustNew(t, draft(1, KindUdhaar, 11000))); err != nil {
		t.Fatal(err)
	}
	es := b.Entries()
	es[0].Amount = 1
	if b.Entries()[0].Amount != 11000 {
		t.Fatal("Entries() exposed internal state")
	}
}
