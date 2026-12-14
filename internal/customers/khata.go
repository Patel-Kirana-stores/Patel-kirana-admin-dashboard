package customers

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// Flow is one entry's effect on a balance, as Open reads them all.
type Flow struct {
	Customer ids.CustomerID
	Kind     ledger.Kind
	Signed   money.Paise
	At       time.Time
}

// DayTotals is a day's credit given and payments received, leaving out
// entries that were reversed.
type DayTotals struct {
	Given, Received money.Paise
	// ReceivedCash and ReceivedUPI split Received; payments saved before
	// methods were recorded are in neither.
	ReceivedCash, ReceivedUPI     money.Paise
	GivenEntries, ReceivedEntries int
}

// Change is one customer write and the outbox operation that carries it.
type Change struct {
	Customer Customer
	By       ids.PersonID
	Op       ids.OpID
	Device   ids.DeviceID
}

// Store is what the khata needs from local storage; store/sqlite
// implements it.
type Store interface {
	Customers(ctx context.Context, store ids.StoreID) ([]Customer, error)
	Flows(ctx context.Context, store ids.StoreID) ([]Flow, error)
	SaveCustomer(ctx context.Context, c Change) error
	Entries(ctx context.Context, store ids.StoreID, customer ids.CustomerID) ([]ledger.Record, error)
	AppendEntryAudited(ctx context.Context, e ledger.Entry, op ids.OpID, audit *auth.AuditEvent) error
	DayTotals(ctx context.Context, store ids.StoreID, from, to time.Time) (DayTotals, error)
}

// Config identifies this laptop and supplies time and IDs.
type Config struct {
	Store  ids.StoreID
	Device ids.DeviceID
	Now    func() time.Time
	NewID  func() ([16]byte, error)
}

// Summary is what the lists show about a customer's khata.
type Summary struct {
	Balance money.Paise // > 0 owes the shop, < 0 paid in advance
	// OwingSince is when the balance last went from settled to owing; zero
	// when nothing is owed. "Due for 41 days" is measured from here.
	OwingSince  time.Time
	LastEntryAt time.Time
	Entries     int
}

func (s *Summary) add(signed money.Paise, at time.Time) {
	before := s.Balance
	s.Balance += signed
	switch {
	case s.Balance <= 0:
		s.OwingSince = time.Time{}
	case before <= 0:
		s.OwingSince = at
	}
	if at.After(s.LastEntryAt) {
		s.LastEntryAt = at
	}
	s.Entries++
}

// Row is one customer with their summary.
type Row struct {
	Customer
	Summary
}

// OverLimit reports whether the customer owes more than their credit limit.
func (r *Row) OverLimit() bool { return r.CreditLimit > 0 && r.Balance > r.CreditLimit }

// Khata is the live credit book: every customer and their summary in
// memory, written through to the store. Writes are serialised.
type Khata struct {
	cfg   Config
	store Store
	write sync.Mutex
	mu    sync.RWMutex
	rows  map[ids.CustomerID]*Row
}

// Open loads every customer and folds every entry into their summary,
// so cached balances are rebuilt from the entries at each start
// (AGENTS.md §7.1).
func Open(ctx context.Context, store Store, cfg Config) (*Khata, error) {
	if cfg.Now == nil || cfg.NewID == nil || cfg.Store.IsZero() || cfg.Device.IsZero() {
		return nil, errors.New("customers: incomplete config")
	}
	list, err := store.Customers(ctx, cfg.Store)
	if err != nil {
		return nil, fmt.Errorf("load customers: %w", err)
	}
	flows, err := store.Flows(ctx, cfg.Store)
	if err != nil {
		return nil, fmt.Errorf("load entries: %w", err)
	}
	k := &Khata{cfg: cfg, store: store, rows: make(map[ids.CustomerID]*Row, len(list))}
	for i := range list {
		k.rows[list[i].ID] = &Row{Customer: list[i]}
	}
	for i := range flows {
		if r := k.rows[flows[i].Customer]; r != nil {
			r.add(flows[i].Signed, flows[i].At)
		}
	}
	return k, nil
}

// Get returns one customer's row.
func (k *Khata) Get(id ids.CustomerID) (Row, bool) {
	k.mu.RLock()
	defer k.mu.RUnlock()
	r, ok := k.rows[id]
	if !ok {
		return Row{}, false
	}
	return *r, true
}

