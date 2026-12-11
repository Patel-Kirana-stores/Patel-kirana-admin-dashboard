// Package services holds the Wails services: the only Go the UI can call.
// Each method is thin (validate → call internal → map errors) and returns
// errors as stable codes, never raw messages (AGENTS.md §5.3).
package services

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// Code is a stable error code the UI turns into a message from en.ts.
type Code string

// Error codes sent to the UI.
const (
	CodeStorageUnavailable Code = "storage_unavailable"
	CodeInternal           Code = "internal"
	CodeValidation         Code = "validation"
	CodeForbidden          Code = "forbidden"
	CodeNotFound           Code = "not_found"
	CodeImport             Code = "import"
	CodeLocked             Code = "locked"     // nobody is signed in: show the unlock screen
	CodeWrongPIN           Code = "wrong_pin"  // a PIN typed to unlock or approve was wrong
	CodePINLocked          Code = "pin_locked" // too many wrong PINs; Wait says for how long
	CodeRule               Code = "rule"       // a business rule said no; Rule says which
)

// Rules a person can run into; the UI explains each one.
const (
	RuleHasBalance      = "has_balance"
	RuleCustomerRemoved = "customer_removed"
	RuleUndoExpired     = "undo_expired"
	RuleUndoNotYours    = "undo_not_yours"
	RuleAlreadyReversed = "already_reversed"
	RuleReverseReversal = "reverse_reversal"
	RuleOpeningExists   = "opening_exists"
	RuleLastOwner       = "last_owner"
	RuleSelf            = "self"
	RuleSetupDone       = "setup_done"
	RulePersonInactive  = "person_inactive"
	RuleNoPIN           = "no_pin"
	RuleNeedsConfirm    = "needs_confirm" // an entry with warnings was not confirmed
	RuleSimilarName     = "similar_name"  // a customer with a similar name exists
)

// FieldIssue is one invalid field: which, and a code the UI turns into a
// message under that field.
type FieldIssue struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

// Error is an error the UI may see. Only its public fields cross into
// JavaScript; the cause stays in Go for the log.
type Error struct {
	Code   Code
	Fields []FieldIssue // CodeValidation
	Import string       // CodeImport: catalog.ImportErrorCode
	Line   int          // CodeImport, when known
	Column string       // CodeImport, when known
	Rule   string       // CodeRule
	Wait   int          // CodePINLocked: seconds until the next try
	err    error
}

func (e *Error) Error() string { return string(e.Code) }

// Unwrap exposes the cause to errors.Is/As in Go.
func (e *Error) Unwrap() error { return e.err }

func fail(code Code, cause error) error { return &Error{Code: code, err: cause} }

// wire is the JSON shape of an Error.
type wire struct {
	Code   Code         `json:"code"`
	Fields []FieldIssue `json:"fields,omitempty"`
	Import string       `json:"import,omitempty"`
	Line   int          `json:"line,omitempty"`
	Column string       `json:"column,omitempty"`
	Rule   string       `json:"rule,omitempty"`
	Wait   int          `json:"wait,omitempty"`
}

// MarshalError is passed to Wails as Options.MarshalError so that every
// error reaching the UI is a code with optional field and line details,
// and nothing else: no messages, paths or SQL. Unknown errors become
// "internal".
func MarshalError(err error) []byte {
	w := wire{Code: CodeInternal}
	var e *Error
	if errors.As(err, &e) {
		w = wire{Code: e.Code, Fields: e.Fields, Import: e.Import, Line: e.Line, Column: e.Column, Rule: e.Rule, Wait: e.Wait}
	}
	b, mErr := json.Marshal(w)
	if mErr != nil {
		return []byte(`{"code":"internal"}`)
	}
	return b
}

