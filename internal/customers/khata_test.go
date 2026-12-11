package customers

import (
	"errors"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func TestOpen_RejectsIncompleteConfigAndStorageErrors(t *testing.T) {
	t.Parallel()
	if _, err := Open(bg, &memStore{}, Config{}); err == nil {
		t.Fatal("empty config")
	}
	cfg := Config{Store: storeA, Device: testutil.ID[ids.DeviceID](1), Now: time.Now, NewID: ids.New[[16]byte]}
	if _, err := Open(bg, &memStore{err: errDisk}, cfg); !errors.Is(err, errDisk) {
		t.Fatalf("err = %v", err)
	}
}

func TestOpen_RebuildsBalancesFromEntries(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a := f.add(t, "Ramesh", "")
	b := f.add(t, "Sunita", "")
	f.entry(t, a.ID, ledger.KindUdhaar, "110")
	f.entry(t, a.ID, ledger.KindReceived, "10")
	f.entry(t, b.ID, ledger.KindReceived, "50")
	// A fresh start reads only the store: the cached sums must match.
	g := openOn(t, f.store)
	for _, c := range []struct {
		id   ids.CustomerID
		want money.Paise
	}{{a.ID, rupees(100)}, {b.ID, rupees(-50)}} {
		r, ok := g.k.Get(c.id)
		if !ok || r.Balance != c.want || r.Entries == 0 {
			t.Fatalf("balance %v = %+v", c.id, r)
		}
		var sum money.Paise
		recs, _ := f.store.Entries(bg, storeA, c.id)
		for _, e := range recs {
			sum += e.Signed()
		}
		if sum != r.Balance {
			t.Fatalf("cached %d != sum %d", r.Balance, sum)
		}
	}
}

func TestSummary_OwingSinceFollowsTheBalance(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.add(t, "Ramesh", "")
	f.entry(t, c.ID, ledger.KindUdhaar, "100")
	start := *f.now
	*f.now = f.now.Add(48 * time.Hour)
	s := f.entry(t, c.ID, ledger.KindUdhaar, "50")
	if !s.Row.OwingSince.Equal(start) {
		t.Fatalf("more credit moved OwingSince to %v", s.Row.OwingSince)
	}
	s = f.entry(t, c.ID, ledger.KindReceived, "150")
	if !s.Row.OwingSince.IsZero() || s.Row.Balance != 0 {
		t.Fatalf("settled: %+v", s.Row.Summary)
	}
	*f.now = f.now.Add(time.Hour)
	s = f.entry(t, c.ID, ledger.KindUdhaar, "20")
	if !s.Row.OwingSince.Equal(*f.now) || !s.Row.LastEntryAt.Equal(*f.now) || s.Row.Entries != 4 {
		t.Fatalf("owing again: %+v", s.Row.Summary)
	}
}

func TestAdd_Rules(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.add(t, "Ramesh", "98765 43210")
	_, err := f.k.Add(bg, helper, Input{Name: "Ramesh 2", Phone: "+919876543210"})
	var fe field.Errors
	if !errors.As(err, &fe) || !errors.Is(fe[0].Err, ErrPhoneTaken) {
		t.Fatalf("duplicate phone: %v", err)
	}
	if _, err := f.k.Add(bg, helper, Input{Name: "Mohan", CreditLimit: "500"}); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("helper setting a limit: %v", err)
	}
	r, err := f.k.Add(bg, helper, Input{Name: "Mohan"})
	if err != nil || !r.Active || r.ID.IsZero() {
		t.Fatalf("helper adding: %+v %v", r, err)
	}
	if _, err := f.k.Add(bg, owner, Input{}); err == nil {
		t.Fatal("empty name")
	}
	c := f.store.changes[len(f.store.changes)-1]
	if c.By != helper.Person || c.Op.IsZero() || c.Device.IsZero() {
		t.Fatalf("change = %+v", c)
	}
	f.store.err = errDisk
	if _, err := f.k.Add(bg, owner, Input{Name: "X"}); !errors.Is(err, errDisk) {
		t.Fatalf("storage: %v", err)
	}
	if _, ok := f.k.Get(ids.CustomerID{}); ok {
		t.Fatal("zero ID found")
	}
}

