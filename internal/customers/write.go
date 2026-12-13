package customers

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// Audit events written with khata changes (AGENTS.md §10).
const (
	EventReversed = "entry_reversed"
	EventUndone   = "entry_undone"
)

// UndoReason is the note an undo carries, since the person gave none.
const UndoReason = "Undone right after saving"

// Add creates a customer. Helpers may add customers (PRD §3); setting a
// credit limit is the owner's call.
func (k *Khata) Add(ctx context.Context, actor auth.Actor, in Input) (Row, error) {
	c, err := k.validate(in, ids.CustomerID{}, true)
	if err != nil {
		return Row{}, err
	}
	if c.CreditLimit > 0 {
		if err := actor.RequireOwner(); err != nil {
			return Row{}, err
		}
	}
	raw, err := k.cfg.NewID()
	if err != nil {
		return Row{}, fmt.Errorf("new customer id: %w", err)
	}
	now := k.cfg.Now().UTC()
	c.ID, c.StoreID, c.Active, c.CreatedAt, c.UpdatedAt = ids.CustomerID(raw), k.cfg.Store, true, now, now
	k.write.Lock()
	defer k.write.Unlock()
	// Checked again under the write lock: another save may have taken it.
	if err := k.checkPhone(c.Phone, c.ID); err != nil {
		return Row{}, err
	}
	if len(k.Similar(c.Name, c.ID)) > 0 {
		if !in.ConfirmSimilar {
			return Row{}, ErrSimilarName
		}
		if c.Note == "" {
			return Row{}, field.Errors{{Field: FieldNote, Err: ErrNoteNeeded}}
		}
	}
	if err := k.save(ctx, actor, c); err != nil {
		return Row{}, err
	}
	k.mu.Lock()
	k.rows[c.ID] = &Row{Customer: c}
	k.mu.Unlock()
	return Row{Customer: c}, nil
}

// Update changes a customer's details. Only the owner may.
func (k *Khata) Update(ctx context.Context, actor auth.Actor, id ids.CustomerID, in Input) (Row, error) {
	if err := actor.RequireOwner(); err != nil {
		return Row{}, err
	}
	k.write.Lock()
	defer k.write.Unlock()
	row, ok := k.Get(id)
	if !ok {
		return Row{}, ErrNotFound
	}
	next, err := k.validate(in, id, row.Active)
	if err != nil {
		return Row{}, err
	}
	c := row.Customer
	c.Name, c.Phone, c.Note, c.CreditLimit = next.Name, next.Phone, next.Note, next.CreditLimit
	c.UpdatedAt = k.cfg.Now().UTC()
	return k.commit(ctx, actor, c)
}

// SetActive removes a customer from the lists, or brings them back. A
// customer who owes money or has an advance can't be removed: the money
// would vanish from the dues list. Entries are never deleted.
func (k *Khata) SetActive(ctx context.Context, actor auth.Actor, id ids.CustomerID, active bool) (Row, error) {
	if err := actor.RequireOwner(); err != nil {
		return Row{}, err
	}
	k.write.Lock()
	defer k.write.Unlock()
	row, ok := k.Get(id)
	if !ok {
		return Row{}, ErrNotFound
	}
	if row.Active == active {
		return row, nil
	}
	if !active && row.Balance != 0 {
		return Row{}, ErrHasBalance
	}
	if active {
		if err := k.checkPhone(row.Phone, id); err != nil {
			return Row{}, err
		}
	}
	c := row.Customer
	c.Active = active
	c.UpdatedAt = k.cfg.Now().UTC()
	return k.commit(ctx, actor, c)
}