// domainError maps an error from internal/* to what the UI may see. It is
// nil for errors with no user meaning (storage, bugs); the caller logs
// those and reports CodeStorageUnavailable.
func domainError(err error, now time.Time) *Error {
	var fe field.Errors
	var ie *catalog.ImportError
	var le *auth.LockedError
	switch {
	case errors.Is(err, errLocked):
		return &Error{Code: CodeLocked, err: err}
	case errors.As(err, &le):
		return &Error{Code: CodePINLocked, Wait: int(le.Wait(now) / time.Second), err: err}
	// Field errors come before the sentinels they may wrap: a wrong
	// "current PIN" belongs under its field, not in a dialog.
	case errors.As(err, &fe):
		issues := make([]FieldIssue, len(fe))
		for i, f := range fe {
			issues[i] = FieldIssue{Field: f.Field, Code: fieldCode(f.Err)}
		}
		return &Error{Code: CodeValidation, Fields: issues, err: err}
	case errors.Is(err, auth.ErrWrongPIN):
		return &Error{Code: CodeWrongPIN, err: err}
	case errors.Is(err, auth.ErrForbidden):
		return &Error{Code: CodeForbidden, err: err}
	case errors.Is(err, catalog.ErrNotFound), errors.Is(err, customers.ErrNotFound),
		errors.Is(err, customers.ErrEntryNotFound), errors.Is(err, auth.ErrPersonNotFound):
		return &Error{Code: CodeNotFound, err: err}
	case errors.As(err, &ie):
		return &Error{Code: CodeImport, Import: string(ie.Code), Line: ie.Line, Column: ie.Column, err: err}
	}
	for _, r := range rules {
		if errors.Is(err, r.err) {
			return &Error{Code: CodeRule, Rule: r.rule, err: err}
		}
	}
	return nil
}

// rules names each business-rule refusal for the UI.
var rules = []struct {
	err  error
	rule string
}{
	{customers.ErrHasBalance, RuleHasBalance},
	{customers.ErrInactive, RuleCustomerRemoved},
	{ledger.ErrUndoExpired, RuleUndoExpired},
	{ledger.ErrUndoNotYours, RuleUndoNotYours},
	{ledger.ErrAlreadyReversed, RuleAlreadyReversed},
	{ledger.ErrReverseReversal, RuleReverseReversal},
	{ledger.ErrOpeningExists, RuleOpeningExists},
	{auth.ErrLastOwner, RuleLastOwner},
	{auth.ErrSelf, RuleSelf},
	{auth.ErrSetupDone, RuleSetupDone},
	{auth.ErrInactive, RulePersonInactive},
	{auth.ErrNoPIN, RuleNoPIN},
	{customers.ErrNeedsConfirm, RuleNeedsConfirm},
	{customers.ErrSimilarName, RuleSimilarName},
}

// fieldCodes names each field-level domain error for the UI.
var fieldCodes = []struct {
	err  error
	code string
}{
	{catalog.ErrRequired, "required"},
	{catalog.ErrTooLong, "too_long"},
	{catalog.ErrTextInvalid, "text_invalid"},
	{catalog.ErrTooManyAliases, "too_many_aliases"},
	{catalog.ErrMRPBelowSelling, "above_mrp"},
	{catalog.ErrDuplicate, "duplicate"},
	{catalog.ErrDuplicateRow, "duplicate_row"},
	{catalog.ErrActiveInvalid, "active_invalid"},
	{money.ErrTooManyDecimals, "too_many_decimals"},
	{money.ErrNegative, "negative"},
	{money.ErrAboveEntryLimit, "above_limit"},
	{money.ErrInvalid, "amount_invalid"},
	{errDaysRange, "days_range"},
	{errMinutesRange, "minutes_range"},
	{customers.ErrPhoneInvalid, "phone_invalid"},
	{customers.ErrPhoneTaken, "phone_taken"},
	{customers.ErrAmountZero, "amount_zero"},
	{customers.ErrNoteNeeded, "note_needed"},
	{auth.ErrPINFormat, "pin_format"},
	{auth.ErrPINWeak, "pin_weak"},
	{auth.ErrPINMismatch, "pin_mismatch"},
	{auth.ErrWrongPIN, "wrong_pin"},
	{auth.ErrNameTaken, "name_taken"},
	{auth.ErrLastOwner, "last_owner"},
	{auth.ErrRoleInvalid, "role_invalid"},
}

func fieldCode(err error) string {
	for _, fc := range fieldCodes {
		if errors.Is(err, fc.err) {
			return fc.code
		}
	}
	return "invalid"
}

// mapErr turns a domain error into a UI error, logging the ones that mean
// something broke.
func mapErr(ctx context.Context, log *slog.Logger, now time.Time, what string, err error) error {
	if err == nil {
		return nil
	}
	if e := domainError(err, now); e != nil {
		return e
	}
	return internalErr(ctx, log, what, err)
}

func internalErr(ctx context.Context, log *slog.Logger, what string, err error) error {
	log.ErrorContext(ctx, what, "err", err)
	return fail(CodeStorageUnavailable, err)
}