func TestUpdate_OwnerOnlyAndPhoneUnique(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a := f.add(t, "Ramesh", "9876543210")
	b := f.add(t, "Sunita", "")
	if _, err := f.k.Update(bg, helper, b.ID, Input{Name: "S"}); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("helper: %v", err)
	}
	if _, err := f.k.Update(bg, owner, b.ID, Input{Name: "Sunita", Phone: "9876543210"}); err == nil {
		t.Fatal("took Ramesh's phone")
	}
	r, err := f.k.Update(bg, owner, a.ID, Input{Name: "Ramesh Patil", Phone: "9876543210", Note: "Gali 3", CreditLimit: "2000"})
	if err != nil || r.Name != "Ramesh Patil" || r.CreditLimit != rupees(2000) || !r.UpdatedAt.Equal(*f.now) {
		t.Fatalf("Update = %+v %v", r, err)
	}
	if _, err := f.k.Update(bg, owner, ids.CustomerID{9}, Input{Name: "x"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err := f.k.Update(bg, owner, a.ID, Input{}); err == nil {
		t.Fatal("blank name")
	}
}

func TestSetActive_OnlyWhenSettled(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.add(t, "Ramesh", "9876543210")
	f.entry(t, c.ID, ledger.KindUdhaar, "100")
	if _, err := f.k.SetActive(bg, owner, c.ID, false); !errors.Is(err, ErrHasBalance) {
		t.Fatalf("owing: %v", err)
	}
	f.entry(t, c.ID, ledger.KindReceived, "150")
	if _, err := f.k.SetActive(bg, owner, c.ID, false); !errors.Is(err, ErrHasBalance) {
		t.Fatalf("advance: %v", err)
	}
	f.entry(t, c.ID, ledger.KindUdhaar, "50")
	if _, err := f.k.SetActive(bg, helper, c.ID, false); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("helper: %v", err)
	}
	r, err := f.k.SetActive(bg, owner, c.ID, false)
	if err != nil || r.Active {
		t.Fatalf("remove: %+v %v", r, err)
	}
	if _, err := f.k.AddEntry(bg, owner, EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: "1"}); !errors.Is(err, ErrInactive) {
		t.Fatalf("entry for removed: %v", err)
	}
	// Someone else may use the phone now, which blocks bringing Ramesh back.
	other := f.add(t, "New Ramesh", "9876543210")
	if _, err := f.k.SetActive(bg, owner, c.ID, true); err == nil {
		t.Fatal("restored over a taken phone")
	}
	if _, err := f.k.Update(bg, owner, other.ID, Input{Name: "New Ramesh"}); err != nil {
		t.Fatal(err)
	}
	if r, err := f.k.SetActive(bg, owner, c.ID, true); err != nil || !r.Active {
		t.Fatalf("restore: %v", err)
	}
	if r, err := f.k.SetActive(bg, owner, c.ID, true); err != nil || !r.Active {
		t.Fatalf("no-op: %v", err)
	}
	if _, err := f.k.SetActive(bg, owner, ids.CustomerID{9}, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestAddEntry_Validation(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.add(t, "Ramesh", "")
	for name, tt := range map[string]struct {
		in   EntryInput
		want error
	}{
		"opening via quick entry": {EntryInput{Customer: c.ID, Kind: ledger.KindOpening, Amount: "10"}, ErrKindInvalid},
		"empty amount":            {EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: " "}, field.ErrRequired},
		"zero":                    {EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: "0"}, ErrAmountZero},
		"three decimals":          {EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: "1.005"}, money.ErrTooManyDecimals},
		"above limit":             {EntryInput{Customer: c.ID, Kind: ledger.KindReceived, Amount: "1000001"}, money.ErrAboveEntryLimit},
		"unknown customer":        {EntryInput{Customer: ids.CustomerID{9}, Kind: ledger.KindUdhaar, Amount: "1"}, ErrNotFound},
	} {
		if _, err := f.k.AddEntry(bg, owner, tt.in); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", name, err, tt.want)
		}
	}
	if len(f.store.entries) != 0 {
		t.Fatal("a rejected entry was saved")
	}
	s, err := f.k.AddEntry(bg, helper, EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: "₹ 110.50", Note: " atta "})
	if err != nil || s.Entry.Amount != money.Paise(11050) || s.Entry.Note != "atta" || s.Entry.CreatedBy != helper.Person || s.Row.Balance != 11050 {
		t.Fatalf("AddEntry = %+v %v", s, err)
	}
	f.store.err = errDisk
	if _, err := f.k.AddEntry(bg, owner, EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: "1"}); !errors.Is(err, errDisk) {
		t.Fatalf("storage: %v", err)
	}
	if r, _ := f.k.Get(c.ID); r.Balance != 11050 {
		t.Fatalf("failed write changed the cached balance to %d", r.Balance)
	}
}

