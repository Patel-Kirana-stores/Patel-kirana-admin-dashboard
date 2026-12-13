package customers

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

func codes(c Check) []WarningCode {
	out := make([]WarningCode, len(c.Warnings))
	for i, w := range c.Warnings {
		out[i] = w.Code
	}
	return out
}

func sameCodes(a, b []WarningCode) bool { return slices.Equal(a, b) }

func TestCheckEntry_Warnings(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		limit  string
		before []string // udhaar amounts given an hour ago, oldest first
		kind   ledger.Kind
		amount string
		want   []WarningCode
	}{
		"ordinary udhaar":          {before: []string{"100", "120", "90"}, kind: ledger.KindUdhaar, amount: "150"},
		"extra zero":               {before: []string{"100", "120", "90"}, kind: ledger.KindUdhaar, amount: "1200", want: []WarningCode{WarnUnusual}},
		"small but 5x is fine":     {before: []string{"20", "30", "20"}, kind: ledger.KindUdhaar, amount: "150"},
		"too little history":       {before: []string{"100", "90"}, kind: ledger.KindUdhaar, amount: "1200"},
		"large without history":    {kind: ledger.KindUdhaar, amount: "10000", want: []WarningCode{WarnLarge}},
		"just under large":         {kind: ledger.KindUdhaar, amount: "9999"},
		"over the limit":           {limit: "500", before: []string{"450"}, kind: ledger.KindUdhaar, amount: "51", want: []WarningCode{WarnOverLimit}},
		"exactly at the limit":     {limit: "500", before: []string{"450"}, kind: ledger.KindUdhaar, amount: "50"},
		"payment clears the khata": {before: []string{"450"}, kind: ledger.KindReceived, amount: "450"},
		"payment leaves advance":   {before: []string{"450"}, kind: ledger.KindReceived, amount: "500", want: []WarningCode{WarnAdvance}},
		"paise":                    {kind: ledger.KindUdhaar, amount: "12.50", want: []WarningCode{WarnPaise}},
		"several at once":          {limit: "100", before: []string{"10", "10", "10"}, kind: ledger.KindUdhaar, amount: "600.50", want: []WarningCode{WarnUnusual, WarnOverLimit, WarnPaise}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			c, err := f.k.Add(bg, owner, Input{Name: "Ramesh", CreditLimit: tt.limit})
			if err != nil {
				t.Fatal(err)
			}
			for _, a := range tt.before {
				f.entry(t, c.ID, ledger.KindUdhaar, a)
			}
			*f.now = f.now.Add(time.Hour) // out of the duplicate window
			got, err := f.k.CheckEntry(bg, EntryInput{Customer: c.ID, Kind: tt.kind, Amount: tt.amount})
			if err != nil {
				t.Fatal(err)
			}
			if !sameCodes(codes(got), tt.want) {
				t.Fatalf("warnings = %v, want %v", codes(got), tt.want)
			}
		})
	}
}

func TestCheckEntry_DetailsAndBalance(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c, _ := f.k.Add(bg, owner, Input{Name: "Ramesh", CreditLimit: "500"})
	for _, a := range []string{"100", "100", "120", "80"} {
		f.entry(t, c.ID, ledger.KindUdhaar, a)
	}
	*f.now = f.now.Add(3 * time.Minute)
	got, err := f.k.CheckEntry(bg, EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: " 80 ", Note: "  atta "})
	if err != nil {
		t.Fatal(err)
	}
	if got.Amount != rupees(80) || got.Note != "atta" || got.Row.Balance != rupees(400) || got.After != rupees(480) {
		t.Fatalf("check = %+v", got)
	}
	if len(got.Warnings) != 1 || got.Warnings[0].Code != WarnDuplicate || got.Warnings[0].Ago != 3*time.Minute || got.Warnings[0].By != helper.Person {
		t.Fatalf("duplicate = %+v", got.Warnings)
	}
	got, _ = f.k.CheckEntry(bg, EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: "600"})
	w := got.Warnings
	if len(w) != 2 || w[0].Typical != rupees(100) || w[1].Limit != rupees(500) {
		t.Fatalf("details = %+v", w)
	}
	got, _ = f.k.CheckEntry(bg, EntryInput{Customer: c.ID, Kind: ledger.KindReceived, Method: ledger.MethodCash, Amount: "450"})
	if len(got.Warnings) != 1 || got.Warnings[0].Advance != rupees(50) || got.After != rupees(-50) {
		t.Fatalf("advance = %+v", got)
	}
}

