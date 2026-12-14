// Package whatsapp words the messages the shop sends customers on WhatsApp
// and builds the wa.me links that open them, ready to send, in the owner's
// own WhatsApp. Nothing here sends anything: the owner presses Send in
// WhatsApp. The official Cloud API comes later (PRD F7) and will reuse
// these texts as templates.
package whatsapp

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// Lang is the language a message is written in.
type Lang string

// Languages offered (owner decision, 2026-12-13).
const (
	English Lang = "en"
	Marathi Lang = "mr"
)

// Valid reports whether l is a known language.
func (l Lang) Valid() bool { return l == English || l == Marathi }

// Kind is what a message tells the customer.
type Kind string

// Message kinds: one per khata entry kind, plus the due reminder.
const (
	KindUdhaar   Kind = "udhaar"
	KindReceived Kind = "received"
	KindOpening  Kind = "opening"
	KindReversal Kind = "reversal"
	KindReminder Kind = "reminder"
)

// Valid reports whether k is a known kind.
func (k Kind) Valid() bool {
	switch k {
	case KindUdhaar, KindReceived, KindOpening, KindReversal, KindReminder:
		return true
	}
	return false
}

// ErrNoPhone means the customer has no mobile number to message.
var ErrNoPhone = errors.New("whatsapp: the customer has no mobile number")

// ShopName is in every message (AGENTS.md §9.3).
const (
	ShopName   = "Patel Kirana Stores"
	ShopNameMr = "पटेल किराणा स्टोअर्स"
)

// IST is India's time; it has no daylight saving.
var IST = time.FixedZone("IST", 5*3600+30*60)

// Message is everything a text may mention.
type Message struct {
	Kind     Kind
	Customer string
	Amount   money.Paise // the entry's amount; for a reminder, unused
	At       time.Time   // when the entry was made, or the reminder date
	Note     string      // the entry's note, if any
	Cash     bool        // a payment in cash (else UPI); only for KindReceived
	Balance  money.Paise // after the entry: > 0 owes, < 0 paid ahead
	Reason   string      // for a reversal
	Original time.Time   // for a reversal: when the cancelled entry was made
	Since    time.Time   // for a reminder: owing since
}

// Text words m in lang. An unknown language is written in English.
func Text(lang Lang, m *Message) string {
	if lang == Marathi {
		return marathi(m)
	}
	return english(m)
}

func english(m *Message) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Namaste %s,\n", m.Customer)
	day := dateEn(m.At)
	switch m.Kind {
	case KindUdhaar:
		fmt.Fprintf(&b, "%s added to your khata at %s on %s%s.", m.Amount, ShopName, day, noteEn(m.Note))
	case KindReceived:
		how := "UPI"
		if m.Cash {
			how = "cash"
		}
		fmt.Fprintf(&b, "%s received by %s on %s, by %s.", m.Amount, ShopName, day, how)
	case KindOpening:
		fmt.Fprintf(&b, "Your khata at %s now starts from our old book, on %s.", ShopName, day)
	case KindReversal:
		fmt.Fprintf(&b, "%s corrected your khata on %s: the %s entry of %s is cancelled", ShopName, day, m.Amount, dateEn(m.Original))
		if r := strings.TrimSpace(m.Reason); r != "" {
			fmt.Fprintf(&b, " (%s)", r)
		}
		b.WriteString(".")
	case KindReminder:
		fmt.Fprintf(&b, "A gentle reminder from %s: %s is due on your khata", ShopName, m.Balance)
		if !m.Since.IsZero() {
			fmt.Fprintf(&b, " since %s", dateEn(m.Since))
		}
		b.WriteString(". Please pay when you can.\n\nThank you.")
		return b.String()
	}
	b.WriteString("\n")
	switch {
	case m.Balance > 0:
		fmt.Fprintf(&b, "Total due now: %s.", m.Balance)
	case m.Balance < 0:
		fmt.Fprintf(&b, "You have %s paid in advance.", -m.Balance)
	default:
		b.WriteString("Your khata is fully paid.")
	}
	b.WriteString("\n\nThank you.")
	return b.String()
}

