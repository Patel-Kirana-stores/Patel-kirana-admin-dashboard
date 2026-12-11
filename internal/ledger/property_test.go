package ledger

import (
	"errors"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// opRunner applies a stream of random operations to a book and checks the
// ledger invariants (AGENTS.md §12.2.1) after every one of them.
type opRunner struct {
	t      testing.TB
	b      *Book
	nextID uint64
}

func newRunner(t testing.TB) *opRunner {
	return &opRunner{t: t, b: NewBook(storeA, custA), nextID: 1}
}

// step performs one operation chosen by op, sized by amt and pick.
func (r *opRunner) step(op byte, amt uint32, pick uint16) {
	r.t.Helper()
	before := r.b.Balance()
	id := entryID(r.nextID)
	r.nextID++
	at := time.Unix(1_700_000_000+int64(r.nextID), 0)

	switch op % 6 {
	case 0, 1, 2: // udhaar, received, opening (either direction)
		kinds := []Kind{KindUdhaar, KindReceived, KindOpening}
		d := draft(0, kinds[op%3], money.Paise(amt)%(money.MaxEntry+2))
		d.ID, d.CreatedAt = id, at
		d.Direction = Direction(1 - 2*int8(pick%2))
		e, err := New(d)
		if err != nil {
			if d.Amount > 0 && d.Amount <= money.MaxEntry {
				r.t.Fatalf("valid draft rejected: %v", err)
			}
			return
		}
		if err := r.b.Append(e); err != nil {
			r.t.Fatalf("Append(valid new entry) = %v", err)
		}
		if got := r.b.Balance() - before; got != e.Signed() {
			r.t.Fatalf("balance moved by %d, want %d", got, e.Signed())
		}
	case 3, 4: // reverse an existing entry, as owner or helper
		entries := r.b.Entries()
		if len(entries) == 0 {
			return
		}
		target := entries[int(pick)%len(entries)]
		role := auth.RoleOwner
		if op%6 == 4 && pick%3 == 0 {
			role = auth.RoleHelper
		}
		_, wasReversed := r.b.ReversedBy(target.ID)
		d := reversalDraft(0, 0)
		d.ID, d.Original, d.Role, d.CreatedAt = id, target.ID, role, at
		rev, err := r.b.Reverse(d)
		switch {
		case role == auth.RoleHelper:
			if !errors.Is(err, auth.ErrForbidden) {
				r.t.Fatalf("helper reversal = %v, want ErrForbidden", err)
			}
		case target.Kind == KindReversal:
			if !errors.Is(err, ErrReverseReversal) {
				r.t.Fatalf("reversal of reversal = %v", err)
			}
		case wasReversed:
			if !errors.Is(err, ErrAlreadyReversed) {
				r.t.Fatalf("second reversal = %v", err)
			}
		case err != nil:
			r.t.Fatalf("valid reversal rejected: %v", err)
		default:
			if got := r.b.Balance(); got != before-target.Signed() {
				r.t.Fatalf("reversal left balance %d, want %d", got, before-target.Signed())
			}
			if rev.Amount != target.Amount || rev.Direction != -target.Direction {
				r.t.Fatalf("reversal %+v doesn't mirror %+v", rev, target)
			}
		}
	case 5: // replay an existing entry (a duplicate push)
		entries := r.b.Entries()
		if len(entries) == 0 {
			return
		}
		if err := r.b.Append(entries[int(pick)%len(entries)]); !errors.Is(err, ErrDuplicateID) {
			r.t.Fatalf("replayed entry = %v, want ErrDuplicateID", err)
		}
	}
	r.checkInvariants()
}

func (r *opRunner) checkInvariants() {
	r.t.Helper()
	entries := r.b.Entries()
	if got := Balance(entries); got != r.b.Balance() {
		r.t.Fatalf("running balance %d != Σ direction × amount %d", r.b.Balance(), got)
	}
	reversed := make(map[ids.EntryID]int)
	for _, e := range entries {
		if e.Amount <= 0 || e.Amount > money.MaxEntry {
			r.t.Fatalf("entry %s has amount %d", e.ID, e.Amount)
		}
		if err := e.Validate(); err != nil {
			r.t.Fatalf("stored entry %s invalid: %v", e.ID, err)
		}
		if e.Kind == KindReversal {
			reversed[e.ReversesEntryID]++
			if reversed[e.ReversesEntryID] > 1 {
				r.t.Fatalf("entry %s reversed twice", e.ReversesEntryID)
			}
		}
	}
	if _, err := Load(storeA, custA, entries); err != nil {
		r.t.Fatalf("history doesn't reload: %v", err)
	}
}

// reverseEverything reverses every entry that can be, which must bring the
// balance to exactly zero.
func (r *opRunner) reverseEverything() {
	r.t.Helper()
	for _, e := range r.b.Entries() {
		if _, done := r.b.ReversedBy(e.ID); done || e.Kind == KindReversal {
			continue
		}
		d := reversalDraft(0, 0)
		d.ID, d.Original = entryID(r.nextID), e.ID
		r.nextID++
		if _, err := r.b.Reverse(d); err != nil {
			r.t.Fatalf("reverse %s: %v", e.ID, err)
		}
	}
	if r.b.Balance() != 0 {
		r.t.Fatalf("balance after reversing everything = %d, want 0", r.b.Balance())
	}
	r.checkInvariants()
}

func TestLedgerProperties_RandomSequences(t *testing.T) {
	t.Parallel()
	for seed := uint64(1); seed <= 200; seed++ {
		rng := rand.New(rand.NewPCG(seed, seed*7919))
		r := newRunner(t)
		for i := 0; i < 60; i++ {
			r.step(byte(rng.UintN(256)), rng.Uint32(), uint16(rng.UintN(1<<16)))
		}
		r.reverseEverything()
	}
}

func FuzzLedgerOperations(f *testing.F) {
	f.Add([]byte{0, 1, 0, 0, 3, 0, 0, 0, 3, 0, 0, 0, 5, 0, 0, 0})
	f.Add([]byte{2, 0, 0, 1, 4, 3, 0, 0, 1, 255, 255, 0})
	f.Fuzz(func(t *testing.T, script []byte) {
		r := newRunner(t)
		for len(script) >= 4 && r.nextID < 400 {
			amt := uint32(script[1])<<16 | uint32(script[2])<<8 | uint32(script[3])
			r.step(script[0], amt*97, uint16(script[2])<<8|uint16(script[3]))
			script = script[4:]
		}
		r.reverseEverything()
	})
}

func FuzzEntryValidate(f *testing.F) {
	f.Add("udhaar", int8(1), int64(11000), "note", true)
	f.Add("reversal", int8(-1), int64(1), "", false)
	f.Fuzz(func(t *testing.T, kind string, dir int8, amount int64, note string, hasTarget bool) {
		e := mustNew(t, draft(1, KindUdhaar, 100))
		e.Kind, e.Direction, e.Amount, e.Note = Kind(kind), Direction(dir), money.Paise(amount), note
		if hasTarget {
			e.ReversesEntryID = entryID(7)
		}
		if err := e.Validate(); err != nil {
			return
		}
		if !e.Kind.Valid() || !e.Direction.Valid() || e.Amount <= 0 || e.Amount > money.MaxEntry {
			t.Fatalf("Validate accepted %+v", e)
		}
		if (e.Kind == KindReversal) != hasTarget {
			t.Fatalf("Validate accepted a bad reversal link: %+v", e)
		}
	})
}

func BenchmarkBalance1000(b *testing.B) {
	r := newRunner(b)
	for i := 0; i < 1000; i++ {
		r.step(byte(i%2), uint32(1000+i), 0)
	}
	entries := r.b.Entries()
	b.ResetTimer()
	for b.Loop() {
		_ = Balance(entries)
	}
}

func BenchmarkLoad1000(b *testing.B) {
	r := newRunner(b)
	for i := 0; i < 1000; i++ {
		r.step(byte(i%2), uint32(1000+i), 0)
	}
	entries := r.b.Entries()
	b.ResetTimer()
	for b.Loop() {
		if _, err := Load(storeA, custA, entries); err != nil {
			b.Fatal(err)
		}
	}
}