func TestOpening_OncePerCustomerOwnerOnly(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.add(t, "Ramesh", "")
	if _, err := f.k.AddOpening(bg, helper, c.ID, ledger.Increase, "500", ""); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("helper: %v", err)
	}
	if _, err := f.k.AddOpening(bg, owner, c.ID, ledger.Increase, "x", ""); err == nil {
		t.Fatal("bad amount")
	}
	s, err := f.k.AddOpening(bg, owner, c.ID, ledger.Increase, "1240", "from paper book")
	if err != nil || s.Entry.Kind != ledger.KindOpening || s.Row.Balance != rupees(1240) {
		t.Fatalf("opening = %+v %v", s, err)
	}
	if _, err := f.k.AddOpening(bg, owner, c.ID, ledger.Decrease, "10", ""); !errors.Is(err, ledger.ErrOpeningExists) {
		t.Fatalf("second opening: %v", err)
	}
	if _, err := f.k.Reverse(bg, owner, c.ID, s.Entry.ID, "typed the wrong page"); err != nil {
		t.Fatal(err)
	}
	s2, err := f.k.AddOpening(bg, owner, c.ID, ledger.Decrease, "200", "advance")
	if err != nil || s2.Row.Balance != rupees(-200) {
		t.Fatalf("opening after reversal = %+v %v", s2, err)
	}
}

func TestReverse_NeedsOwnerAndReasonAndAudits(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.add(t, "Ramesh", "")
	e := f.entry(t, c.ID, ledger.KindUdhaar, "110")
	if _, err := f.k.Reverse(bg, helper, c.ID, e.Entry.ID, "wrong"); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("helper: %v", err)
	}
	if _, err := f.k.Reverse(bg, owner, c.ID, e.Entry.ID, "  "); !errors.Is(err, field.ErrRequired) {
		t.Fatalf("no reason: %v", err)
	}
	if _, err := f.k.Reverse(bg, owner, c.ID, ids.EntryID{9}, "x"); !errors.Is(err, ErrEntryNotFound) {
		t.Fatalf("missing entry: %v", err)
	}
	r, err := f.k.Reverse(bg, owner, c.ID, e.Entry.ID, "wrong customer")
	if err != nil || r.Row.Balance != 0 || r.Entry.ReversesEntryID != e.Entry.ID || r.Entry.Note != "wrong customer" {
		t.Fatalf("Reverse = %+v %v", r, err)
	}
	if _, err := f.k.Reverse(bg, owner, c.ID, e.Entry.ID, "again"); !errors.Is(err, ledger.ErrAlreadyReversed) {
		t.Fatalf("second: %v", err)
	}
	if _, err := f.k.Reverse(bg, owner, c.ID, r.Entry.ID, "undo the undo"); !errors.Is(err, ledger.ErrReverseReversal) {
		t.Fatalf("reverse a reversal: %v", err)
	}
	if len(f.store.audits) != 1 || f.store.audits[0].Event != EventReversed || f.store.audits[0].Person != owner.Person {
		t.Fatalf("audits = %+v", f.store.audits)
	}
}

func TestUndo_OwnersOwnEntryWithinWindow(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.add(t, "Ramesh", "")
	mine, err := f.k.AddEntry(bg, owner, EntryInput{Customer: c.ID, Kind: ledger.KindReceived, Amount: "500"})
	if err != nil {
		t.Fatal(err)
	}
	theirs := f.entry(t, c.ID, ledger.KindUdhaar, "20")
	if _, err := f.k.Undo(bg, helper, c.ID, theirs.Entry.ID); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("helper undo: %v", err)
	}
	if _, err := f.k.Undo(bg, owner, c.ID, theirs.Entry.ID); !errors.Is(err, ledger.ErrUndoNotYours) {
		t.Fatalf("owner undoing helper's: %v", err)
	}
	*f.now = f.now.Add(time.Minute)
	u, err := f.k.Undo(bg, owner, c.ID, mine.Entry.ID)
	if err != nil || u.Entry.Note != UndoReason || u.Row.Balance != rupees(20) {
		t.Fatalf("Undo = %+v %v", u, err)
	}
	if f.store.audits[0].Event != EventUndone {
		t.Fatalf("audit = %+v", f.store.audits)
	}
	late, _ := f.k.AddEntry(bg, owner, EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: "5"})
	*f.now = f.now.Add(ledger.UndoWindow + time.Second)
	if _, err := f.k.Undo(bg, owner, c.ID, late.Entry.ID); !errors.Is(err, ledger.ErrUndoExpired) {
		t.Fatalf("late undo: %v", err)
	}
}

