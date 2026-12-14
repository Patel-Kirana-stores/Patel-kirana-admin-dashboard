package voice

import (
	"math"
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

// Parse takes a transcript apart into name, amount, kind and method.
func Parse(text string) Heard {
	var h Heard
	var name []string
	var num number
	for _, raw := range tokens(text) {
		w := fold(raw)
		switch {
		case w == "":
		case num.take(w):
		case udhaarWords[w]:
			h.Kind = KindUdhaar
		case paidWords[w]:
			h.Kind = KindReceived
		case upiWords[w]:
			h.Method = MethodUPI
		case cashWords[w]:
			h.Method = MethodCash
		case stopWords[w]:
		case isNumber(w) || units[w] > 0 || scales[w] > 0:
			// a second amount: only the first counts
		default:
			if !num.empty() {
				num.close()
			}
			name = append(name, raw)
		}
	}
	h.Rupees = num.value()
	if h.Kind == KindUnknown && h.Method == MethodUPI {
		h.Kind = KindReceived // UPI only ever comes in
	}
	h.Name = strings.Join(name, " ")
	return h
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

func (n *number) empty() bool { return !n.seen }
func (n *number) close()      { n.done = true }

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
	if v, ok := scales[w]; ok && n.seen || ok && w != fold("so") {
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
