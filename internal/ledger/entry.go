// Package ledger holds the khata rules: append-only credit entries,
// reversals and balances. It is the most important code in the repo
// (AGENTS.md §7.1), so every rule here is enforced again by the database.
package ledger

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// Kind is what an entry records.
type Kind string

// Entry kinds.
const (
	KindUdhaar   Kind = "udhaar"   // credit given: the customer owes more
	KindReceived Kind = "received" // payment received: the customer owes less
	KindOpening  Kind = "opening"  // balance carried over from the paper book
	KindReversal Kind = "reversal" // cancels one earlier entry
)

// Valid reports whether k is a known kind.
func (k Kind) Valid() bool {
	switch k {
	case KindUdhaar, KindReceived, KindOpening, KindReversal:
		return true
	}
	return false
}

// Method is how a payment was received.
type Method string

// Payment methods. Only a KindReceived entry has one; entries saved before
// methods were recorded have none.
const (
	MethodCash Method = "cash"
	MethodUPI  Method = "upi"
)

// Valid reports whether m is a known way of paying.
func (m Method) Valid() bool { return m == MethodCash || m == MethodUPI }

// Direction is +1 when an entry increases what the customer owes and −1 when
// it decreases it.
type Direction int8

// Directions.
const (
	Increase Direction = 1
	Decrease Direction = -1
)

// Valid reports whether d is +1 or −1.
func (d Direction) Valid() bool { return d == Increase || d == Decrease }

// MaxNoteRunes caps notes and reversal reasons.
const MaxNoteRunes = 200

// Errors returned by the ledger. Callers check them with errors.Is.
var (
	ErrMissingID         = errors.New("ledger: entry, store, customer, person or device id missing")
	ErrMethodInvalid     = errors.New("ledger: a payment is cash or UPI, and only a payment has a method")
	ErrKindInvalid       = errors.New("ledger: unknown entry kind")
	ErrDirectionInvalid  = errors.New("ledger: direction doesn't match the entry kind")
	ErrAmountInvalid     = errors.New("ledger: amount must be above zero and at most the per-entry limit")
	ErrNoteTooLong       = errors.New("ledger: note is too long")
	ErrNoteInvalid       = errors.New("ledger: note is not valid text")
	ErrTimeMissing       = errors.New("ledger: entry time missing")
	ErrUseReverse        = errors.New("ledger: reversals are created with Reverse")
	ErrReasonRequired    = errors.New("ledger: a reversal needs a reason")
	ErrNotFound          = errors.New("ledger: entry not found")
	ErrAlreadyReversed   = errors.New("ledger: entry was already reversed")
	ErrReverseReversal   = errors.New("ledger: a reversal can't be reversed")
	ErrWrongBook         = errors.New("ledger: entry belongs to another customer or store")
	ErrDuplicateID       = errors.New("ledger: entry id already used")
	ErrReversalMismatch  = errors.New("ledger: reversal doesn't mirror the entry it reverses")
	ErrReversalReference = errors.New("ledger: only reversals reference another entry")
	ErrUndoExpired       = errors.New("ledger: the undo window has passed; the owner can reverse it")
	ErrUndoNotYours      = errors.New("ledger: only the person who made an entry can undo it")
	ErrOpeningExists     = errors.New("ledger: the customer already has an opening balance")
)

// UndoWindow is how long after saving an entry its maker may undo it
// without the owner: long enough to catch a slip of the finger at the
// counter, short enough that it isn't a way round the owner's reversal.
const UndoWindow = 2 * time.Minute

// Entry is one line in a customer's khata. Entries are never edited or
// deleted; a mistake is corrected by a reversal.
type Entry struct {
	ID              ids.EntryID
	StoreID         ids.StoreID
	CustomerID      ids.CustomerID
	Kind            Kind
	Direction       Direction
	Amount          money.Paise
	ReversesEntryID ids.EntryID // zero unless Kind is KindReversal
	Method          Method      // how a payment came; "" for everything else
	Note            string
	CreatedAt       time.Time // device clock, UTC
	CreatedBy       ids.PersonID
	DeviceID        ids.DeviceID
}

