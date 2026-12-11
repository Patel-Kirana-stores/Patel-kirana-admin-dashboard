// Package services holds the Wails services: the only Go the UI can call.
// Each method is thin (validate → call internal → map errors) and returns
// errors as stable codes, never raw messages (AGENTS.md §5.3).
package services

import (
	"encoding/json"
	"errors"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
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
}

// MarshalError is passed to Wails as Options.MarshalError so that every
// error reaching the UI is a code with optional field and line details,
// and nothing else: no messages, paths or SQL. Unknown errors become
// "internal".
func MarshalError(err error) []byte {
	w := wire{Code: CodeInternal}
	var e *Error
	if errors.As(err, &e) {
		w = wire{Code: e.Code, Fields: e.Fields, Import: e.Import, Line: e.Line, Column: e.Column}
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
func domainError(err error) *Error {
	var fe catalog.FieldErrors
	var ie *catalog.ImportError
	switch {
	case errors.Is(err, auth.ErrForbidden):
		return &Error{Code: CodeForbidden, err: err}
	case errors.Is(err, catalog.ErrNotFound):
		return &Error{Code: CodeNotFound, err: err}
	case errors.As(err, &fe):
		issues := make([]FieldIssue, len(fe))
		for i, f := range fe {
			issues[i] = FieldIssue{Field: f.Field, Code: fieldCode(f.Err)}
		}
		return &Error{Code: CodeValidation, Fields: issues, err: err}
	case errors.As(err, &ie):
		return &Error{Code: CodeImport, Import: string(ie.Code), Line: ie.Line, Column: ie.Column, err: err}
	}
	return nil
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
}

func fieldCode(err error) string {
	for _, fc := range fieldCodes {
		if errors.Is(err, fc.err) {
			return fc.code
		}
	}
	return "invalid"
}