func (k *Khata) commit(ctx context.Context, actor auth.Actor, c Customer) (Row, error) {
	if err := k.save(ctx, actor, c); err != nil {
		return Row{}, err
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	r := k.rows[c.ID]
	r.Customer = c
	return *r, nil
}

func (k *Khata) save(ctx context.Context, actor auth.Actor, c Customer) error {
	op, err := k.cfg.NewID()
	if err != nil {
		return fmt.Errorf("new op id: %w", err)
	}
	if err := k.store.SaveCustomer(ctx, Change{Customer: c, By: actor.Person, Op: ids.OpID(op), Device: k.cfg.Device}); err != nil {
		return fmt.Errorf("save customer %s: %w", c.ID, err)
	}
	return nil
}

// validate parses the form and adds a taken phone number to the other
// field errors, so the person sees every problem at once.
func (k *Khata) validate(in Input, self ids.CustomerID, active bool) (Customer, error) {
	c, err := in.parse()
	var errs field.Errors
	if err != nil && !errors.As(err, &errs) {
		return Customer{}, err
	}
	phoneOK := true
	for _, e := range errs {
		phoneOK = phoneOK && e.Field != FieldPhone
	}
	if phoneOK && active {
		if perr := k.checkPhone(c.Phone, self); perr != nil {
			errs.Add(FieldPhone, ErrPhoneTaken)
		}
	}
	if err := errs.Err(); err != nil {
		return Customer{}, err
	}
	return c, nil
}

// checkPhone refuses a phone number another active customer already has.
func (k *Khata) checkPhone(phone string, self ids.CustomerID) error {
	if phone == "" {
		return nil
	}
	k.mu.RLock()
	defer k.mu.RUnlock()
	for id, r := range k.rows {
		if id != self && r.Active && r.Phone == phone {
			return field.Errors{{Field: FieldPhone, Err: ErrPhoneTaken}}
		}
	}
	return nil
}

// EntryInput is a quick entry as typed at the counter.
type EntryInput struct {
	Customer ids.CustomerID
	Kind     ledger.Kind // udhaar or received
	Amount   string
	Note     string
	// Method is how a payment came in; required for one, ignored for udhaar.
	Method ledger.Method
	// ID, when set, is the entry's ID, chosen when the person opened the
	// review. Saving the same ID twice saves once: a double Enter, a retry
	// after a slow disk or a second click can never make two entries.
	ID ids.EntryID
	// Confirmed says the person saw the warnings and chose to save anyway.
	Confirmed bool
}

// Saved is the result of a khata write: the entry and the customer after it.
type Saved struct {
	Entry ledger.Entry
	Row   Row
	// Replayed is true when an entry with this ID already existed; nothing
	// new was written.
	Replayed bool
}

// AddEntry records credit given or a payment received (PRD F3). Anyone
// signed in may. An entry with warnings (CheckEntry) needs Confirmed.
func (k *Khata) AddEntry(ctx context.Context, actor auth.Actor, in EntryInput) (Saved, error) {
	if in.Kind != ledger.KindUdhaar && in.Kind != ledger.KindReceived {
		return Saved{}, ErrKindInvalid
	}
	amount, note, err := parseEntry(in.Amount, in.Note)
	method := ledger.Method("")
	if in.Kind == ledger.KindReceived {
		method = in.Method
		if !method.Valid() {
			var errs field.Errors
			errors.As(err, &errs)
			errs.Add(FieldMethod, ErrMethodNeeded)
			err = errs.Err()
		}
	}
	if err != nil {
		return Saved{}, err
	}
	return k.appendWith(ctx, in.Customer, in.ID, func(b *ledger.Book, id ids.EntryID) (ledger.Entry, *auth.AuditEvent, error) {
		row, _ := k.Get(in.Customer) // present: appendWith checked it under the write lock
		if c := k.check(row, b, in.Kind, amount, note); len(c.Warnings) > 0 && !in.Confirmed {
			return ledger.Entry{}, nil, ErrNeedsConfirm
		}
		e, err := ledger.New(ledger.Draft{
			ID: id, StoreID: k.cfg.Store, CustomerID: in.Customer, Kind: in.Kind, Amount: amount, Note: note,
			Method: method, CreatedAt: k.cfg.Now(), CreatedBy: actor.Person, DeviceID: k.cfg.Device,
		})
		return e, nil, err
	})
}

// AddOpening carries a customer's balance over from the paper book: what
// they owed (Increase) or had paid in advance (Decrease). Owner only, once
// per customer unless the first was reversed.
func (k *Khata) AddOpening(ctx context.Context, actor auth.Actor, customer ids.CustomerID, dir ledger.Direction, amountText, noteText string) (Saved, error) {
	if err := actor.RequireOwner(); err != nil {
		return Saved{}, err
	}
	amount, note, err := parseEntry(amountText, noteText)
	if err != nil {
		return Saved{}, err
	}
	return k.append(ctx, customer, func(b *ledger.Book, id ids.EntryID) (ledger.Entry, *auth.AuditEvent, error) {
		if b.HasOpening() {
			return ledger.Entry{}, nil, ledger.ErrOpeningExists
		}
		e, err := ledger.New(ledger.Draft{
			ID: id, StoreID: k.cfg.Store, CustomerID: customer, Kind: ledger.KindOpening, Direction: dir,
			Amount: amount, Note: note, CreatedAt: k.cfg.Now(), CreatedBy: actor.Person, DeviceID: k.cfg.Device,
		})
		return e, nil, err
	})
}

// Reverse cancels an entry with an opposite one (PRD F3). The actor must be
// the owner: a helper's request is approved with the owner's PIN first, and
// the owner is then the actor.
func (k *Khata) Reverse(ctx context.Context, actor auth.Actor, customer ids.CustomerID, entry ids.EntryID, reason string) (Saved, error) {
	if err := actor.RequireOwner(); err != nil {
		return Saved{}, err
	}
	reason, err := field.Text(reason, ledger.MaxNoteRunes, true)
	if err != nil {
		return Saved{}, field.Errors{{Field: FieldReason, Err: err}}
	}
	return k.reverse(ctx, actor, customer, entry, reason, false)
}

// Undo takes back an entry the signed-in person saved moments ago
// (ledger.UndoWindow) without asking for a reason or PIN: the fix for a
// slip of the finger, open to helpers too because they make most entries.
// Only the maker may undo, only within the window, and both entries stay
// in the book with an audit row, so nothing can be quietly cancelled;
// anything older needs the owner's reversal.
func (k *Khata) Undo(ctx context.Context, actor auth.Actor, customer ids.CustomerID, entry ids.EntryID) (Saved, error) {
	return k.reverse(ctx, actor, customer, entry, UndoReason, true)
}

func (k *Khata) reverse(ctx context.Context, actor auth.Actor, customer ids.CustomerID, entry ids.EntryID, reason string, undo bool) (Saved, error) {
	event := EventReversed
	if undo {
		event = EventUndone
	}
	return k.append(ctx, customer, func(b *ledger.Book, id ids.EntryID) (ledger.Entry, *auth.AuditEvent, error) {
		if _, ok := b.Entry(entry); !ok {
			return ledger.Entry{}, nil, ErrEntryNotFound
		}
		now := k.cfg.Now()
		e, err := b.Reverse(ledger.ReversalDraft{
			ID: id, Original: entry, Reason: reason, CreatedAt: now, CreatedBy: actor.Person,
			Role: actor.Role, DeviceID: k.cfg.Device, Undo: undo,
		})
		if err != nil {
			return ledger.Entry{}, nil, err
		}
		aid, err := k.cfg.NewID()
		if err != nil {
			return ledger.Entry{}, nil, fmt.Errorf("new audit id: %w", err)
		}
		return e, &auth.AuditEvent{
			ID: ids.AuditID(aid), StoreID: k.cfg.Store, At: now.UTC(), Person: actor.Person,
			Event: event, Detail: "entry " + entry.String(),
		}, nil
	})
}

// build makes the entry to append, given the customer's book and its ID.
type build func(b *ledger.Book, id ids.EntryID) (ledger.Entry, *auth.AuditEvent, error)

// append is the one path every khata entry takes: check the customer,
// check the entry against their history, save entry + outbox (+ audit) in
// one transaction, then update the cached summary.
func (k *Khata) append(ctx context.Context, customer ids.CustomerID, fn build) (Saved, error) {
	return k.appendWith(ctx, customer, ids.EntryID{}, fn)
}

// appendWith is append with an entry ID chosen in advance; an entry that
// already has that ID is returned as it is (Saved.Replayed).
func (k *Khata) appendWith(ctx context.Context, customer ids.CustomerID, id ids.EntryID, fn build) (Saved, error) {
	k.write.Lock()
	defer k.write.Unlock()
	row, ok := k.Get(customer)
	if !ok {
		return Saved{}, ErrNotFound
	}
	b, err := k.book(ctx, customer)
	if err != nil {
		return Saved{}, err
	}
	if !id.IsZero() {
		if prev, found := b.Entry(id); found {
			return Saved{Entry: prev, Row: row, Replayed: true}, nil
		}
	}
	if !row.Active {
		return Saved{}, ErrInactive
	}
	if id.IsZero() {
		raw, err := k.cfg.NewID()
		if err != nil {
			return Saved{}, fmt.Errorf("new entry id: %w", err)
		}
		id = ids.EntryID(raw)
	}
	e, audit, err := fn(b, id)
	if err != nil {
		return Saved{}, err
	}
	op, err := k.cfg.NewID()
	if err != nil {
		return Saved{}, fmt.Errorf("new op id: %w", err)
	}
	if err := k.store.AppendEntryAudited(ctx, e, ids.OpID(op), audit); err != nil {
		return Saved{}, fmt.Errorf("append entry: %w", err)
	}
	k.mu.Lock()
	r := k.rows[customer]
	r.add(e.Signed(), e.CreatedAt)
	out := *r
	k.mu.Unlock()
	return Saved{Entry: e, Row: out}, nil
}

func parseEntry(amountText, noteText string) (money.Paise, string, error) {
	var errs field.Errors
	amount, err := parseAmount(amountText)
	errs.Add(FieldAmount, err)
	note, err := field.Text(noteText, ledger.MaxNoteRunes, false)
	errs.Add(FieldNote, err)
	return amount, note, errs.Err()
}

func parseAmount(s string) (money.Paise, error) {
	if strings.TrimSpace(s) == "" {
		return 0, field.ErrRequired
	}
	a, err := money.Parse(s)
	if err != nil {
		return 0, err
	}
	if a == 0 {
		return 0, ErrAmountZero
	}
	return a, nil
}