func marathi(m *Message) string {
	var b strings.Builder
	fmt.Fprintf(&b, "नमस्कार %s,\n", m.Customer)
	day := dateMr(m.At)
	switch m.Kind {
	case KindUdhaar:
		fmt.Fprintf(&b, "%s रोजी %s येथे तुमच्या खात्यात %s उधारी नोंदवली%s.", day, ShopNameMr, m.Amount, noteMr(m.Note))
	case KindReceived:
		how := "UPI द्वारे"
		if m.Cash {
			how = "रोख"
		}
		fmt.Fprintf(&b, "%s रोजी %s येथे %s %s मिळाले.", day, ShopNameMr, m.Amount, how)
	case KindOpening:
		fmt.Fprintf(&b, "%s रोजी %s येथे तुमचे खाते जुन्या वहीतील बाकीपासून सुरू केले.", day, ShopNameMr)
	case KindReversal:
		fmt.Fprintf(&b, "%s रोजी %s येथे तुमच्या खात्यातील %s ची %s ची नोंद रद्द केली", day, ShopNameMr, dateMr(m.Original), m.Amount)
		if r := strings.TrimSpace(m.Reason); r != "" {
			fmt.Fprintf(&b, " (%s)", r)
		}
		b.WriteString(".")
	case KindReminder:
		fmt.Fprintf(&b, "%s कडून आठवण: तुमच्या खात्यावर %s बाकी आहे", ShopNameMr, m.Balance)
		if !m.Since.IsZero() {
			fmt.Fprintf(&b, " (%s पासून)", dateMr(m.Since))
		}
		b.WriteString(". सोयीनुसार भरावे.\n\nधन्यवाद.")
		return b.String()
	}
	b.WriteString("\n")
	switch {
	case m.Balance > 0:
		fmt.Fprintf(&b, "आता एकूण बाकी: %s.", m.Balance)
	case m.Balance < 0:
		fmt.Fprintf(&b, "तुमचे %s आगाऊ जमा आहेत.", -m.Balance)
	default:
		b.WriteString("तुमचे खाते पूर्ण भरले आहे.")
	}
	b.WriteString("\n\nधन्यवाद.")
	return b.String()
}

func noteEn(note string) string {
	if note = strings.TrimSpace(note); note == "" {
		return ""
	}
	return " (" + note + ")"
}

func noteMr(note string) string { return noteEn(note) }

var monthsMr = [...]string{"जानेवारी", "फेब्रुवारी", "मार्च", "एप्रिल", "मे", "जून", "जुलै", "ऑगस्ट", "सप्टेंबर", "ऑक्टोबर", "नोव्हेंबर", "डिसेंबर"}

func dateEn(t time.Time) string { return t.In(IST).Format("2 Jan 2006") }

// dateMr keeps digits as 1 2 3 (owner decision) with Marathi month names.
func dateMr(t time.Time) string {
	t = t.In(IST)
	return fmt.Sprintf("%d %s %d", t.Day(), monthsMr[t.Month()-1], t.Year())
}

// Link returns the wa.me link that opens a chat with phone (10 digits, as
// customers.NormalizePhone stores it) with text typed in, not sent.
func Link(phone, text string) (string, error) {
	if len(phone) != 10 || strings.Trim(phone, "0123456789") != "" {
		return "", ErrNoPhone
	}
	// QueryEscape writes spaces as "+", which some WhatsApp versions show
	// as a plus sign; a literal "+" is already %2B, so swapping is safe.
	q := strings.ReplaceAll(url.QueryEscape(text), "+", "%20")
	return "https://wa.me/91" + phone + "?text=" + q, nil
}

// Opened records that a message was opened in WhatsApp for a customer.
// Entry is zero for a reminder.
type Opened struct {
	ID       ids.OpenedID
	Customer ids.CustomerID
	Entry    ids.EntryID
	Kind     Kind
	Lang     Lang
	At       time.Time
}
