package voice

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Kind says what kind of entry was heard: "udhaar", "received" or "" when
// the words didn't say.
type Kind string

// Kinds.
const (
	KindUnknown  Kind = ""
	KindUdhaar   Kind = "udhaar"
	KindReceived Kind = "received"
)

// Method is how a payment came in: "cash", "upi" or "" when not said.
type Method string

// Methods.
const (
	MethodUnknown Method = ""
	MethodCash    Method = "cash"
	MethodUPI     Method = "upi"
)

// Heard is a spoken entry taken apart. Nothing in it is checked: the
// customer is found by Match and the amount checked by the khata.
type Heard struct {
	Name   string  // the words that weren't amount or kind, for finding the customer
	Rupees float64 // 0 when no amount was heard
	Kind   Kind
	Method Method
}

// MaxEntries caps how many entries one clip can make.
const MaxEntries = 20

// Parse takes a transcript of one entry apart into name, amount, kind and
// method. When several entries were said, it is the first.
func Parse(text string) Heard {
	if all := ParseAll(text); len(all) > 0 {
		return all[0]
	}
	return Heard{}
}

// ParseAll takes a transcript apart into entries: "Ramesh took 330
// udhaar, Sunita paid 200 UPI" is two. An entry ends when, after its
// amount, a new name, a second amount or a different kind or method
// begins. Words that carry nothing ("took", "has", "rupees") are skipped.
// An entry with no name ("…and paid 100") is the previous person's.
func ParseAll(text string) []Heard {
	var (
		out []Heard
		e   entry
	)
	flush := func() {
		if h, ok := e.heard(); ok && len(out) < MaxEntries {
			if h.Name == "" && len(out) > 0 {
				h.Name = out[len(out)-1].Name
			}
			out = append(out, h)
		}
		e = entry{}
	}
	toks := tokens(text)
	for i, raw := range toks {
		w := fold(raw)
		nextAmount := i+1 < len(toks) && amountWord(fold(toks[i+1]))
		switch {
		case w == "":
		case e.num.take(w):
		case amountWord(w):
			// a second amount starts the next entry
			flush()
			e.num.take(w)
		case udhaarWords[w]:
			e.setKind(KindUdhaar, flush)
		case paidWords[w]:
			e.setKind(KindReceived, flush)
		case upiWords[w]:
			e.setMethod(MethodUPI, flush)
		case cashWords[w]:
			e.setMethod(MethodCash, flush)
		case stopWords[w]:
		case e.num.seen && !nextAmount && keyword(w) != "":
			// A misheard "udhaar" or "jama" after the amount ("200 rupis
			// odhaar") is that word, not the next customer's name.
			switch keyword(w) {
			case "udhaar":
				e.setKind(KindUdhaar, flush)
			case "received":
				e.setKind(KindReceived, flush)
			}
		default:
			if e.num.seen && len(e.name) > 0 {
				flush()
			}
			e.num.closeIfSeen()
			e.name = append(e.name, raw)
		}
	}
	flush()
	return dropStray(out)
}

// dropStray leaves out entries with no amount when others have one: stray
// words after an entry ("…udhaar, thank you", "200 रुपये खात्यावर मांडा")
// are not an entry, though a kind or method in them is the entry's.
func dropStray(in []Heard) []Heard {
	if !slices.ContainsFunc(in, func(h Heard) bool { return h.Rupees > 0 }) {
		return in
	}
	out := in[:0]
	for _, h := range in {
		if h.Rupees > 0 {
			out = append(out, h)
			continue
		}
		if len(out) == 0 {
			continue
		}
		last := &out[len(out)-1]
		if last.Kind == KindUnknown {
			last.Kind = h.Kind
		}
		if last.Method == MethodUnknown {
			last.Method = h.Method
		}
	}
	return out
}

