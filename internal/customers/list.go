package customers

import (
	"slices"
	"strings"
	"time"
	"unicode"
)

// Filter picks which customers a list shows.
type Filter string

// Filters (DESIGN.md §6.4).
const (
	FilterAll     Filter = "all"     // active customers
	FilterDues    Filter = "dues"    // active customers who owe
	FilterRemoved Filter = "removed" // removed customers
)

// Valid reports whether f is a known filter.
func (f Filter) Valid() bool { return f == FilterAll || f == FilterDues || f == FilterRemoved }

// Sort orders a list.
type Sort string

// Sorts (PRD F3: by amount and by age of the oldest unpaid credit).
const (
	SortName   Sort = "name"
	SortAmount Sort = "amount" // biggest balance first
	SortOldest Sort = "oldest" // owing the longest first
	SortRecent Sort = "recent" // most recent entry first
)

// Valid reports whether s is a known sort.
func (s Sort) Valid() bool {
	return s == SortName || s == SortAmount || s == SortOldest || s == SortRecent
}

// Query is what the customer list asks for.
type Query struct {
	Text   string
	Filter Filter
	Sort   Sort
}

// List returns the customers matching q. A text query ranks names that
// start with it first, then names with a word starting with it, then any
// match in the name, note or phone; the chosen sort breaks ties.
func (k *Khata) List(q Query) []Row {
	terms := strings.Fields(strings.ToLower(q.Text))
	type ranked struct {
		row  Row
		rank int
	}
	k.mu.RLock()
	found := make([]ranked, 0, len(k.rows))
	for _, r := range k.rows {
		if !keep(r, q.Filter) {
			continue
		}
		if rank, ok := match(r, terms); ok {
			found = append(found, ranked{row: *r, rank: rank})
		}
	}
	k.mu.RUnlock()
	slices.SortFunc(found, func(a, b ranked) int {
		if a.rank != b.rank {
			return a.rank - b.rank
		}
		return compare(&a.row, &b.row, q.Sort)
	})
	out := make([]Row, len(found))
	for i := range found {
		out[i] = found[i].row
	}
	return out
}

func keep(r *Row, f Filter) bool {
	switch f {
	case FilterDues:
		return r.Active && r.Balance > 0
	case FilterRemoved:
		return !r.Active
	default:
		return r.Active
	}
}

// match reports whether every term is found in the customer, and how well
// the first term matches the name (lower is better).
func match(r *Row, terms []string) (int, bool) {
	if len(terms) == 0 {
		return 0, true
	}
	name := strings.ToLower(r.Name)
	hay := name + " " + strings.ToLower(r.Note)
	for _, t := range terms {
		if !strings.Contains(hay, t) && (!isDigits(t) || !strings.Contains(r.Phone, t)) {
			return 0, false
		}
	}
	first := terms[0]
	switch {
	case strings.HasPrefix(name, first):
		return 0, true
	case wordPrefix(name, first):
		return 1, true
	default:
		return 2, true
	}
}

func wordPrefix(s, p string) bool {
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if strings.HasPrefix(w, p) {
			return true
		}
	}
	return false
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

func compare(a, b *Row, s Sort) int {
	switch s {
	case SortAmount:
		if a.Balance != b.Balance {
			if a.Balance > b.Balance {
				return -1
			}
			return 1
		}
	case SortOldest:
		if d := compareOldest(a.OwingSince, b.OwingSince); d != 0 {
			return d
		}
	case SortRecent:
		if !a.LastEntryAt.Equal(b.LastEntryAt) {
			if a.LastEntryAt.After(b.LastEntryAt) {
				return -1
			}
			return 1
		}
	}
	if d := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); d != 0 {
		return d
	}
	return strings.Compare(a.ID.String(), b.ID.String())
}

// compareOldest puts the longest-owing first and those owing nothing last.
func compareOldest(a, b time.Time) int {
	switch {
	case a.Equal(b):
		return 0
	case a.IsZero():
		return 1
	case b.IsZero():
		return -1
	case a.Before(b):
		return -1
	default:
		return 1
	}
}
