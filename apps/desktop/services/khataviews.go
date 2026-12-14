package services

import (
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// kolkata is India Standard Time. India has no daylight saving, so a fixed
// zone is exact and needs no time zone database on the laptop.
var kolkata = time.FixedZone("IST", 5*3600+30*60)

// Balance states the UI colours differently.
const (
	StateDue     = "due"     // owes the shop
	StateAdvance = "advance" // paid ahead
	StateClear   = "clear"   // nothing owed
)

// CustomerRow is one line of the customer list.
type CustomerRow struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Note      string `json:"note"`
	Balance   string `json:"balance"` // "₹1,240", always positive; State says which way
	State     string `json:"state"`
	DueDays   int    `json:"dueDays"` // whole days owing, when State is due
	OverLimit bool   `json:"overLimit"`
	Limit     string `json:"limit"` // "" when none
	Active    bool   `json:"active"`
}

func customerRowOf(r *customers.Row, now time.Time) CustomerRow {
	out := CustomerRow{
		ID: r.ID.String(), Name: r.Name, Phone: r.Phone, Note: r.Note,
		Balance: abs(r.Balance).String(), State: stateOf(r.Balance),
		OverLimit: r.OverLimit(), Active: r.Active,
	}
	if r.CreditLimit > 0 {
		out.Limit = r.CreditLimit.String()
	}
	if r.Balance > 0 && !r.OwingSince.IsZero() {
		out.DueDays = daysBetween(r.OwingSince, now)
	}
	return out
}

// daysBetween counts calendar days in India between two moments, so credit
// given last night is "1 day" this morning.
func daysBetween(from, to time.Time) int {
	f := from.In(kolkata)
	t := to.In(kolkata)
	fd := time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, time.UTC)
	td := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return max(0, int(td.Sub(fd)/(24*time.Hour)))
}

func stateOf(b money.Paise) string {
	switch {
	case b > 0:
		return StateDue
	case b < 0:
		return StateAdvance
	default:
		return StateClear
	}
}

func abs(p money.Paise) money.Paise {
	if p < 0 {
		return -p
	}
	return p
}

// CustomerForm is a customer as the form edits it.
type CustomerForm struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Note  string `json:"note"`
	Limit string `json:"limit"` // plain rupees, "" for none
	// ConfirmSimilar: the person saw the similar names and is adding a
	// different customer (RuleSimilarName otherwise).
	ConfirmSimilar bool `json:"confirmSimilar"`
}

func (f *CustomerForm) input() customers.Input {
	return customers.Input{Name: f.Name, Phone: f.Phone, Note: f.Note, CreditLimit: f.Limit, ConfirmSimilar: f.ConfirmSimilar}
}

func customerFormOf(c *customers.Customer) CustomerForm {
	return CustomerForm{Name: c.Name, Phone: c.Phone, Note: c.Note, Limit: plain(c.CreditLimit)}
}

// LedgerLine is one entry in a customer's ledger, newest first.
type LedgerLine struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Method     string `json:"method"` // cash | upi for a payment, else ""
	At         string `json:"at"`     // UTC, RFC 3339; the UI shows it in IST
	Amount     string `json:"amount"`
	Increase   bool   `json:"increase"` // adds to what the customer owes
	Note       string `json:"note"`
	By         string `json:"by"`
	InCloud    bool   `json:"inCloud"`
	Messaged   bool   `json:"messaged"` // opened in WhatsApp from this laptop
	Reversed   bool   `json:"reversed"`
	Reverses   string `json:"reverses"` // for a reversal: the entry it cancels
	Balance    string `json:"balance"`  // running balance after this entry
	State      string `json:"state"`
	CanUndo    bool   `json:"canUndo"`
	CanReverse bool   `json:"canReverse"`
}

func lineOf(l *customers.Line, people map[ids.PersonID]string, actor auth.Actor, now time.Time) LedgerLine {
	out := LedgerLine{
		ID: l.ID.String(), Kind: string(l.Kind), Method: string(l.Method), At: l.CreatedAt.UTC().Format(time.RFC3339),
		Amount: l.Amount.String(), Increase: l.Direction == ledger.Increase, Note: l.Note,
		By: people[l.CreatedBy], InCloud: l.InCloud, Reversed: !l.ReversedBy.IsZero(),
		Balance: abs(l.Balance).String(), State: stateOf(l.Balance),
	}
	if l.Kind == ledger.KindReversal {
		out.Reverses = l.ReversesEntryID.String()
		return out
	}
	if !out.Reversed {
		out.CanReverse = true
		age := now.Sub(l.CreatedAt)
		out.CanUndo = l.CreatedBy == actor.Person && age >= 0 && age <= ledger.UndoWindow
	}
	return out
}