func TestPreviewEntry(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c, _ := f.k.Add(bg, owner, Input{Name: "Ramesh", CreditLimit: "500"})
	f.entry(t, c.ID, ledger.KindUdhaar, "450")
	for name, tt := range map[string]struct {
		kind ledger.Kind
		amt  string
		want Preview
	}{
		"under limit":  {ledger.KindUdhaar, "50", Preview{Balance: rupees(500)}},
		"over limit":   {ledger.KindUdhaar, "51", Preview{Balance: rupees(501), OverLimit: true}},
		"part payment": {ledger.KindReceived, "450", Preview{Balance: 0}},
		"advance":      {ledger.KindReceived, "500", Preview{Balance: rupees(-50), Advance: true}},
	} {
		got, err := f.k.PreviewEntry(c.ID, tt.kind, tt.amt)
		if err != nil || got != tt.want {
			t.Errorf("%s: %+v %v", name, got, err)
		}
	}
	if _, err := f.k.PreviewEntry(c.ID, ledger.KindUdhaar, ""); err == nil {
		t.Error("empty amount")
	}
	if _, err := f.k.PreviewEntry(c.ID, ledger.KindReversal, "5"); !errors.Is(err, ErrKindInvalid) {
		t.Error("reversal kind")
	}
	if _, err := f.k.PreviewEntry(ids.CustomerID{9}, ledger.KindUdhaar, "5"); !errors.Is(err, ErrNotFound) {
		t.Error("missing")
	}
}

func TestHistory_NewestFirstWithRunningBalances(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.add(t, "Ramesh", "")
	a := f.entry(t, c.ID, ledger.KindUdhaar, "100")
	f.entry(t, c.ID, ledger.KindReceived, "30")
	r, _ := f.k.Reverse(bg, owner, c.ID, a.Entry.ID, "wrong")
	lines, row, err := f.k.History(bg, c.ID)
	if err != nil || len(lines) != 3 || row.Balance != rupees(-30) {
		t.Fatalf("History = %d lines, %+v, %v", len(lines), row.Summary, err)
	}
	if lines[0].ID != r.Entry.ID || lines[0].Balance != rupees(-30) || lines[1].Balance != rupees(70) || lines[2].Balance != rupees(100) {
		t.Fatalf("lines = %+v", lines)
	}
	if lines[2].ReversedBy != r.Entry.ID || !lines[1].ReversedBy.IsZero() {
		t.Fatal("reversed marks wrong")
	}
	if _, _, err := f.k.History(bg, ids.CustomerID{9}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	f.store.err = errDisk
	if _, _, err := f.k.History(bg, c.ID); !errors.Is(err, errDisk) {
		t.Fatalf("storage: %v", err)
	}
	if _, err := f.k.AddEntry(bg, owner, EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: "1"}); !errors.Is(err, errDisk) {
		t.Fatalf("book load: %v", err)
	}
}

func TestTotalsAndToday(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ist := time.FixedZone("IST", 5*3600+1800)
	a, _ := f.k.Add(bg, owner, Input{Name: "A", CreditLimit: "100"})
	b := f.add(t, "B", "")
	d := f.add(t, "D", "")
	f.entry(t, a.ID, ledger.KindUdhaar, "150")
	wrong := f.entry(t, b.ID, ledger.KindUdhaar, "40")
	f.entry(t, d.ID, ledger.KindReceived, "25")
	if _, err := f.k.Reverse(bg, owner, b.ID, wrong.Entry.ID, "wrong"); err != nil {
		t.Fatal(err)
	}
	tot := f.k.Totals()
	if tot != (Totals{Due: rupees(150), Owing: 1, Advance: rupees(25), Active: 3, OverLimit: 1}) {
		t.Fatalf("Totals = %+v", tot)
	}
	day, err := f.k.Today(bg, ist)
	if err != nil || day != (DayTotals{Given: rupees(150), GivenEntries: 1, Received: rupees(25), ReceivedEntries: 1}) {
		t.Fatalf("Today = %+v %v", day, err)
	}
	*f.now = f.now.Add(24 * time.Hour)
	if day, _ := f.k.Today(bg, ist); day != (DayTotals{}) {
		t.Fatalf("tomorrow = %+v", day)
	}
	f.store.err = errDisk
	if _, err := f.k.Today(bg, ist); !errors.Is(err, errDisk) {
		t.Fatal("storage")
	}
}

func TestConcurrentEntries_KeepTheSumExact(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.add(t, "Ramesh", "")
	done := make(chan error)
	for i := range 20 {
		go func() {
			kind := ledger.KindUdhaar
			if i%2 == 1 {
				kind = ledger.KindReceived
			}
			_, err := f.k.AddEntry(bg, helper, EntryInput{Customer: c.ID, Kind: kind, Amount: "7"})
			done <- err
		}()
	}
	for range 20 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if r, _ := f.k.Get(c.ID); r.Balance != 0 || r.Entries != 20 {
		t.Fatalf("after 10 udhaar and 10 received of ₹7: %+v", r.Summary)
	}
}
