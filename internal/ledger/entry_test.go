package ledger

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

var (
	storeA    = testutil.ID[ids.StoreID](1)
	storeB    = testutil.ID[ids.StoreID](2)
	custA     = testutil.ID[ids.CustomerID](1)
	custB     = testutil.ID[ids.CustomerID](2)
	owner     = testutil.ID[ids.PersonID](1)
	deviceA   = testutil.ID[ids.DeviceID](1)
	istOffset = time.FixedZone("IST", 5*3600+1800)
)

func entryID(n uint64) ids.EntryID { return testutil.ID[ids.EntryID](n) }

func draft(n uint64, k Kind, amount money.Paise) Draft {
	return Draft{
		ID:         entryID(n),
		StoreID:    storeA,
		CustomerID: custA,
		Kind:       k,
		Amount:     amount,
		CreatedAt:  testutil.T0,
		CreatedBy:  owner,
		DeviceID:   deviceA,
	}
}

func TestKind_Valid(t *testing.T) {
	t.Parallel()
	for _, k := range []Kind{KindUdhaar, KindReceived, KindOpening, KindReversal} {
		if !k.Valid() {
			t.Errorf("%q should be valid", k)
		}
	}
	for _, k := range []Kind{"", "Udhaar", "credit", "udhaar "} {
		if k.Valid() {
			t.Errorf("%q should be invalid", k)
		}
	}
}

func TestDirection_Valid(t *testing.T) {
	t.Parallel()
	for d, want := range map[Direction]bool{1: true, -1: true, 0: false, 2: false, -2: false} {
		if got := d.Valid(); got != want {
			t.Errorf("Direction(%d).Valid() = %v, want %v", d, got, want)
		}
	}
}

func TestNew(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		mutate  func(*Draft)
		wantDir Direction
		err     error
	}{
		{"udhaar increases", func(*Draft) {}, Increase, nil},
		{"received decreases", func(d *Draft) { d.Kind = KindReceived }, Decrease, nil},
		{"udhaar ignores requested direction", func(d *Draft) { d.Direction = Decrease }, Increase, nil},
		{"opening owed", func(d *Draft) { d.Kind, d.Direction = KindOpening, Increase }, Increase, nil},
		{"opening advance", func(d *Draft) { d.Kind, d.Direction = KindOpening, Decrease }, Decrease, nil},
		{"opening needs direction", func(d *Draft) { d.Kind = KindOpening }, 0, ErrDirectionInvalid},
		{"reversal refused", func(d *Draft) { d.Kind = KindReversal }, 0, ErrUseReverse},
		{"unknown kind", func(d *Draft) { d.Kind = "gift" }, 0, ErrKindInvalid},
		{"zero amount", func(d *Draft) { d.Amount = 0 }, 0, ErrAmountInvalid},
		{"negative amount", func(d *Draft) { d.Amount = -100 }, 0, ErrAmountInvalid},
		{"amount at limit", func(d *Draft) { d.Amount = money.MaxEntry }, Increase, nil},
		{"amount above limit", func(d *Draft) { d.Amount = money.MaxEntry + 1 }, 0, ErrAmountInvalid},
		{"missing entry id", func(d *Draft) { d.ID = ids.EntryID{} }, 0, ErrMissingID},
		{"missing store", func(d *Draft) { d.StoreID = ids.StoreID{} }, 0, ErrMissingID},
		{"missing customer", func(d *Draft) { d.CustomerID = ids.CustomerID{} }, 0, ErrMissingID},
		{"missing person", func(d *Draft) { d.CreatedBy = ids.PersonID{} }, 0, ErrMissingID},
		{"missing device", func(d *Draft) { d.DeviceID = ids.DeviceID{} }, 0, ErrMissingID},
		{"missing time", func(d *Draft) { d.CreatedAt = time.Time{} }, 0, ErrTimeMissing},
		{"note at limit", func(d *Draft) { d.Note = strings.Repeat("न", MaxNoteRunes) }, Increase, nil},
		{"note too long", func(d *Draft) { d.Note = strings.Repeat("a", MaxNoteRunes+1) }, 0, ErrNoteTooLong},
		{"note not utf8", func(d *Draft) { d.Note = "bad \xff" }, 0, ErrNoteInvalid},
		{"note with NUL", func(d *Draft) { d.Note = "a\x00b" }, 0, ErrNoteInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := draft(1, KindUdhaar, 11000)
			tt.mutate(&d)
			e, err := New(d)
			if !errors.Is(err, tt.err) {
				t.Fatalf("New() error = %v, want %v", err, tt.err)
			}
			if err != nil {
				return
			}
			if e.Direction != tt.wantDir {
				t.Fatalf("Direction = %d, want %d", e.Direction, tt.wantDir)
			}
			if err := e.Validate(); err != nil {
				t.Fatalf("entry from New fails Validate: %v", err)
			}
		})
	}
}