// keyword finds the entry word a misheard word is close to: "udhaar" or
// "received", or "stop" for a misheard "rupees"; "" for none.
func keyword(w string) string {
	if len([]rune(w)) < 4 {
		return ""
	}
	s := sound(w)
	for _, k := range fuzzyWords {
		if ratio(s, k.sound) >= 0.75 {
			return k.means
		}
	}
	return ""
}

// fuzzyWords are the entry words worth catching when misheard.
var fuzzyWords = func() []struct{ sound, means string } {
	out := []struct{ sound, means string }{}
	for w, means := range map[string]string{"udhaar": "udhaar", "udhaari": "udhaar", "jama": "received", "received": "received", "rupaye": "stop", "rupees": "stop"} {
		out = append(out, struct{ sound, means string }{sound(w), means})
	}
	slices.SortFunc(out, func(a, b struct{ sound, means string }) int { return strings.Compare(a.sound, b.sound) })
	return out
}()

// entry is one entry being heard.
type entry struct {
	name   []string
	num    number
	kind   Kind
	method Method
}

func (e *entry) setKind(k Kind, flush func()) {
	if e.num.seen && e.kind != KindUnknown && e.kind != k {
		flush()
	}
	e.num.closeIfSeen()
	e.kind = k
}

func (e *entry) setMethod(m Method, flush func()) {
	if e.num.seen && e.method != MethodUnknown && e.method != m {
		flush()
	}
	e.num.closeIfSeen()
	e.method = m
}

func (e *entry) heard() (Heard, bool) {
	if len(e.name) == 0 && !e.num.seen {
		return Heard{}, false
	}
	h := Heard{Name: strings.Join(e.name, " "), Rupees: e.num.value(), Kind: e.kind, Method: e.method}
	if h.Kind == KindUnknown && h.Method == MethodUPI {
		h.Kind = KindReceived // UPI only ever comes in
	}
	return h, true
}

// amountWord reports whether w starts an amount.
func amountWord(w string) bool {
	var n number
	return n.take(w)
}

// tokens splits on spaces and punctuation, keeping "1,200" and "12.50"
// whole and parting "₹50"/"50rs" into amount and unit.
func tokens(text string) []string {
	text = latin(text)
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	rs := []rune(text)
	for i, r := range rs {
		digit := unicode.IsDigit(r)
		switch {
		case (r == ',' || r == '.') && cur.Len() > 0 && i+1 < len(rs) && unicode.IsDigit(rs[i+1]) && isNumber(cur.String()):
			if r == '.' {
				cur.WriteRune(r)
			}
		case unicode.IsLetter(r) || digit || unicode.Is(unicode.Mn, r):
			if cur.Len() > 0 && digit != isNumber(cur.String()) {
				flush()
			}
			cur.WriteRune(r)
		default:
			flush()
		}
	}
	flush()
	return out
}

func isNumber(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

// number adds up an amount said in words or digits: "do sau pachaas" is
// 250, "1 hazaar 200" is 1200, "dedh sau" is 150. Only the first amount
// counts; a name word ends it.
type number struct {
	total, cur float64
	seen, done bool
}

// closeIfSeen ends the amount once one was said; a word before any
// amount leaves it open.
func (n *number) closeIfSeen() {
	if n.seen {
		n.done = true
	}
}

func (n *number) take(w string) bool {
	if n.done {
		return false
	}
	if v, err := strconv.ParseFloat(w, 64); err == nil {
		n.cur += v
		n.seen = true
		return true
	}
	if v, ok := units[w]; ok {
		n.cur += v
		n.seen = true
		return true
	}
	// "so" and "she" are also English words: a scale only after a number.
	if v, ok := scales[w]; ok && (n.seen || w != "so" && w != "she") {
		if n.cur == 0 {
			n.cur = 1
		}
		if v >= 1000 {
			n.total += n.cur * v
			n.cur = 0
		} else {
			n.cur *= v
		}
		n.seen = true
		return true
	}
	return false
}

func (n *number) value() float64 {
	return math.Round((n.total+n.cur)*100) / 100
}
