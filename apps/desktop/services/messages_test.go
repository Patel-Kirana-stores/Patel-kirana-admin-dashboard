package services

import (
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"
)

func (s *shop) customerWithPhone(t *testing.T, name, phone string) CustomerDetail {
	t.Helper()
	d, err := s.khata.AddCustomer(ctx, CustomerForm{Name: name, Phone: phone})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// later moves the clock on and signs the owner in again: a jump of weeks
// is longer than a session lasts.
func (s *shop) later(t *testing.T, d time.Duration) {
	t.Helper()
	*s.now = s.now.Add(d)
	if err := s.session.Start(ctx, s.owner); err != nil {
		t.Fatal(err)
	}
}

func TestMessages_PreviewAndOpenEveryEntryKind(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	c := s.customerWithPhone(t, "Ramesh Kumar", "9000000101")
	u := s.give(t, c.Row.ID, "udhaar", "320")
	p, err := s.messages.Preview(ctx, MessageForm{CustomerID: c.Row.ID, EntryID: u.EntryID})
	if err != nil || p.Lang != "mr" || p.Kind != "udhaar" || !p.CanOpen || p.Phone != "9000000101" || p.Customer != "Ramesh Kumar" ||
		!strings.Contains(p.Text, "₹320 उधारी") || !strings.Contains(p.Text, "पटेल किराणा स्टोअर्स") {
		t.Fatalf("Preview(default lang) = %+v %v", p, err)
	}
	if len(s.links) != 0 {
		t.Fatal("Preview opened WhatsApp")
	}
	v, err := s.messages.Open(ctx, MessageForm{CustomerID: c.Row.ID, EntryID: u.EntryID, Lang: "en"})
	if err != nil || !strings.Contains(v.Text, "₹320 added to your khata") {
		t.Fatalf("Open(en) = %+v %v", v, err)
	}
	if len(s.links) != 1 || !strings.HasPrefix(s.links[0], "https://wa.me/919000000101?text=") {
		t.Fatalf("links = %v", s.links)
	}
	link, _ := url.Parse(s.links[0])
	if link.Query().Get("text") != v.Text {
		t.Fatal("the link's text differs from the preview the owner read")
	}
	if strings.Contains(s.logs.String(), "9000000101") || strings.Contains(s.logs.String(), "wa.me") {
		t.Fatalf("phone or link logged: %s", s.logs.String())
	}
	// English was used last, so it is offered first now.
	*s.now = s.now.Add(time.Hour)
	r := s.give(t, c.Row.ID, "received", "100")
	p, err = s.messages.Preview(ctx, MessageForm{CustomerID: c.Row.ID, EntryID: r.EntryID})
	if err != nil || p.Lang != "en" || p.Kind != "received" || !strings.Contains(p.Text, "₹100 received by Patel Kirana Stores") || !strings.Contains(p.Text, "by cash") ||
		!strings.Contains(p.Text, "Total due now: ₹220.") {
		t.Fatalf("Preview(received) = %+v %v", p, err)
	}
	rev, err := s.khata.Reverse(ctx, ReverseForm{CustomerID: c.Row.ID, EntryID: u.EntryID, Reason: "wrong customer"})
	if err != nil {
		t.Fatal(err)
	}
	p, err = s.messages.Preview(ctx, MessageForm{CustomerID: c.Row.ID, EntryID: rev.EntryID})
	if err != nil || p.Kind != "reversal" || !strings.Contains(p.Text, "the ₹320 entry of") || !strings.Contains(p.Text, "(wrong customer)") ||
		!strings.Contains(p.Text, "You have ₹100 paid in advance.") {
		t.Fatalf("Preview(reversal) = %+v %v", p, err)
	}
	d, err := s.khata.Customer(ctx, c.Row.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range d.Lines {
		if l.Messaged != (l.ID == u.EntryID) {
			t.Fatalf("line %s %s messaged = %v", l.Kind, l.ID, l.Messaged)
		}
	}
}

func TestMessages_OpeningBalanceMessage(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	c := s.customerWithPhone(t, "Anita", "9000000106")
	o, err := s.khata.AddOpening(ctx, OpeningForm{CustomerID: c.Row.ID, Amount: "640"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.messages.Preview(ctx, MessageForm{CustomerID: c.Row.ID, EntryID: o.EntryID, Lang: "en"})
	if err != nil || p.Kind != "opening" || !strings.Contains(p.Text, "old book") || !strings.Contains(p.Text, "₹640") {
		t.Fatalf("Preview(opening) = %+v %v", p, err)
	}
}

func TestMessages_NoPhoneCanPreviewButNotOpen(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	c := s.customer(t, "Lakshmi")
	u := s.give(t, c.Row.ID, "udhaar", "95")
	p, err := s.messages.Preview(ctx, MessageForm{CustomerID: c.Row.ID, EntryID: u.EntryID})
	if err != nil || p.CanOpen || p.Phone != "" || p.Text == "" {
		t.Fatalf("Preview = %+v %v", p, err)
	}
	w := wireOf(t, func() error {
		_, err := s.messages.Open(ctx, MessageForm{CustomerID: c.Row.ID, EntryID: u.EntryID})
		return err
	}())
	if w.Code != CodeRule || w.Rule != RuleNoPhone || len(s.links) != 0 {
		t.Fatalf("Open without phone = %+v, links %v", w, s.links)
	}
}

func TestMessages_BadInput(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	c := s.customerWithPhone(t, "Ramesh", "9000000101")
	other := s.customerWithPhone(t, "Sunita", "9000000102")
	u := s.give(t, c.Row.ID, "udhaar", "10")
	tests := map[string]struct {
		form MessageForm
		code Code
	}{
		"bad customer id":     {MessageForm{CustomerID: "x"}, CodeNotFound},
		"unknown customer":    {MessageForm{CustomerID: "0190d4a8-0000-7000-8000-000000000001"}, CodeNotFound},
		"bad entry id":        {MessageForm{CustomerID: c.Row.ID, EntryID: "nope"}, CodeNotFound},
		"another's entry":     {MessageForm{CustomerID: other.Row.ID, EntryID: u.EntryID}, CodeNotFound},
		"unknown language":    {MessageForm{CustomerID: c.Row.ID, EntryID: u.EntryID, Lang: "hi"}, CodeValidation},
		"unknown entry of c":  {MessageForm{CustomerID: c.Row.ID, EntryID: "0190d4a8-0000-7000-8000-000000000002"}, CodeNotFound},
		"language before all": {MessageForm{CustomerID: "x", Lang: "hi"}, CodeNotFound},
	}
	for name, tt := range tests {
		for _, call := range []func(MessageForm) (MessageView, error){
			func(f MessageForm) (MessageView, error) { return s.messages.Preview(ctx, f) },
			func(f MessageForm) (MessageView, error) { return s.messages.Open(ctx, f) },
		} {
			if w := wireOf(t, func() error { _, err := call(tt.form); return err }()); w.Code != tt.code {
				t.Errorf("%s: code %s, want %s", name, w.Code, tt.code)
			}
		}
	}
	if len(s.links) != 0 {
		t.Fatalf("a bad request opened WhatsApp: %v", s.links)
	}
}

func TestMessages_OpenFailureIsHiddenAndNotRecorded(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	c := s.customerWithPhone(t, "Ramesh", "9000000101")
	u := s.give(t, c.Row.ID, "udhaar", "10")
	s.linkErr = errors.New("no handler for https://wa.me/919000000101?text=secret")
	w := wireOf(t, func() error {
		_, err := s.messages.Open(ctx, MessageForm{CustomerID: c.Row.ID, EntryID: u.EntryID})
		return err
	}())
	if w.Code != CodeStorageUnavailable {
		t.Fatalf("Open() = %+v", w)
	}
	if strings.Contains(s.logs.String(), "9000000101") {
		t.Fatalf("phone logged: %s", s.logs.String())
	}
	d, _ := s.khata.Customer(ctx, c.Row.ID, 0)
	if d.Lines[0].Messaged {
		t.Fatal("a message that did not open is marked sent")
	}
}

func TestMessages_DueListAndReminders(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	old := s.customerWithPhone(t, "Rakesh", "9000000108")
	older := s.customerWithPhone(t, "Mohammed", "9000000103")
	s.give(t, older.Row.ID, "udhaar", "780")
	*s.now = s.now.Add(48 * time.Hour)
	s.give(t, old.Row.ID, "udhaar", "150")
	fresh := s.customerWithPhone(t, "Pooja", "9000000107")
	paid := s.customerWithPhone(t, "Deepak", "9000000110")
	s.give(t, paid.Row.ID, "udhaar", "230")
	s.give(t, paid.Row.ID, "received", "230")
	removed := s.customerWithPhone(t, "Gone", "9000000111")
	s.later(t, 29*24*time.Hour)
	s.give(t, fresh.Row.ID, "udhaar", "60")
	s.give(t, removed.Row.ID, "udhaar", "10")
	s.give(t, removed.Row.ID, "received", "10")
	if _, err := s.khata.SetCustomerActive(ctx, removed.Row.ID, false); err != nil {
		t.Fatal(err)
	}
	due, err := s.messages.Due(ctx)
	if err != nil || len(due) != 1 || due[0].Customer.Name != "Mohammed" || due[0].LastReminded != "" {
		t.Fatalf("Due() at 31 days = %+v %v", due, err)
	}
	s.later(t, 2*24*time.Hour)
	due, err = s.messages.Due(ctx)
	if err != nil || len(due) != 2 || due[0].Customer.Name != "Mohammed" || due[1].Customer.Name != "Rakesh" {
		t.Fatalf("Due() later = %+v %v", due, err)
	}
	p, err := s.messages.Preview(ctx, MessageForm{CustomerID: older.Row.ID, Lang: "en"})
	if err != nil || p.Kind != "reminder" || !strings.Contains(p.Text, "₹780 is due on your khata since") {
		t.Fatalf("Preview(reminder) = %+v %v", p, err)
	}
	if _, err := s.messages.Open(ctx, MessageForm{CustomerID: older.Row.ID}); err != nil {
		t.Fatal(err)
	}
	due, _ = s.messages.Due(ctx)
	if due[0].LastReminded != s.now.UTC().Format(time.RFC3339) || due[1].LastReminded != "" {
		t.Fatalf("after a reminder: %+v", due)
	}
}

func TestMessages_SignedOutIsLocked(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	c := s.customerWithPhone(t, "Ramesh", "9000000101")
	s.signOut(t)
	for name, call := range map[string]func() error{
		"Preview": func() error { _, err := s.messages.Preview(ctx, MessageForm{CustomerID: c.Row.ID}); return err },
		"Open":    func() error { _, err := s.messages.Open(ctx, MessageForm{CustomerID: c.Row.ID}); return err },
		"Due":     func() error { _, err := s.messages.Due(ctx); return err },
	} {
		if w := wireOf(t, call()); w.Code != CodeLocked {
			t.Errorf("%s signed out = %+v", name, w)
		}
	}
	if len(s.links) != 0 {
		t.Fatal("opened WhatsApp while signed out")
	}
}