func TestNew_NormalisesTimeToUTCAndTrimsNote(t *testing.T) {
	t.Parallel()
	d := draft(1, KindUdhaar, 11000)
	d.CreatedAt = time.Date(2026, 12, 11, 10, 42, 0, 0, istOffset)
	d.Note = "  Ramesh, 2 kg atta  "
	e, err := New(d)
	if err != nil {
		t.Fatal(err)
	}
	if e.CreatedAt.Location() != time.UTC || !e.CreatedAt.Equal(testutil.T0) {
		t.Fatalf("CreatedAt = %v, want %v in UTC", e.CreatedAt, testutil.T0)
	}
	if e.Note != "Ramesh, 2 kg atta" {
		t.Fatalf("Note = %q", e.Note)
	}
}

func TestEntry_Validate(t *testing.T) {
	t.Parallel()
	base, err := New(draft(1, KindUdhaar, 11000))
	if err != nil {
		t.Fatal(err)
	}
	reversal := base
	reversal.ID, reversal.Kind, reversal.Direction = entryID(2), KindReversal, Decrease
	reversal.ReversesEntryID, reversal.Note = base.ID, "typed wrong amount"

	tests := []struct {
		name   string
		from   Entry
		mutate func(*Entry)
		err    error
	}{
		{"valid udhaar", base, func(*Entry) {}, nil},
		{"valid reversal", reversal, func(*Entry) {}, nil},
		{"unknown kind", base, func(e *Entry) { e.Kind = "x" }, ErrKindInvalid},
		{"udhaar with wrong direction", base, func(e *Entry) { e.Direction = Decrease }, ErrDirectionInvalid},
		{"opening with zero direction", base, func(e *Entry) { e.Kind, e.Direction = KindOpening, 0 }, ErrDirectionInvalid},
		{"udhaar pointing at an entry", base, func(e *Entry) { e.ReversesEntryID = entryID(9) }, ErrReversalReference},
		{"reversal without target", reversal, func(e *Entry) { e.ReversesEntryID = ids.EntryID{} }, ErrReversalMismatch},
		{"reversal without direction", reversal, func(e *Entry) { e.Direction = 0 }, ErrReversalMismatch},
		{"reversal without reason", reversal, func(e *Entry) { e.Note = "  " }, ErrReasonRequired},
		{"reversal zero amount", reversal, func(e *Entry) { e.Amount = 0 }, ErrAmountInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := tt.from
			tt.mutate(&e)
			if err := e.Validate(); !errors.Is(err, tt.err) {
				t.Fatalf("Validate() = %v, want %v", err, tt.err)
			}
		})
	}
}

func TestBalance(t *testing.T) {
	t.Parallel()
	mk := func(n uint64, k Kind, dir Direction, amt money.Paise) Entry {
		d := draft(n, k, amt)
		d.Direction = dir
		e, err := New(d)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	tests := []struct {
		name    string
		entries []Entry
		want    money.Paise
	}{
		{"empty", nil, 0},
		{"one udhaar", []Entry{mk(1, KindUdhaar, 0, 11000)}, 11000},
		{"udhaar then part payment", []Entry{mk(1, KindUdhaar, 0, 11000), mk(2, KindReceived, 0, 10000)}, 1000},
		{"advance", []Entry{mk(1, KindReceived, 0, 5000)}, -5000},
		{"opening owed plus udhaar", []Entry{mk(1, KindOpening, Increase, 124000), mk(2, KindUdhaar, 0, 50)}, 124050},
		{"opening advance", []Entry{mk(1, KindOpening, Decrease, 2000)}, -2000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := Balance(tt.entries); got != tt.want {
				t.Fatalf("Balance() = %d, want %d", got, tt.want)
			}
		})
	}
}
