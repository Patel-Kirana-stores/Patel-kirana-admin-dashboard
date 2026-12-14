package ledger

import (
	"errors"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func undoDraft(n, original uint64, by ids.PersonID, after time.Duration) ReversalDraft {
	d := reversalDraft(n, original)
	d.CreatedBy, d.Role, d.Undo = by, auth.RoleHelper, true
	d.CreatedAt = testutil.T0.Add(after)
	return d
}

func TestUndo_MakerWithinWindowNeedsNoOwnerRole(t *testing.T) {
	t.Parallel()
	b := NewBook(storeA, custA)
	if err := b.Append(mustNew(t, draft(1, KindUdhaar, 11000))); err != nil {
		t.Fatal(err)
	}
	maker := draft(1, KindUdhaar, 11000).CreatedBy
	r, err := b.Reverse(undoDraft(2, 1, maker, UndoWindow))
	if err != nil {
		t.Fatal(err)
	}
	if r.Kind != KindReversal || b.Balance() != 0 {
		t.Fatalf("undo = %+v, balance %d", r, b.Balance())
	}
}

func TestUndo_Rejects(t *testing.T) {
	t.Parallel()
	maker := draft(1, KindUdhaar, 11000).CreatedBy
	for name, tt := range map[string]struct {
		d    ReversalDraft
		want error
	}{
		"after the window":   {undoDraft(2, 1, maker, UndoWindow+time.Second), ErrUndoExpired},
		"before the entry":   {undoDraft(2, 1, maker, -time.Second), ErrUndoExpired},
		"someone else":       {undoDraft(2, 1, testutil.ID[ids.PersonID](77), time.Second), ErrUndoNotYours},
		"missing entry":      {undoDraft(2, 9, maker, time.Second), ErrNotFound},
		"reason still asked": {func() ReversalDraft { d := undoDraft(2, 1, maker, 0); d.Reason = " "; return d }(), ErrReasonRequired},
	} {
		b := NewBook(storeA, custA)
		if err := b.Append(mustNew(t, draft(1, KindUdhaar, 11000))); err != nil {
			t.Fatal(err)
		}
		if _, err := b.Reverse(tt.d); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", name, err, tt.want)
		}
	}
}

func TestHasOpening_UntilReversed(t *testing.T) {
	t.Parallel()
	b := NewBook(storeA, custA)
	if b.HasOpening() {
		t.Fatal("empty book has an opening")
	}
	od := draft(1, KindOpening, 50000)
	od.Direction = Increase
	if err := b.Append(mustNew(t, od)); err != nil {
		t.Fatal(err)
	}
	if !b.HasOpening() {
		t.Fatal("opening not seen")
	}
	if _, err := b.Reverse(reversalDraft(2, 1)); err != nil {
		t.Fatal(err)
	}
	if b.HasOpening() {
		t.Fatal("reversed opening still counts")
	}
	if e, ok := b.Entry(entryID(1)); !ok || e.Kind != KindOpening {
		t.Fatalf("Entry = %+v %v", e, ok)
	}
	if _, ok := b.Entry(entryID(9)); ok {
		t.Fatal("found a missing entry")
	}
}
