package customers

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// WarningCode names something about an entry that is allowed but is often
// a slip at the counter. An entry with a warning saves only when the person
// confirms it deliberately (PRD F3, DESIGN.md §6.4).
type WarningCode string

// The warnings CheckEntry can raise.
const (
	WarnDuplicate WarningCode = "duplicate"  // same kind and amount for this customer moments ago
	WarnUnusual   WarningCode = "unusual"    // far above what this customer usually has
	WarnLarge     WarningCode = "large"      // a big amount for a kirana khata
	WarnOverLimit WarningCode = "over_limit" // udhaar that takes them past their credit limit
	WarnAdvance   WarningCode = "advance"    // a payment larger than what they owe
	WarnPaise     WarningCode = "paise"      // has paise: often a stray decimal point
)

// Thresholds for the warnings. Kept in one place so the PRD can quote them.
const (
	DuplicateWindow = 10 * time.Minute
	// An entry is unusual at UnusualFactor × the median of the customer's
	// last UnusualHistory entries of the same kind, once there are at least
	// UnusualMinEntries of them, and only from UnusualMinAmount up.
	UnusualFactor     = 5
	UnusualHistory    = 20
	UnusualMinEntries = 3
	UnusualMinAmount  = money.Paise(500_00)
	LargeAmount       = money.Paise(10_000_00)
)

// ErrNeedsConfirm refuses an entry with warnings that was not confirmed:
// the person never saw them, so a UI bug can't skip the check.
var ErrNeedsConfirm = errors.New("customers: the entry has warnings and was not confirmed")

// Warning is one warning with what the person needs to judge it.
type Warning struct {
	Code    WarningCode
	Ago     time.Duration // WarnDuplicate: how long ago the same entry was made
	By      ids.PersonID  // WarnDuplicate: who made it
	Typical money.Paise   // WarnUnusual: the customer's usual amount
	Limit   money.Paise   // WarnOverLimit
	Advance money.Paise   // WarnAdvance: what the shop would then hold for them
}

// Check is what an entry would do, worked out before anything is saved.
type Check struct {
	Row      Row         // the customer now
	Amount   money.Paise // parsed
	Note     string      // cleaned
	After    money.Paise // balance after the entry
	Warnings []Warning
}

// CheckEntry validates an entry as typed and lists its warnings. It saves
// nothing; AddEntry runs the same check again before it writes.
func (k *Khata) CheckEntry(ctx context.Context, in EntryInput) (Check, error) {
	if in.Kind != ledger.KindUdhaar && in.Kind != ledger.KindReceived {
		return Check{}, ErrKindInvalid
	}
	row, ok := k.Get(in.Customer)
	if !ok {
		return Check{}, ErrNotFound
	}
	if !row.Active {
		return Check{}, ErrInactive
	}
	amount, note, err := parseEntry(in.Amount, in.Note)
	if err != nil {
		return Check{}, err
	}
	b, err := k.book(ctx, in.Customer)
	if err != nil {
		return Check{}, err
	}
	return k.check(row, b, in.Kind, amount, note), nil
}

func (k *Khata) check(row Row, b *ledger.Book, kind ledger.Kind, amount money.Paise, note string) Check {
	c := Check{Row: row, Amount: amount, Note: note, After: row.Balance}
	if kind == ledger.KindUdhaar {
		c.After += amount
	} else {
		c.After -= amount
	}
	now := k.cfg.Now()
	if d, ok := duplicateOf(b, kind, amount, now); ok {
		c.Warnings = append(c.Warnings, Warning{Code: WarnDuplicate, Ago: now.Sub(d.CreatedAt), By: d.CreatedBy})
	}
	typical, unusual := unusualFor(b, kind, amount)
	if unusual {
		c.Warnings = append(c.Warnings, Warning{Code: WarnUnusual, Typical: typical})
	} else if amount >= LargeAmount {
		c.Warnings = append(c.Warnings, Warning{Code: WarnLarge})
	}
	after := row
	after.Balance = c.After
	if kind == ledger.KindUdhaar && after.OverLimit() {
		c.Warnings = append(c.Warnings, Warning{Code: WarnOverLimit, Limit: row.CreditLimit})
	}
	if kind == ledger.KindReceived && c.After < 0 {
		c.Warnings = append(c.Warnings, Warning{Code: WarnAdvance, Advance: -c.After})
	}
	if amount%100 != 0 {
		c.Warnings = append(c.Warnings, Warning{Code: WarnPaise})
	}
	return c
}

// live returns the entries of kind that still count: not reversed, and not
// reversals themselves. Newest last, as the book holds them.
func live(b *ledger.Book, kind ledger.Kind) []ledger.Entry {
	var out []ledger.Entry
	for _, e := range b.Entries() {
		if e.Kind != kind {
			continue
		}
		if _, reversed := b.ReversedBy(e.ID); reversed {
			continue
		}
		out = append(out, e)
	}
	return out
}

// duplicateOf finds the newest live entry of the same kind and amount made
// within DuplicateWindow of now.
func duplicateOf(b *ledger.Book, kind ledger.Kind, amount money.Paise, now time.Time) (ledger.Entry, bool) {
	entries := live(b, kind)
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		age := now.Sub(e.CreatedAt)
		if age < 0 || age > DuplicateWindow {
			continue
		}
		if e.Amount == amount {
			return e, true
		}
	}
	return ledger.Entry{}, false
}

// unusualFor returns the customer's typical amount for kind (the median of
// their recent entries) and whether amount is far above it.
func unusualFor(b *ledger.Book, kind ledger.Kind, amount money.Paise) (money.Paise, bool) {
	entries := live(b, kind)
	if len(entries) < UnusualMinEntries {
		return 0, false
	}
	entries = entries[max(0, len(entries)-UnusualHistory):]
	amounts := make([]money.Paise, len(entries))
	for i := range entries {
		amounts[i] = entries[i].Amount
	}
	slices.Sort(amounts)
	median := amounts[len(amounts)/2]
	return median, amount >= UnusualMinAmount && amount >= median*UnusualFactor
}
