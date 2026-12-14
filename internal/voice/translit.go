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
	'श': "sh", 'ष': "sh", 'स': "s", 'ह': "h",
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
// an "a" unless a vowel sign or virama follows, and a word's last bare
// consonant drops it, as Hindi and Marathi names are said.
func latin(s string) string {
	rs := []rune(s)
	var b strings.Builder
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		if r >= '०' && r <= '९' {
			b.WriteRune('0' + (r - '०'))
			continue
		}
		if c, ok := consonants[r]; ok {
			if i+1 < len(rs) && rs[i+1] == '़' {
				if n, ok := nukta[c]; ok {
					c = n
				}
				i++
			}
			b.WriteString(c)
			next := rune(0)
			if i+1 < len(rs) {
				next = rs[i+1]
			}
			_, sign := signs[next]
			if !sign && next != '्' && (isDevanagariLetter(next) || next == 'ं' || next == 'ँ' || next == 'ः') {
				b.WriteString("a")
			}
			continue
		}
		if v, ok := vowels[r]; ok {
			b.WriteString(v)
			continue
		}
		if v, ok := signs[r]; ok {
			b.WriteString(v)
			continue
		}
		switch r {
		case 'ं', 'ँ':
			b.WriteString("n")
		case 'ः':
			b.WriteString("h")
		case '्', '़':
		case '।', '॥':
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isDevanagariLetter(r rune) bool {
	_, c := consonants[r]
	_, v := vowels[r]
	return c || v
}
