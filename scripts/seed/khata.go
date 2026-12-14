package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite"
)

// Demo-only sign-in for seeded data folders. It opens nothing but a
// throwaway dev database; never reuse it anywhere real.
const (
	demoOwnerLogin    = "owner"
	demoOwnerPassword = "Counter@2580"
)

// demoCustomer is an invented customer and their khata, as entries made
// daysAgo days before now.
type demoCustomer struct {
	name, phone, note, limit string
	opening                  string
	entries                  []demoEntry
}

type demoEntry struct {
	daysAgo int
	kind    ledger.Kind
	amount  string
	note    string
	mistake bool // reversed by the owner right after
}

func u(days int, amount, note string) demoEntry {
	return demoEntry{daysAgo: days, kind: ledger.KindUdhaar, amount: amount, note: note}
}

func r(days int, amount, note string) demoEntry {
	return demoEntry{daysAgo: days, kind: ledger.KindReceived, amount: amount, note: note}
}

func wrong(e demoEntry) demoEntry { e.mistake = true; return e }

// method is how a demo payment came in: its note says UPI, or it was cash.
func (e demoEntry) method() ledger.Method {
	if e.note == "UPI" {
		return ledger.MethodUPI
	}
	return ledger.MethodCash
}

var demoCustomers = []demoCustomer{
	{name: "Ramesh Kumar", phone: "9000000101", note: "Gali 3", limit: "2000", opening: "640",
		entries: []demoEntry{u(18, "320", "atta 10 kg"), r(12, "500", "cash"), u(6, "185", "dal, sugar"), u(2, "1240", "monthly ration"), u(0, "90", "milk, bread")}},
	{name: "Sunita Sharma", phone: "9000000102", note: "Shiv Mandir lane",
		entries: []demoEntry{u(9, "450", "oil 2 L"), wrong(u(4, "1200", "")), u(4, "120", ""), r(1, "300", "UPI")}},
	{name: "Mohammed Irfan", phone: "9000000103", note: "Tailor shop",
		entries: []demoEntry{u(26, "780", "rice 25 kg"), u(15, "210", ""), r(3, "400", "cash")}},
	{name: "Lakshmi Iyer", note: "Flat 204",
		entries: []demoEntry{u(5, "95", "curd"), r(5, "95", "cash")}},
	{name: "Gurpreet Singh", phone: "9000000105", note: "Dhaba", limit: "5000",
		entries: []demoEntry{u(21, "2350", "bulk order"), u(11, "1980", "bulk order"), r(7, "2000", "cheque"), u(0, "860", "onions, tomatoes")}},
	{name: "Anita Devi", note: "Behind school",
		entries: []demoEntry{r(8, "500", "advance for month")}},
	{name: "Pooja Verma", phone: "9000000107",
		entries: []demoEntry{u(1, "60", "eggs"), u(0, "45", "biscuits")}},
	{name: "Rakesh Yadav", note: "Auto stand",
		entries: []demoEntry{u(33, "150", ""), u(29, "75", "")}},
	{name: "Kavita Joshi", phone: "9000000109", note: "Teacher",
		entries: []demoEntry{u(14, "340", ""), r(14, "340", "UPI"), u(3, "520", "Diwali sweets")}},
	{name: "Deepak Gupta", note: "Medical store",
		entries: []demoEntry{u(2, "230", "tea, sugar"), r(0, "230", "cash")}},
}

// seedKhata sets up the owner's demo login, then the demo customers with
// their entries back-dated over the last month.
func seedKhata(ctx context.Context, db *sqlite.DB, id sqlite.Identity) error {
	real := time.Now()
	now := real
	clock := func() time.Time { return now }
	access, err := auth.NewAccess(db, auth.Config{
		Store: id.Store, Device: id.Device, Now: clock, NewID: ids.New[[16]byte], Rand: rand.Reader, Hash: auth.DefaultHashParams,
	})
	if err != nil {
		return fmt.Errorf("access: %w", err)
	}
	owner, _, err := access.Setup(ctx, auth.SetupInput{
		Name: "Suresh Patel", Login: demoOwnerLogin, Password: demoOwnerPassword, Confirm: demoOwnerPassword,
	})
	if err != nil {
		return fmt.Errorf("owner: %w", err)
	}
	actor := auth.Actor{Person: owner.ID, Role: auth.RoleOwner}
	k, err := customers.Open(ctx, db, customers.Config{Store: id.Store, Device: id.Device, Now: clock, NewID: ids.New[[16]byte]})
	if err != nil {
		return fmt.Errorf("khata: %w", err)
	}
	for _, c := range demoCustomers {
		now = real.AddDate(0, 0, -40)
		row, err := k.Add(ctx, actor, customers.Input{Name: c.name, Phone: c.phone, Note: c.note, CreditLimit: c.limit})
		if err != nil {
			return fmt.Errorf("customer %s: %w", c.name, err)
		}
		if c.opening != "" {
			if _, err := k.AddOpening(ctx, actor, row.ID, ledger.Increase, c.opening, "from the paper book"); err != nil {
				return fmt.Errorf("opening %s: %w", c.name, err)
			}
		}
		for i, e := range c.entries {
			// Spread the day's entries over shop hours, oldest first.
			now = real.AddDate(0, 0, -e.daysAgo).Add(-time.Duration(len(c.entries)-i) * 37 * time.Minute)
			sv, err := k.AddEntry(ctx, actor, customers.EntryInput{Customer: row.ID, Kind: e.kind, Amount: e.amount, Note: e.note, Method: e.method(), Confirmed: true}) // demo history: warnings are expected (the ₹1200 slip)
			if err != nil {
				return fmt.Errorf("entry for %s: %w", c.name, err)
			}
			if e.mistake {
				now = now.Add(time.Minute)
				if _, err := k.Reverse(ctx, actor, row.ID, sv.Entry.ID, "typed ₹1200 instead of ₹120"); err != nil {
					return fmt.Errorf("reverse for %s: %w", c.name, err)
				}
			}
		}
	}
	fmt.Printf("khata: owner Suresh Patel (login %q, demo password %q), %d customers\n", demoOwnerLogin, demoOwnerPassword, len(demoCustomers))
	return nil
}