func TestCheckEntry_DuplicateRules(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.add(t, "Ramesh", "")
	first := f.entry(t, c.ID, ledger.KindUdhaar, "120")
	check := func(kind ledger.Kind, amount string) []WarningCode {
		t.Helper()
		got, err := f.k.CheckEntry(bg, EntryInput{Customer: c.ID, Kind: kind, Amount: amount})
		if err != nil {
			t.Fatal(err)
		}
		return codes(got)
	}
	if !sameCodes(check(ledger.KindUdhaar, "120"), []WarningCode{WarnDuplicate}) {
		t.Fatal("same amount moments later")
	}
	if len(check(ledger.KindUdhaar, "121")) != 0 || len(check(ledger.KindReceived, "120")) != 0 { // a payment that clears it is fine
		t.Fatal("different amount or kind is not a duplicate")
	}
	// Once the first is undone, saving it again is the fix, not a repeat.
	if _, err := f.k.Undo(bg, helper, c.ID, first.Entry.ID); err != nil {
		t.Fatal(err)
	}
	if len(check(ledger.KindUdhaar, "120")) != 0 {
		t.Fatal("a reversed entry still counted as a duplicate")
	}
	f.entry(t, c.ID, ledger.KindUdhaar, "120")
	*f.now = f.now.Add(DuplicateWindow + time.Second)
	if len(check(ledger.KindUdhaar, "120")) != 0 {
		t.Fatal("outside the window")
	}
}

func TestCheckEntry_Refusals(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.add(t, "Ramesh", "")
	var fe field.Errors
	if _, err := f.k.CheckEntry(bg, EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: "12.345"}); !errors.As(err, &fe) || fe[0].Field != FieldAmount {
		t.Fatalf("bad amount: %v", err)
	}
	if _, err := f.k.CheckEntry(bg, EntryInput{Customer: c.ID, Kind: ledger.KindReversal, Amount: "5"}); !errors.Is(err, ErrKindInvalid) {
		t.Fatalf("kind: %v", err)
	}
	if _, err := f.k.CheckEntry(bg, EntryInput{Customer: ids.CustomerID{9}, Kind: ledger.KindUdhaar, Amount: "5"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err := f.k.SetActive(bg, owner, c.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := f.k.CheckEntry(bg, EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: "5"}); !errors.Is(err, ErrInactive) {
		t.Fatalf("removed: %v", err)
	}
	g := newFixture(t)
	d := g.add(t, "Sunita", "")
	g.store.err = errDisk
	if _, err := g.k.CheckEntry(bg, EntryInput{Customer: d.ID, Kind: ledger.KindUdhaar, Amount: "5"}); !errors.Is(err, errDisk) {
		t.Fatalf("disk: %v", err)
	}
}

func TestAddEntry_WarningsNeedConfirm(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.add(t, "Ramesh", "")
	f.entry(t, c.ID, ledger.KindUdhaar, "120")
	in := EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: "120"}
	if _, err := f.k.AddEntry(bg, helper, in); !errors.Is(err, ErrNeedsConfirm) {
		t.Fatalf("unconfirmed duplicate: %v", err)
	}
	if r, _ := f.k.Get(c.ID); r.Balance != rupees(120) || len(f.store.entries) != 1 {
		t.Fatalf("a refused entry was written: %+v", r)
	}
	in.Confirmed = true
	if s, err := f.k.AddEntry(bg, helper, in); err != nil || s.Row.Balance != rupees(240) {
		t.Fatalf("confirmed = %+v %v", s, err)
	}
	// No warnings: nothing to confirm.
	if _, err := f.k.AddEntry(bg, helper, EntryInput{Customer: c.ID, Kind: ledger.KindReceived, Method: ledger.MethodCash, Amount: "40"}); err != nil {
		t.Fatalf("plain entry: %v", err)
	}
}

func TestAddEntry_SameIDSavesOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.add(t, "Ramesh", "")
	id := ids.EntryID{0x01, 0x9a, 7}
	in := EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: "120", ID: id}
	first, err := f.k.AddEntry(bg, helper, in)
	if err != nil || first.Entry.ID != id || first.Replayed {
		t.Fatalf("first = %+v %v", first, err)
	}
	// A double Enter or a retry: the same ID would also be a duplicate, but
	// it is recognised first and nothing new is written.
	again, err := f.k.AddEntry(bg, helper, in)
	if err != nil || !again.Replayed || again.Entry.ID != id || again.Row.Balance != rupees(120) {
		t.Fatalf("again = %+v %v", again, err)
	}
	if len(f.store.entries) != 1 {
		t.Fatalf("entries = %d", len(f.store.entries))
	}
	if r, _ := f.k.Get(c.ID); r.Balance != rupees(120) || r.Entries != 1 {
		t.Fatalf("summary counted twice: %+v", r.Summary)
	}
}

func TestUnusualFor_UsesRecentHistoryOnly(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.add(t, "Ramesh", "")
	// Long ago this customer took big amounts; lately only small ones.
	for range 5 {
		f.entry(t, c.ID, ledger.KindUdhaar, "2000")
		*f.now = f.now.Add(time.Hour)
	}
	for range UnusualHistory {
		f.entry(t, c.ID, ledger.KindUdhaar, "100")
		*f.now = f.now.Add(time.Hour)
	}
	b, err := f.k.book(bg, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	typical, unusual := unusualFor(b, ledger.KindUdhaar, rupees(500))
	if typical != rupees(100) || !unusual {
		t.Fatalf("typical %v unusual %v", typical, unusual)
	}
	if _, unusual := unusualFor(b, ledger.KindReceived, money.Paise(1)); unusual {
		t.Fatal("no received history")
	}
}
