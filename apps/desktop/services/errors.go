// Package services holds the Wails services: the only Go the UI can call.
// Each method is thin (validate → call internal → map errors) and returns
// errors as stable codes, never raw messages (AGENTS.md §5.3).
package services

import (
	"encoding/json"
	"errors"
)

// Code is a stable error code the UI turns into a message from en.ts.
type Code string

// Error codes sent to the UI.
const (
	CodeStorageUnavailable Code = "storage_unavailable"
	CodeInternal           Code = "internal"
)

// Error is an error the UI may see. Only its code crosses into JavaScript.
type Error struct {
	Code Code
	err  error // the cause, for logs only
}

func (e *Error) Error() string { return string(e.Code) }

// Unwrap exposes the cause to errors.Is/As in Go.
func (e *Error) Unwrap() error { return e.err }

func fail(code Code, cause error) error { return &Error{Code: code, err: cause} }

// MarshalError is passed to Wails as Options.MarshalError so that every
// error reaching the UI is {"code": "..."} and nothing else: no messages,
// paths or SQL. Unknown errors become "internal".
func MarshalError(err error) []byte {
	code := CodeInternal
	var e *Error
	if errors.As(err, &e) {
		code = e.Code
	}
	b, mErr := json.Marshal(struct {
		Code Code `json:"code"`
	}{code})
	if mErr != nil {
		return []byte(`{"code":"internal"}`)
	}
	return b
}
