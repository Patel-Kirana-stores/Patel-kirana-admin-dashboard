package catalog

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// normalize folds s for matching: compatibility-decomposed (NFKD),
// lower-cased, and with accents removed from Latin letters ("Café" →
// "cafe"). Marks on other scripts are kept: Devanagari vowel signs are
// combining marks too, and dropping them would change the word.
func normalize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	afterLatin := false
	for _, r := range norm.NFKD.String(s) {
		if unicode.Is(unicode.Mn, r) {
			if !afterLatin {
				b.WriteRune(r)
			}
			continue
		}
		r = unicode.ToLower(r)
		afterLatin = unicode.Is(unicode.Latin, r)
		b.WriteRune(r)
	}
	return b.String()
}

// runeClass sorts runes for tokenising: words are runs of letters (with
// their marks) or runs of digits, so "1kg" and "1 kg" both give "1", "kg".
type runeClass uint8

const (
	classSep runeClass = iota
	classLetter
	classDigit
)

func classOf(r rune) runeClass {
	switch {
	case unicode.IsLetter(r) || unicode.IsMark(r):
		return classLetter
	case unicode.IsDigit(r):
		return classDigit
	}
	return classSep
}

// tokens appends the words of an already normalised string to dst. The
// words are substrings of s, so this allocates nothing beyond dst.
func tokens(s string, dst []string) []string {
	start, cur := -1, classSep
	for i, r := range s {
		c := classOf(r)
		if c == classLetter && cur == classLetter {
			continue
		}
		if c == classDigit && cur == classDigit {
			continue
		}
		if start >= 0 {
			dst = append(dst, s[start:i])
			start = -1
		}
		if c != classSep {
			start = i
		}
		cur = c
	}
	if start >= 0 {
		dst = append(dst, s[start:])
	}
	return dst
}

// withinOneEdit reports whether a and b are at most one edit apart:
// one insertion, deletion, substitution or swap of two neighbouring runes
// (optimal string alignment distance ≤ 1). It runs in O(len).
func withinOneEdit(a, b []rune) bool {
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
			return true
		}
		// substitution at i
		if equalRunes(a[i+1:], b[i+1:]) {
			return true
		}
		// swap of i and i+1
		return i+1 < len(a) && a[i] == b[i+1] && a[i+1] == b[i] && equalRunes(a[i+2:], b[i+2:])
	case 1:
		i := 0
		for i < len(a) && a[i] == b[i] {
			i++
		}
		return equalRunes(a[i:], b[i+1:])
	}
	return false
}

func equalRunes(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
