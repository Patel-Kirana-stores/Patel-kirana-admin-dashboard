// Package field validates text typed into forms and collects every problem
// in an input at once, so a person can fix them all in one go. Domain
// packages (catalog, customers, auth) share it so the UI gets one shape of
// field error.
package field

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// Errors every domain package reports for text fields.
var (
	ErrRequired    = errors.New("field: required")
	ErrTooLong     = errors.New("field: too long")
	ErrTextInvalid = errors.New("field: contains control characters")
)

// Error is a problem with one input field.
type Error struct {
	Field string
	Err   error
}

// Errors lists every problem found in an input.
type Errors []Error

func (fe Errors) Error() string {
	parts := make([]string, len(fe))
	for i, e := range fe {
		parts[i] = e.Field + ": " + e.Err.Error()
	}
	return "invalid input: " + strings.Join(parts, "; ")
}

// Is lets errors.Is find any of the field errors.
func (fe Errors) Is(target error) bool {
	for _, e := range fe {
		if errors.Is(e.Err, target) {
			return true
		}
	}
	return false
}

// Add records err against name; a nil err is ignored.
func (fe *Errors) Add(name string, err error) {
	if err != nil {
		*fe = append(*fe, Error{Field: name, Err: err})
	}
}

// Err returns fe as an error, or nil when there are no problems.
func (fe Errors) Err() error {
	if len(fe) == 0 {
		return nil
	}
	return fe
}

// Text collapses runs of white space, then checks s is valid text of at
// most maxRunes runes; required rejects an empty result.
func Text(s string, maxRunes int, required bool) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		if required {
			return "", ErrRequired
		}
		return "", nil
	}
	if !utf8.ValidString(s) || strings.ContainsFunc(s, IsControl) {
		return "", ErrTextInvalid
	}
	if utf8.RuneCountInString(s) > maxRunes {
		return "", ErrTooLong
	}
	return s, nil
}

// IsControl reports C0 and C1 control characters and DEL.
func IsControl(r rune) bool { return r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) }
