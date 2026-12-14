package sync

import (
	"errors"
	"fmt"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// Snapshot is everything the cloud holds for one store, in wire form: what
// a new laptop restores from (ADR 0015). Rows come in an order that can be
// inserted as is: parent categories first, ledger entries by cloud seq, so
// a reversal always follows the entry it reverses.
type Snapshot struct {
	Store        StoreRow
	People       []PersonPayload
	Customers    []CustomerPayload
	Categories   []CategoryPayload
	Products     []ProductPayload
	PriceChanges []PriceChangeRow
	Entries      []EntryRow
}

// StoreRow is the store itself.
type StoreRow struct {
	ID        ids.StoreID
	Name      string
	CreatedAt string
}

// PriceChangeRow is one line of price history with its product.
type PriceChangeRow struct {
	ProductID ids.ProductID
	PriceChangePayload
}

// EntryRow is a ledger entry with what the cloud stamped on it.
type EntryRow struct {
	LedgerEntryPayload
	Seq        int64
	ReceivedAt string
}

// ErrSnapshot means the cloud copy breaks a rule the laptop relies on, so
// it is not restored at all.
var ErrSnapshot = errors.New("sync: the cloud copy is not consistent")

// UnknownPersonName names a person the cloud's rows mention but whose own
// row never reached it (people from before cloud sync).
const UnknownPersonName = "Earlier user"

// Totals is what a restore must reproduce exactly.
type Totals struct {
	People       int
	Customers    int
	Categories   int
	Products     int
	PriceChanges int
	Entries      int
	Balance      money.Paise // Σ direction × amount over every entry
	LastSeq      int64
}

// Totals counts the snapshot.
func (s *Snapshot) Totals() Totals {
	t := Totals{
		People: len(s.People), Customers: len(s.Customers), Categories: len(s.Categories),
		Products: len(s.Products), PriceChanges: len(s.PriceChanges), Entries: len(s.Entries),
	}
	for i := range s.Entries {
		e := &s.Entries[i]
		t.Balance += money.Paise(e.Direction) * e.AmountPaise
		t.LastSeq = max(t.LastSeq, e.Seq)
	}
	return t
}

// AddMissingPeople adds an inactive placeholder for every person a row
// names who has no row of their own, so the laptop's references hold.
func (s *Snapshot) AddMissingPeople() {
	known := make(map[ids.PersonID]bool, len(s.People))
	for _, p := range s.People {
		known[p.ID] = true
	}
	add := func(id ids.PersonID) {
		if id.IsZero() || known[id] {
			return
		}
		known[id] = true
		s.People = append(s.People, PersonPayload{
			ID: id, StoreID: s.Store.ID, Name: UnknownPersonName, Role: auth.RoleHelper,
			CreatedAt: s.Store.CreatedAt, UpdatedAt: s.Store.CreatedAt,
		})
	}
	for i := range s.Entries {
		add(s.Entries[i].CreatedBy)
	}
	for i := range s.Products {
		add(s.Products[i].UpdatedBy)
	}
	for i := range s.Categories {
		add(s.Categories[i].UpdatedBy)
	}
	for i := range s.PriceChanges {
		add(s.PriceChanges[i].ChangedBy)
	}
}

// Check proves the snapshot belongs to one store and keeps the khata's
// rules, before anything is written.
func (s *Snapshot) Check() error {
	if s.Store.ID.IsZero() {
		return fmt.Errorf("%w: no store", ErrSnapshot)
	}
	if err := s.checkOwners(); err != nil {
		return err
	}
	customers := make(map[ids.CustomerID]bool, len(s.Customers))
	for _, c := range s.Customers {
		if c.StoreID != s.Store.ID {
			return fmt.Errorf("%w: customer %s of another store", ErrSnapshot, c.ID)
		}
		customers[c.ID] = true
	}
	if err := s.checkCatalog(); err != nil {
		return err
	}
	return s.checkEntries(customers)
}

func (s *Snapshot) checkOwners() error {
	owner := false
	for _, p := range s.People {
		if p.StoreID != s.Store.ID {
			return fmt.Errorf("%w: person %s of another store", ErrSnapshot, p.ID)
		}
		owner = owner || (p.Role == auth.RoleOwner && p.Active)
	}
	if !owner {
		return fmt.Errorf("%w: no owner", ErrSnapshot)
	}
	return nil
}

func (s *Snapshot) checkCatalog() error {
	categories := make(map[ids.CategoryID]bool, len(s.Categories))
	for _, c := range s.Categories {
		if c.StoreID != s.Store.ID {
			return fmt.Errorf("%w: category %s of another store", ErrSnapshot, c.ID)
		}
		if c.ParentID != nil && !categories[*c.ParentID] {
			return fmt.Errorf("%w: category %s before its parent", ErrSnapshot, c.ID)
		}
		categories[c.ID] = true
	}
	products := make(map[ids.ProductID]bool, len(s.Products))
	for _, p := range s.Products {
		if p.StoreID != s.Store.ID {
			return fmt.Errorf("%w: product %s of another store", ErrSnapshot, p.ID)
		}
		products[p.ID] = true
	}
	for _, pc := range s.PriceChanges {
		if !products[pc.ProductID] {
			return fmt.Errorf("%w: price change %s for an unknown product", ErrSnapshot, pc.ID)
		}
	}
	return nil
}

func (s *Snapshot) checkEntries(customers map[ids.CustomerID]bool) error {
	seen := make(map[ids.EntryID]*EntryRow, len(s.Entries))
	reversed := make(map[ids.EntryID]bool)
	var last int64
	for i := range s.Entries {
		e := &s.Entries[i]
		switch {
		case e.StoreID != s.Store.ID:
			return fmt.Errorf("%w: entry %s of another store", ErrSnapshot, e.ID)
		case !customers[e.CustomerID]:
			return fmt.Errorf("%w: entry %s for an unknown customer", ErrSnapshot, e.ID)
		case e.Seq <= last:
			return fmt.Errorf("%w: entry %s out of order", ErrSnapshot, e.ID)
		case !e.Kind.Valid() || (e.Direction != 1 && e.Direction != -1) || e.AmountPaise <= 0 || e.AmountPaise > money.MaxEntry:
			return fmt.Errorf("%w: entry %s not valid", ErrSnapshot, e.ID)
		}
		last = e.Seq
		if err := checkReversal(e, seen, reversed); err != nil {
			return err
		}
		seen[e.ID] = e
	}
	return nil
}

// checkReversal holds a reversal to the rules of AGENTS.md §7.1: it mirrors
// an earlier entry of the same customer, and only once.
func checkReversal(e *EntryRow, seen map[ids.EntryID]*EntryRow, reversed map[ids.EntryID]bool) error {
	if (e.Kind == ledger.KindReversal) != (e.ReversesEntryID != nil) {
		return fmt.Errorf("%w: entry %s reversal mismatch", ErrSnapshot, e.ID)
	}
	if e.ReversesEntryID == nil {
		return nil
	}
	t, ok := seen[*e.ReversesEntryID]
	if !ok || reversed[t.ID] || t.Kind == ledger.KindReversal || t.CustomerID != e.CustomerID ||
		t.AmountPaise != e.AmountPaise || t.Direction != -e.Direction {
		return fmt.Errorf("%w: reversal %s does not mirror its entry", ErrSnapshot, e.ID)
	}
	reversed[t.ID] = true
	return nil
}