// Signed returns the entry's effect on the balance: direction × amount.
func (e Entry) Signed() money.Paise {
	return money.Paise(e.Direction) * e.Amount
}

// Draft is what a person types for a new udhaar, received or opening entry.
type Draft struct {
	ID         ids.EntryID
	StoreID    ids.StoreID
	CustomerID ids.CustomerID
	Kind       Kind
	// Direction is only read for KindOpening, where a customer may start
	// with money owed (Increase) or an advance paid (Decrease).
	Direction Direction
	Amount    money.Paise
	Method    Method // KindReceived only
	Note      string
	CreatedAt time.Time
	CreatedBy ids.PersonID
	DeviceID  ids.DeviceID
}

// New validates d and returns the entry to append.
func New(d Draft) (Entry, error) {
	dir, err := directionFor(d.Kind, d.Direction)
	if err != nil {
		return Entry{}, err
	}
	e := Entry{
		ID:         d.ID,
		StoreID:    d.StoreID,
		CustomerID: d.CustomerID,
		Kind:       d.Kind,
		Direction:  dir,
		Amount:     d.Amount,
		Method:     d.Method,
		Note:       strings.TrimSpace(d.Note),
		CreatedAt:  d.CreatedAt.UTC(),
		CreatedBy:  d.CreatedBy,
		DeviceID:   d.DeviceID,
	}
	if err := e.validateCommon(); err != nil {
		return Entry{}, err
	}
	return e, nil
}

func directionFor(k Kind, requested Direction) (Direction, error) {
	switch k {
	case KindUdhaar:
		return Increase, nil
	case KindReceived:
		return Decrease, nil
	case KindOpening:
		if !requested.Valid() {
			return 0, ErrDirectionInvalid
		}
		return requested, nil
	case KindReversal:
		return 0, ErrUseReverse
	}
	return 0, ErrKindInvalid
}

// Validate checks every rule a stored or synced entry must satisfy on its
// own. Rules that need the customer's history (reversal targets) are checked
// by Book.Append.
func (e Entry) Validate() error {
	if !e.Kind.Valid() {
		return ErrKindInvalid
	}
	if e.Kind == KindReversal {
		if e.ReversesEntryID.IsZero() || !e.Direction.Valid() {
			return ErrReversalMismatch
		}
		if strings.TrimSpace(e.Note) == "" {
			return ErrReasonRequired
		}
	} else {
		if !e.ReversesEntryID.IsZero() {
			return ErrReversalReference
		}
		dir, err := directionFor(e.Kind, e.Direction)
		if err != nil {
			return err
		}
		if dir != e.Direction {
			return ErrDirectionInvalid
		}
	}
	return e.validateCommon()
}

func (e Entry) validateCommon() error {
	if e.ID.IsZero() || e.StoreID.IsZero() || e.CustomerID.IsZero() ||
		e.CreatedBy.IsZero() || e.DeviceID.IsZero() {
		return ErrMissingID
	}
	if e.Amount <= 0 || e.Amount > money.MaxEntry {
		return ErrAmountInvalid
	}
	if e.Method != "" && (e.Kind != KindReceived || !e.Method.Valid()) {
		return ErrMethodInvalid
	}
	if !utf8.ValidString(e.Note) || strings.ContainsRune(e.Note, 0) {
		return ErrNoteInvalid
	}
	if utf8.RuneCountInString(e.Note) > MaxNoteRunes {
		return ErrNoteTooLong
	}
	if e.CreatedAt.IsZero() {
		return ErrTimeMissing
	}
	return nil
}

// Balance returns what the customer owes: Σ direction × amount. A negative
// balance means the customer has paid in advance.
func Balance(entries []Entry) money.Paise {
	var sum money.Paise
	for i := range entries {
		sum += entries[i].Signed()
	}
	return sum
}

// Record is a stored entry with its sync state.
type Record struct {
	Entry
	InCloud bool // the server has acknowledged it
}