// CustomerDetail is everything the customer pane shows.
type CustomerDetail struct {
	Row        CustomerRow  `json:"row"`
	Form       CustomerForm `json:"form"`
	Lines      []LedgerLine `json:"lines"`
	TotalLines int          `json:"totalLines"`
	HasOpening bool         `json:"hasOpening"`
	Since      string       `json:"since"` // when the customer was added, UTC RFC 3339
}

// KhataMetrics is the strip above the customer list.
type KhataMetrics struct {
	Due           string `json:"due"`
	Owing         int    `json:"owing"`
	GivenToday    string `json:"givenToday"`
	GivenCount    int    `json:"givenCount"`
	ReceivedToday string `json:"receivedToday"`
	ReceivedCount int    `json:"receivedCount"`
	ReceivedCash  string `json:"receivedCash"`
	ReceivedUPI   string `json:"receivedUpi"`
	Customers     int    `json:"customers"`
	OverLimit     int    `json:"overLimit"`
}

// EntryForm is a quick entry as typed.
type EntryForm struct {
	CustomerID string `json:"customerId"`
	Kind       string `json:"kind"` // udhaar | received
	Amount     string `json:"amount"`
	Note       string `json:"note"`
	Method     string `json:"method"` // cash | upi, for a payment
	// EntryID is the ID Check handed out for this review ("" lets Go pick
	// one). Confirmed: the person saw the warnings and chose to save.
	EntryID   string `json:"entryId"`
	Confirmed bool   `json:"confirmed"`
}

// EntrySaved is what the UI needs after a khata write: the new state of
// the customer and enough to word the toast.
type EntrySaved struct {
	EntryID   string         `json:"entryId"`
	Kind      string         `json:"kind"`
	Amount    string         `json:"amount"`
	Customer  CustomerDetail `json:"customer"`
	OverLimit bool           `json:"overLimit"`
	CanUndo   bool           `json:"canUndo"`
	Replayed  bool           `json:"replayed"` // it was already saved; nothing new was written
}

// EntryCheck is an entry as Go read it, before saving: who, what, the
// balance before and after, and the warnings to confirm.
type EntryCheck struct {
	Customer    CustomerRow    `json:"customer"`
	Kind        string         `json:"kind"`
	Amount      string         `json:"amount"` // "₹1,200"
	Paise       int64          `json:"paise"`  // the same amount, for "one thousand two hundred rupees"
	Note        string         `json:"note"`
	Before      string         `json:"before"` // always positive; the states say which way
	BeforeState string         `json:"beforeState"`
	After       string         `json:"after"`
	AfterState  string         `json:"afterState"`
	Warnings    []EntryWarning `json:"warnings"`
	EntryID     string         `json:"entryId"` // save with this: saving it twice saves once
}

// EntryWarning is one reason to look twice before saving.
type EntryWarning struct {
	Code    string `json:"code"`    // customers.WarningCode
	Minutes int    `json:"minutes"` // duplicate: whole minutes ago
	By      string `json:"by"`      // duplicate: who made it
	Typical string `json:"typical"` // unusual: the customer's usual amount
	Limit   string `json:"limit"`   // over_limit
	Advance string `json:"advance"` // advance: what the shop would then hold
}

func entryCheckOf(c *customers.Check, kind string, id ids.EntryID, people map[ids.PersonID]string, now time.Time) EntryCheck {
	out := EntryCheck{
		Customer: customerRowOf(&c.Row, now), Kind: kind, Amount: c.Amount.String(), Paise: int64(c.Amount),
		Note: c.Note, Before: abs(c.Row.Balance).String(), BeforeState: stateOf(c.Row.Balance),
		After: abs(c.After).String(), AfterState: stateOf(c.After),
		Warnings: make([]EntryWarning, len(c.Warnings)), EntryID: id.String(),
	}
	for i, w := range c.Warnings {
		ew := EntryWarning{Code: string(w.Code), Minutes: int(w.Ago / time.Minute), By: people[w.By]}
		if w.Typical > 0 {
			ew.Typical = w.Typical.String()
		}
		if w.Limit > 0 {
			ew.Limit = w.Limit.String()
		}
		if w.Advance > 0 {
			ew.Advance = w.Advance.String()
		}
		out.Warnings[i] = ew
	}
	return out
}
