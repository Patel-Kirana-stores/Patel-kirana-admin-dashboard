// Package customers is the khata (PRD F3): the shop's credit customers,
// their balances and the flows that add, undo and reverse entries. The
// entry rules themselves live in internal/ledger; this package keeps every
// customer's balance in memory, always equal to the sum of their entries.
package customers

import (
	"errors"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// Field limits. The database allows more; these keep lists readable.
const (
	MaxNameRunes = 60
	MaxNoteRunes = 100
)

// Field names in the customer and entry forms.
const (
	FieldName   = "name"
	FieldPhone  = "phone"
	FieldNote   = "note"
	FieldLimit  = "limit"
	FieldAmount = "amount"
	FieldMethod = "method"
	FieldReason = "reason"
)

// Customer errors.
var (
	ErrPhoneInvalid  = errors.New("customers: not a 10-digit Indian mobile number")
	ErrPhoneTaken    = errors.New("customers: another customer has this phone number")
	ErrNotFound      = errors.New("customers: customer not found")
	ErrInactive      = errors.New("customers: customer was removed")
	ErrHasBalance    = errors.New("customers: settle the balance before removing the customer")
	ErrMethodNeeded  = errors.New("customers: say whether the payment was cash or UPI")
	ErrAmountZero    = errors.New("customers: amount must be above zero")
	ErrKindInvalid   = errors.New("customers: entries are udhaar or received")
	ErrEntryNotFound = errors.New("customers: entry not found")
)

// Customer is someone who may buy on credit.
type Customer struct {
	ID          ids.CustomerID
	StoreID     ids.StoreID
	Name        string
	Phone       string // 10 digits, or empty
	Note        string // nickname, locality
	CreditLimit money.Paise
	Active      bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Input is a customer as typed in the form. Amounts are text so parsing
// and its errors stay in Go.
type Input struct {
	Name        string
	Phone       string
	Note        string
	CreditLimit string // empty or 0 = no limit
	// ConfirmSimilar says the person saw the customers with a similar name
	// (Similar) and is adding someone different. Only Add reads it.
	ConfirmSimilar bool
}

// parse validates every field and returns all problems together.
func (in *Input) parse() (Customer, error) {
	var (
		c    Customer
		errs field.Errors
		err  error
	)
	c.Name, err = field.Text(in.Name, MaxNameRunes, true)
	errs.Add(FieldName, err)
	c.Phone, err = NormalizePhone(in.Phone)
	errs.Add(FieldPhone, err)
	c.Note, err = field.Text(in.Note, MaxNoteRunes, false)
	errs.Add(FieldNote, err)
	if s := strings.TrimSpace(in.CreditLimit); s != "" {
		c.CreditLimit, err = money.Parse(s)
		errs.Add(FieldLimit, err)
	}
	return c, errs.Err()
}

// NormalizePhone reads an Indian mobile number in the ways people write
// it (+91 98765 43210, 098765-43210, 9876543210) and returns its 10 digits.
// Empty stays empty: a phone number is optional.
func NormalizePhone(s string) (string, error) {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '(' || r == ')' || r == '.':
		case r == '+' && b.Len() == 0:
		default:
			return "", ErrPhoneInvalid
		}
	}
	d := b.String()
	switch {
	case d == "":
		return "", nil
	case len(d) == 12 && strings.HasPrefix(d, "91"):
		d = d[2:]
	case len(d) == 11 && strings.HasPrefix(d, "0"):
		d = d[1:]
	}
	if len(d) != 10 || d[0] < '6' {
		return "", ErrPhoneInvalid
	}
	return d, nil
}
