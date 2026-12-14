package ledger

import (
	"fmt"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// Book is one customer's khata in memory. It checks each new entry against
// the history (duplicate IDs, reversal targets) and keeps a running balance
// that always equals Balance(entries).
type Book struct {
	store      ids.StoreID
	customer   ids.CustomerID
	entries    []Entry
	index      map[ids.EntryID]int
	reversedBy map[ids.EntryID]ids.EntryID
	balance    money.Paise
}

// NewBook returns an empty book for one customer of one store.
func NewBook(store ids.StoreID, customer ids.CustomerID) *Book {
	return &Book{
		store:      store,
		customer:   customer,
		index:      make(map[ids.EntryID]int),
		reversedBy: make(map[ids.EntryID]ids.EntryID),
	}
}

// Load builds a book from stored entries in the order they were appended.
func Load(store ids.StoreID, customer ids.CustomerID, entries []Entry) (*Book, error) {
	b := NewBook(store, customer)
	b.entries = make([]Entry, 0, len(entries))
	for i := range entries {
		if err := b.Append(entries[i]); err != nil {
			return nil, fmt.Errorf("load entry %s: %w", entries[i].ID, err)
		}
	}
	return b, nil
}

// Append adds e after checking it on its own and against the history.
func (b *Book) Append(e Entry) error {
	if err := e.Validate(); err != nil {
		return err
	}
	if e.StoreID != b.store || e.CustomerID != b.customer {
		return ErrWrongBook
	}
	if _, dup := b.index[e.ID]; dup {
		return ErrDuplicateID
	}
	if e.Kind == KindReversal {
		if err := b.checkReversal(e); err != nil {
			return err
		}
		b.reversedBy[e.ReversesEntryID] = e.ID
	}
	b.index[e.ID] = len(b.entries)
	b.entries = append(b.entries, e)
	b.balance += e.Signed()
	return nil
}

func (b *Book) checkReversal(e Entry) error {
	i, ok := b.index[e.ReversesEntryID]
	if !ok {
		return ErrNotFound
	}
	target := b.entries[i]
	if target.Kind == KindReversal {
		return ErrReverseReversal
	}
	if _, done := b.reversedBy[target.ID]; done {
		return ErrAlreadyReversed
	}
	if e.Direction != -target.Direction || e.Amount != target.Amount {
		return ErrReversalMismatch
	}
	return nil
}

// ReversalDraft is the owner's request to cancel one entry.
type ReversalDraft struct {
	ID        ids.EntryID
	Original  ids.EntryID
	Reason    string
	CreatedAt time.Time
	CreatedBy ids.PersonID
	Role      auth.Role // role of CreatedBy; only the owner may reverse
	DeviceID  ids.DeviceID
	// Undo marks the maker taking back their own entry within UndoWindow;
	// it needs no owner, but nothing else about the reversal changes.
	Undo bool
}

// Reverse appends an entry that cancels d.Original exactly: same amount,
// opposite direction, linked to it, with the reason as its note.
func (b *Book) Reverse(d ReversalDraft) (Entry, error) {
	if !d.Undo {
		if err := auth.RequireOwner(d.Role); err != nil {
			return Entry{}, err
		}
	}
	reason := strings.TrimSpace(d.Reason)
	if reason == "" {
		return Entry{}, ErrReasonRequired
	}
	i, ok := b.index[d.Original]
	if !ok {
		return Entry{}, ErrNotFound
	}
	target := b.entries[i]
	if d.Undo {
		if target.CreatedBy != d.CreatedBy {
			return Entry{}, ErrUndoNotYours
		}
		if age := d.CreatedAt.Sub(target.CreatedAt); age < 0 || age > UndoWindow {
			return Entry{}, ErrUndoExpired
		}
	}
	e := Entry{
		ID:              d.ID,
		StoreID:         b.store,
		CustomerID:      b.customer,
		Kind:            KindReversal,
		Direction:       -target.Direction,
		Amount:          target.Amount,
		ReversesEntryID: target.ID,
		Note:            reason,
		CreatedAt:       d.CreatedAt.UTC(),
		CreatedBy:       d.CreatedBy,
		DeviceID:        d.DeviceID,
	}
	if err := b.Append(e); err != nil {
		return Entry{}, err
	}
	return e, nil
}

// HasOpening reports whether the customer has an opening balance that
// hasn't been reversed. A customer gets at most one: the paper book is
// carried over once (PRD F3).
func (b *Book) HasOpening() bool {
	for i := range b.entries {
		e := &b.entries[i]
		if e.Kind != KindOpening {
			continue
		}
		if _, reversed := b.reversedBy[e.ID]; !reversed {
			return true
		}
	}
	return false
}

// Entry returns the entry with id, if the book has it.
func (b *Book) Entry(id ids.EntryID) (Entry, bool) {
	i, ok := b.index[id]
	if !ok {
		return Entry{}, false
	}
	return b.entries[i], true
}

// Balance is what the customer owes now.
func (b *Book) Balance() money.Paise { return b.balance }

// Entries returns a copy of the entries in the order they were appended.
func (b *Book) Entries() []Entry {
	out := make([]Entry, len(b.entries))
	copy(out, b.entries)
	return out
}

// ReversedBy returns the reversal that cancelled id, if there is one.
func (b *Book) ReversedBy(id ids.EntryID) (ids.EntryID, bool) {
	r, ok := b.reversedBy[id]
	return r, ok
}
