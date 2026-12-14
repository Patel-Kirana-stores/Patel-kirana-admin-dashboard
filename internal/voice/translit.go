// Package voice turns a spoken khata entry ("Ramesh ko pachaas udhaar",
// "रमेश ५० उधार", "Sunita two hundred UPI") into a customer, an amount and a
// kind, using a local speech engine (ADR 0011). It never saves anything:
// the person checks the entry and presses Enter as usual.
package voice

import "strings"

var consonants = map[rune]string{
	'क': "k", 'ख': "kh", 'ग': "g", 'घ': "gh", 'ङ': "n",
	'च': "ch", 'छ': "chh", 'ज': "j", 'झ': "jh", 'ञ': "n",
	'ट': "t", 'ठ': "th", 'ड': "d", 'ढ': "dh", 'ण': "n",
	'त': "t", 'थ': "th", 'द': "d", 'ध': "dh", 'न': "n",
	'प': "p", 'फ': "ph", 'ब': "b", 'भ': "bh", 'म': "m",
	'य': "y", 'र': "r", 'ल': "l", 'ळ': "l", 'व': "v",
	'श': "sh", 'ष': "sh", 'स': "s", 'ह': "h", 'ऱ': "r",
}

var vowels = map[rune]string{
	'अ': "a", 'आ': "aa", 'इ': "i", 'ई': "ii", 'उ': "u", 'ऊ': "uu",
	'ऋ': "ri", 'ए': "e", 'ऐ': "ai", 'ओ': "o", 'औ': "au", 'ऑ': "o", 'ॲ': "e",
}

var signs = map[rune]string{
	'ा': "aa", 'ि': "i", 'ी': "ii", 'ु': "u", 'ू': "uu", 'ृ': "ri",
	'े': "e", 'ै': "ai", 'ो': "o", 'ौ': "au", 'ॉ': "o", 'ॅ': "e",
}

// nukta letters: ज़ is z, फ़ is f, ड़ is r.
var nukta = map[string]string{"j": "z", "ph": "f", "k": "q", "d": "r", "dh": "rh"}

// latin writes Devanagari in plain Latin letters ("रमेश" → "ramesh") and
// Devanagari digits as 0–9; other text passes through. A consonant carries
// an "a" unless a vowel sign or virama follows; the "a" is dropped where
// Hindi and Marathi don't say it: at a word's end, and between two
// syllables ("सुरेशनी" → "sureshnii", "पटेलचे" → "patelche").
func latin(s string) string {
	rs := []rune(s)
	var b strings.Builder
	var word []part
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		if c, ok := consonants[r]; ok {
			i, word = consonant(rs, i, c, word)
			continue
		}
		if v, ok := vowels[r]; ok {
			word = append(word, part{s: v})
			continue
		}
		if v, ok := signs[r]; ok {
			word = append(word, part{s: v})
			continue
		}
		switch r {
		case 'ं', 'ँ', 'ः':
			tail := "n"
			if r == 'ः' {
				tail = "h"
			}
			if len(word) == 0 {
				word = append(word, part{})
			}
			word[len(word)-1].tail += tail
			continue
		case '्', '़', '\u200c', '\u200d': // joiners only change how letters are drawn
			continue
		}
		b.WriteString(spell(word))
		word = word[:0]
		switch {
		case r >= '०' && r <= '९':
			b.WriteRune('0' + (r - '०'))
		case r == '।' || r == '॥':
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	b.WriteString(spell(word))
	return b.String()
}

// part is one letter of a Devanagari word: a consonant and its vowel, or
// a vowel on its own.
type part struct {
	s, v, tail string
	consonant  bool
	inherent   bool // v is the "a" no sign wrote
}

// consonant reads the consonant at rs[i] with its nukta and vowel sign.
func consonant(rs []rune, i int, c string, word []part) (int, []part) {
	if i+1 < len(rs) && rs[i+1] == '़' {
		if n, ok := nukta[c]; ok {
			c = n
		}
		i++
	}
	p := part{s: c, consonant: true}
	next := rune(0)
	if i+1 < len(rs) {
		next = rs[i+1]
	}
	switch v, sign := signs[next]; {
	case sign:
		p.v = v
		i++
	case next == '्':
		i++
	case isDevanagariLetter(next) || next == 'ं' || next == 'ँ' || next == 'ः':
		p.v, p.inherent = "a", true
	}
	return i, append(word, p)
}

// spell writes a word, dropping each "a" that sits between a vowel and a
// consonant that has its own vowel.
func spell(word []part) string {
	for i := len(word) - 2; i >= 1; i-- {
		p, prev, next := &word[i], word[i-1], word[i+1]
		if p.inherent && p.tail == "" && (!prev.consonant || prev.v != "") && next.consonant && next.v != "" {
			p.v, p.inherent = "", false
		}
	}
	var b strings.Builder
	for _, p := range word {
		b.WriteString(p.s + p.v + p.tail)
	}
	return b.String()
}

func isDevanagariLetter(r rune) bool {
	_, c := consonants[r]
	_, v := vowels[r]
	return c || v
}
