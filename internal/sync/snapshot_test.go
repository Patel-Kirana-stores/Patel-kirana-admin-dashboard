package sync

import (
	"errors"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

var (
	snapStore  = testutil.ID[ids.StoreID](1)
	snapOwner  = testutil.ID[ids.PersonID](2)
	snapCust   = testutil.ID[ids.CustomerID](3)
	snapOther  = testutil.ID[ids.CustomerID](4)
	snapProd   = testutil.ID[ids.ProductID](5)
	snapTop    = testutil.ID[ids.CategoryID](6)
	snapSub    = testutil.ID[ids.CategoryID](7)
	snapHelper = testutil.ID[ids.PersonID](8)
)

func entryRow(n uint64, seq int64, c ids.CustomerID, kind ledger.Kind, dir int8, amount money.Paise) EntryRow {
	return EntryRow{
		LedgerEntryPayload: LedgerEntryPayload{
			ID: testutil.ID[ids.EntryID](100 + n), StoreID: snapStore, CustomerID: c, Kind: kind,
			Direction: dir, AmountPaise: amount, CreatedBy: snapOwner,
		},
		Seq: seq,
	}
}

// goodSnapshot is a small, valid cloud copy.
func goodSnapshot() *Snapshot {
	parent := snapTop
	rev := testutil.ID[ids.EntryID](102)
	reversal := entryRow(4, 9, snapCust, ledger.KindReversal, -1, 5000)
	reversal.ReversesEntryID = &rev
	reversal.Note = "wrong amount"
	return &Snapshot{
		Store:     StoreRow{ID: snapStore, Name: "Patel Kirana Stores", CreatedAt: "2026-12-01T00:00:00.000000000Z"},
		People:    []PersonPayload{{ID: snapOwner, StoreID: snapStore, Name: "Suresh", Role: auth.RoleOwner, Active: true}},
		Customers: []CustomerPayload{{ID: snapCust, StoreID: snapStore, Name: "Ramesh"}, {ID: snapOther, StoreID: snapStore, Name: "Sunita"}},
		Categories: []CategoryPayload{
			{ID: snapTop, StoreID: snapStore, Name: "Grains", UpdatedBy: snapOwner},
			{ID: snapSub, StoreID: snapStore, ParentID: &parent, Name: "Rice", UpdatedBy: snapOwner},
		},
		Products:     []ProductPayload{{ID: snapProd, StoreID: snapStore, Name: "Rice", SellingPaise: 12000, UpdatedBy: snapOwner}},
		PriceChanges: []PriceChangeRow{{ProductID: snapProd, PriceChangePayload: PriceChangePayload{ID: testutil.ID[ids.PriceChangeID](50), NewSellingPaise: 12000, ChangedBy: snapOwner}}},
		Entries: []EntryRow{
			entryRow(1, 3, snapCust, ledger.KindOpening, 1, 64000),
			entryRow(2, 4, snapCust, ledger.KindUdhaar, 1, 5000),
			entryRow(3, 7, snapOther, ledger.KindReceived, -1, 2000),
			reversal,
		},
	}
}

func TestSnapshot_TotalsSumTheKhata(t *testing.T) {
	t.Parallel()
	got := goodSnapshot().Totals()
	want := Totals{People: 1, Customers: 2, Categories: 2, Products: 1, PriceChanges: 1, Entries: 4, Balance: 64000 + 5000 - 2000 - 5000, LastSeq: 9}
	if got != want {
		t.Fatalf("Totals = %+v, want %+v", got, want)
	}
	if err := goodSnapshot().Check(); err != nil {
		t.Fatalf("Check = %v", err)
	}
}

func TestSnapshot_AddMissingPeople(t *testing.T) {
	t.Parallel()
	s := goodSnapshot()
	s.Entries[1].CreatedBy = snapHelper
	s.Products[0].UpdatedBy = snapHelper
	s.Categories[0].UpdatedBy = testutil.ID[ids.PersonID](9)
	s.PriceChanges[0].ChangedBy = testutil.ID[ids.PersonID](10)
	s.Entries[2].CreatedBy = ids.PersonID{} // nobody: nothing to add
	s.AddMissingPeople()
	if len(s.People) != 4 {
		t.Fatalf("people = %+v", s.People)
	}
	for _, p := range s.People[1:] {
		if p.Name != UnknownPersonName || p.Role != auth.RoleHelper || p.Active || p.StoreID != snapStore || p.CreatedAt != s.Store.CreatedAt {
			t.Fatalf("placeholder = %+v", p)
		}
	}
	if err := s.Check(); err != nil {
		t.Fatalf("Check = %v", err)
	}
}

func TestSnapshot_CheckRefusesBrokenCopies(t *testing.T) {
	t.Parallel()
	other := testutil.ID[ids.StoreID](99)
	missing := testutil.ID[ids.EntryID](404)
	tests := map[string]func(s *Snapshot){
		"no store":                 func(s *Snapshot) { s.Store.ID = ids.StoreID{} },
		"no owner":                 func(s *Snapshot) { s.People[0].Role = auth.RoleHelper },
		"inactive owner":           func(s *Snapshot) { s.People[0].Active = false },
		"person of another store":  func(s *Snapshot) { s.People[0].StoreID = other },
		"customer of another":      func(s *Snapshot) { s.Customers[1].StoreID = other },
		"category of another":      func(s *Snapshot) { s.Categories[0].StoreID = other },
		"child before parent":      func(s *Snapshot) { s.Categories[0], s.Categories[1] = s.Categories[1], s.Categories[0] },
		"product of another":       func(s *Snapshot) { s.Products[0].StoreID = other },
		"price of unknown product": func(s *Snapshot) { s.PriceChanges[0].ProductID = testutil.ID[ids.ProductID](77) },
		"entry of another store":   func(s *Snapshot) { s.Entries[0].StoreID = other },
		"entry of unknown person":  func(s *Snapshot) { s.Entries[0].CustomerID = testutil.ID[ids.CustomerID](88) },
		"entries out of order":     func(s *Snapshot) { s.Entries[2].Seq = 4 },
		"bad kind":                 func(s *Snapshot) { s.Entries[0].Kind = "gift" },
		"bad direction":            func(s *Snapshot) { s.Entries[0].Direction = 0 },
		"zero amount":              func(s *Snapshot) { s.Entries[0].AmountPaise = 0 },
		"huge amount":              func(s *Snapshot) { s.Entries[0].AmountPaise = money.MaxEntry + 1 },
		"reversal without target":  func(s *Snapshot) { s.Entries[3].ReversesEntryID = nil },
		"target without reversal":  func(s *Snapshot) { s.Entries[1].ReversesEntryID = &missing },
		"reverses unknown entry":   func(s *Snapshot) { s.Entries[3].ReversesEntryID = &missing },
		"reverses other customer":  func(s *Snapshot) { s.Entries[3].CustomerID = snapOther },
		"reversal amount differs":  func(s *Snapshot) { s.Entries[3].AmountPaise = 4000 },
		"reversal same direction":  func(s *Snapshot) { s.Entries[3].Direction = 1 },
		"reverses a reversal": func(s *Snapshot) {
			id := s.Entries[3].ID
			again := entryRow(5, 10, snapCust, ledger.KindReversal, 1, 5000)
			again.ReversesEntryID = &id
			s.Entries = append(s.Entries, again)
		},
		"reversed twice": func(s *Snapshot) {
			again := s.Entries[3]
			again.ID, again.Seq = testutil.ID[ids.EntryID](200), 11
			s.Entries = append(s.Entries, again)
		},
	}
	for name, breakIt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := goodSnapshot()
			breakIt(s)
			if err := s.Check(); !errors.Is(err, ErrSnapshot) {
				t.Fatalf("Check = %v, want ErrSnapshot", err)
			}
		})
	}
}
