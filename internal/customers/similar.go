package customers

import (
	"errors"
	"slices"
	"strings"
	"unicode"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

// ErrSimilarName refuses a new customer whose name matches an active one
// until the person confirms it is someone else: two "Ramesh Kumar" rows
// are how udhaar lands on the wrong person.
var ErrSimilarName = errors.New("customers: a customer with a similar name exists")

// ErrNoteNeeded asks for a note on a confirmed namesake, so the two can be
// told apart in every list ("Ramesh Kumar · Station road").
var ErrNoteNeeded = errors.New("customers: add a note to tell namesakes apart")

// similarMinRunes is the shortest name (spaces count) that also matches
// with one typo. Shorter names match only exactly: "Ramesh" and "Rakesh",
// "Raju" and "Raja" are different people, while "Gurpreet Sing" is a typo.
const similarMinRunes = 8

// Similar returns active customers whose name matches name: the same
// letters ignoring case, spaces and punctuation, or one typo apart.
// self is left out, for edits. Sorted by name.
func (k *Khata) Similar(name string, self ids.CustomerID) []Row {
	want := []rune(foldName(name))
	if len(want) == 0 {
		return nil
	}
	k.mu.RLock()
	var out []Row
	for id, r := range k.rows {
		if id == self || !r.Active {
			continue
		}
		if similarNames(want, []rune(foldName(r.Name))) {
			out = append(out, *r)
		}
	}
	k.mu.RUnlock()
	slices.SortFunc(out, func(a, b Row) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// foldName keeps letters and digits, lower-cased, one space between words.
func foldName(s string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
		default:
			space = true
		}
	}
	return b.String()
}

func similarNames(a, b []rune) bool {
	if slices.Equal(a, b) {
		return true
	}
	if len(a) < similarMinRunes || len(b) < similarMinRunes {
		return false
	}
	return oneEdit(a, b)
}

// oneEdit reports whether a and b differ by exactly one insertion,
// deletion, substitution or swap of neighbours.
func oneEdit(a, b []rune) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	switch len(b) - len(a) {
	case 0:
		i := 0
		for i < len(a) && a[i] == b[i] {
			i++
		}
		if i == len(a) {
			return false
		}
		if slices.Equal(a[i+1:], b[i+1:]) {
			return true // substitution
		}
		return i+1 < len(a) && a[i] == b[i+1] && a[i+1] == b[i] && slices.Equal(a[i+2:], b[i+2:])
	case 1:
		i := 0
		for i < len(a) && a[i] == b[i] {
			i++
		}
		return slices.Equal(a[i:], b[i+1:])
	default:
		return false
	}
}