// Totals is the whole book at a glance.
type Totals struct {
	Due       money.Paise // Σ of positive balances
	Owing     int         // active customers who owe
	Advance   money.Paise // Σ of advances (as a positive amount)
	Active    int
	OverLimit int
}

// Totals sums the book.
func (k *Khata) Totals() Totals {
	k.mu.RLock()
	defer k.mu.RUnlock()
	var t Totals
	for _, r := range k.rows {
		if r.Balance > 0 {
			t.Due += r.Balance
			t.Owing++
		} else if r.Balance < 0 {
			t.Advance -= r.Balance
		}
		if r.Active {
			t.Active++
		}
		if r.OverLimit() {
			t.OverLimit++
		}
	}
	return t
}

// Today returns today's credit given and payments received, where today is
// the calendar day in loc that contains now.
func (k *Khata) Today(ctx context.Context, loc *time.Location) (DayTotals, error) {
	r, err := k.Day(ctx, loc, 0)
	return r.DayTotals, err
}

// DayReport is what the owner reads when closing the shop.
type DayReport struct {
	Date time.Time // midnight starting the day, in the asked location
	DayTotals
	NewCustomers []string // names, in the order they were added
}

// MaxDaysBack is how far back a day report goes.
const MaxDaysBack = 366

// Day reports the calendar day in loc that lies back days before now (0 is
// today). back is kept within 0..MaxDaysBack.
func (k *Khata) Day(ctx context.Context, loc *time.Location, back int) (DayReport, error) {
	back = min(max(back, 0), MaxDaysBack)
	now := k.cfg.Now().In(loc)
	from := time.Date(now.Year(), now.Month(), now.Day()-back, 0, 0, 0, 0, loc)
	to := from.AddDate(0, 0, 1)
	t, err := k.store.DayTotals(ctx, k.cfg.Store, from.UTC(), to.UTC())
	if err != nil {
		return DayReport{}, fmt.Errorf("day totals: %w", err)
	}
	return DayReport{Date: from, DayTotals: t, NewCustomers: k.addedBetween(from, to)}, nil
}

// addedBetween names the customers added in [from, to).
func (k *Khata) addedBetween(from, to time.Time) []string {
	k.mu.RLock()
	defer k.mu.RUnlock()
	var added []*Row
	for _, r := range k.rows {
		if !r.CreatedAt.Before(from) && r.CreatedAt.Before(to) {
			added = append(added, r)
		}
	}
	slices.SortFunc(added, func(a, b *Row) int { return a.CreatedAt.Compare(b.CreatedAt) })
	names := make([]string, len(added))
	for i, r := range added {
		names[i] = r.Name
	}
	return names
}

// Line is one ledger entry as the customer screen shows it.
type Line struct {
	ledger.Record
	ReversedBy ids.EntryID // zero unless a later reversal cancelled it
	Balance    money.Paise // the running balance just after this entry
}

// History returns a customer's entries newest first, with running balances
// and which entries were reversed, and their summary.
func (k *Khata) History(ctx context.Context, id ids.CustomerID) ([]Line, Row, error) {
	row, ok := k.Get(id)
	if !ok {
		return nil, Row{}, ErrNotFound
	}
	recs, err := k.store.Entries(ctx, k.cfg.Store, id)
	if err != nil {
		return nil, Row{}, fmt.Errorf("load entries: %w", err)
	}
	reversedBy := make(map[ids.EntryID]ids.EntryID)
	for i := range recs {
		if recs[i].Kind == ledger.KindReversal {
			reversedBy[recs[i].ReversesEntryID] = recs[i].ID
		}
	}
	lines := make([]Line, len(recs))
	var run money.Paise
	for i := range recs {
		run += recs[i].Signed()
		lines[len(recs)-1-i] = Line{Record: recs[i], ReversedBy: reversedBy[recs[i].ID], Balance: run}
	}
	return lines, row, nil
}

// book loads a customer's entries into a ledger.Book for checking a new
// entry against the history.
func (k *Khata) book(ctx context.Context, id ids.CustomerID) (*ledger.Book, error) {
	recs, err := k.store.Entries(ctx, k.cfg.Store, id)
	if err != nil {
		return nil, fmt.Errorf("load entries: %w", err)
	}
	entries := make([]ledger.Entry, len(recs))
	for i := range recs {
		entries[i] = recs[i].Entry
	}
	b, err := ledger.Load(k.cfg.Store, id, entries)
	if err != nil {
		return nil, fmt.Errorf("load book: %w", err)
	}
	return b, nil
}
