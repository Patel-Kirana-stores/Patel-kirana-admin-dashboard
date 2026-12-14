// Package money holds the Paise type: every rupee amount in the app is an
// integer number of paise, never a float.
package money

import (
	"errors"
	"strconv"
	"strings"
)

// Paise is an amount of Indian rupees in paise (1 rupee = 100 paise).
// It marshals to JSON as a plain integer.
type Paise int64

// MaxEntry is the largest amount a single entry or price may hold: ₹10,00,000.
const MaxEntry Paise = 10_00_000 * 100

// Errors returned by Parse.
var (
	ErrInvalid          = errors.New("money: not a valid amount")
	ErrTooManyDecimals  = errors.New("money: more than 2 decimal places")
	ErrNegative         = errors.New("money: amount is negative")
	ErrAboveEntryLimit  = errors.New("money: amount is above the per-entry limit")
	errDigitsOverflowed = errors.New("money: too many digits")
)

// maxDigits bounds the rupee part so the arithmetic in Parse can never
// overflow; anything longer is above MaxEntry anyway.
const maxDigits = 12

// Parse reads an amount typed by a person, such as "110", "110.5" or
// "₹ 110.50", and returns it in paise. It rejects negatives, more than two
// decimals, grouping commas, and amounts above MaxEntry.
func Parse(s string) (Paise, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimSpace(strings.TrimPrefix(s, "₹"))
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "−") {
		return 0, ErrNegative
	}
	whole, frac, hasDot := strings.Cut(s, ".")
	if whole == "" && frac == "" {
		return 0, ErrInvalid
	}
	if hasDot && frac == "" {
		return 0, ErrInvalid
	}
	if len(frac) > 2 {
		if allDigits(frac) {
			return 0, ErrTooManyDecimals
		}
		return 0, ErrInvalid
	}
	if !allDigits(whole) || !allDigits(frac) {
		return 0, ErrInvalid
	}
	rupees, err := parseDigits(whole)
	if err != nil {
		return 0, ErrAboveEntryLimit
	}
	var paise int64
	for i := 0; i < 2; i++ {
		paise *= 10
		if i < len(frac) {
			paise += int64(frac[i] - '0')
		}
	}
	total := Paise(rupees*100 + paise)
	if total > MaxEntry {
		return 0, ErrAboveEntryLimit
	}
	return total, nil
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// parseDigits parses a run of ASCII digits (already checked with allDigits);
// an empty string is zero.
func parseDigits(s string) (int64, error) {
	s = strings.TrimLeft(s, "0")
	if len(s) > maxDigits {
		return 0, errDigitsOverflowed
	}
	var n int64
	for i := 0; i < len(s); i++ {
		n = n*10 + int64(s[i]-'0')
	}
	return n, nil
}

// String formats p the way people in the shop read it: "₹1,24,000" with
// Indian digit grouping, and paise only when non-zero ("₹12.50").
// Negative amounts get a leading minus sign: "−₹110".
func (p Paise) String() string {
	var b strings.Builder
	v := int64(p)
	if v < 0 {
		b.WriteString("−")
	}
	// Work in uint64 so the most negative int64 doesn't overflow on negation:
	// the two's-complement reinterpretation is intended.
	u := uint64(v) //nolint:gosec // see above
	if v < 0 {
		u = -u
	}
	b.WriteString("₹")
	b.WriteString(groupIndian(strconv.FormatUint(u/100, 10)))
	if rem := u % 100; rem != 0 {
		b.WriteByte('.')
		if rem < 10 {
			b.WriteByte('0')
		}
		b.WriteString(strconv.FormatUint(rem, 10))
	}
	return b.String()
}

// Plain formats a non-negative amount as a form field holds it: rupees
// without a symbol or grouping, and paise only when non-zero ("1240",
// "110.50"). Parse reads it back to the same value.
func (p Paise) Plain() string {
	s := p.String()
	s = strings.TrimPrefix(s, "−")
	s = strings.TrimPrefix(s, "₹")
	s = strings.ReplaceAll(s, ",", "")
	if p < 0 {
		return "-" + s
	}
	return s
}

// groupIndian inserts commas the Indian way: the last three digits form a
// group and every two digits before that form one ("12,34,567").
func groupIndian(digits string) string {
	if len(digits) <= 3 {
		return digits
	}
	head, tail := digits[:len(digits)-3], digits[len(digits)-3:]
	var b strings.Builder
	b.Grow(len(digits) + len(digits)/2)
	first := len(head) % 2
	if first == 1 {
		b.WriteString(head[:1])
	}
	for i := first; i < len(head); i += 2 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(head[i : i+2])
	}
	b.WriteByte(',')
	b.WriteString(tail)
	return b.String()
}
