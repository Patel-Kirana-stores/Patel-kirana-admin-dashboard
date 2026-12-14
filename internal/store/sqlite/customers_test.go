package sqlite

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func openKhata(t *testing.T, db *DB, now *time.Time) *customers.Khata {
	t.Helper()
	k, err := customers.Open(context.Background(), db, customers.Config{
		Store: storeA, Device: devA, Now: func() time.Time { return *now }, NewID: ids.New[[16]byte],
	})
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// TestKhata_OverRealSQLite runs the khata flows against the database and
// checks a restart rebuilds the same balances from the stored entries.
func TestKhata_OverRealSQLite(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	now := testutil.T0
	k := openKhata(t, db, &now)
	ownerA := auth.Actor{Person: owner, Role: auth.RoleOwner}
	c, err := k.Add(ctx, ownerA, customers.Input{Name: "Mohan", Phone: "+91 98765 43210", Note: "Gali 3", CreditLimit: "1000"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := k.AddOpening(ctx, ownerA, c.ID, ledger.Increase, "1240", "paper book"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	e, err := k.AddEntry(ctx, auth.Actor{Person: helper, Role: auth.RoleHelper}, customers.EntryInput{Customer: c.ID, Kind: ledger.KindReceived, Method: ledger.MethodCash, Amount: "240"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := k.Reverse(ctx, ownerA, c.ID, e.Entry.ID, "cheque bounced"); err != nil {
		t.Fatal(err)
	}
	if _, err := k.Update(ctx, ownerA, c.ID, customers.Input{Name: "Mohan Lal", Phone: "9876543210"}); err != nil {
		t.Fatal(err)
	}
	again := openKhata(t, db, &now)
	r, ok := again.Get(c.ID)
	if !ok || r.Balance != money.Paise(124000) || r.Name != "Mohan Lal" || r.CreditLimit != 0 || r.Entries != 3 {
		t.Fatalf("after restart: %+v", r)
	}
	if !r.OwingSince.Equal(testutil.T0) {
		t.Fatalf("OwingSince = %v", r.OwingSince)
	}
	// Seeded customers come back too, with nothing owed.
	if r, ok := again.Get(custA); !ok || r.Balance != 0 || r.Name != "Ramesh P." {
		t.Fatalf("seeded = %+v", r)
	}
	if n := count(t, db, "audit_log"); n != 1 {
		t.Fatalf("audit rows = %d", n)
	}
	// customer ×2 (add, update) + ledger ×3.
	if n := count(t, db, "outbox WHERE entity = 'customer'"); n != 2 {
		t.Fatalf("customer outbox rows = %d", n)
	}
	var payload string
	if err := db.read.QueryRowContext(ctx, "SELECT payload FROM outbox WHERE entity = 'customer' ORDER BY rowid DESC LIMIT 1").Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var p map[string]any
	if err := json.Unmarshal([]byte(payload), &p); err != nil || p["name"] != "Mohan Lal" || p["credit_limit_paise"] != nil || p["updated_by"] != owner.String() {
		t.Fatalf("payload = %s", payload)
	}
}

func TestDayTotals_CountsOnlyTheDayAndSkipsReversed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	mk := func(n uint64, k ledger.Kind, amt money.Paise, at time.Time) ledger.Entry {
		method := ledger.Method("")
		if k == ledger.KindReceived {
			method = ledger.MethodUPI
			if amt%2 == 1 {
				method = ledger.MethodCash
			}
		}
		e, err := ledger.New(ledger.Draft{ID: entryID(n), StoreID: storeA, CustomerID: custA, Kind: k, Amount: amt, CreatedAt: at, CreatedBy: owner, DeviceID: devA, Method: method})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	day := time.Date(2026, 12, 10, 18, 30, 0, 0, time.UTC) // 11 Dec 00:00 IST
	entries := []ledger.Entry{
		mk(1, ledger.KindUdhaar, 1000, day.Add(-time.Nanosecond)), // yesterday
		mk(2, ledger.KindUdhaar, 2000, day),
		mk(3, ledger.KindUdhaar, 4000, day.Add(23*time.Hour)),
		mk(4, ledger.KindReceived, 500, day.Add(time.Hour)),
		mk(5, ledger.KindUdhaar, 8000, day.Add(2*time.Hour)), // reversed below
		mk(6, ledger.KindReceived, 9, day.Add(24*time.Hour)), // tomorrow
		mk(8, ledger.KindReceived, 301, day.Add(4*time.Hour)),
	}
	for i, e := range entries {
		if err := db.AppendEntry(ctx, e, opID(uint64(i+10))); err != nil {
			t.Fatal(err)
		}
	}
	b, err := ledger.Load(storeA, custA, entries)
	if err != nil {
		t.Fatal(err)
	}
	rev, err := b.Reverse(ledger.ReversalDraft{ID: entryID(7), Original: entryID(5), Reason: "x", CreatedAt: day.Add(3 * time.Hour), CreatedBy: owner, Role: auth.RoleOwner, DeviceID: devA})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AppendEntry(ctx, rev, opID(99)); err != nil {
		t.Fatal(err)
	}
	got, err := db.DayTotals(ctx, storeA, day, day.Add(24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if got != (customers.DayTotals{Given: 6000, GivenEntries: 2, Received: 801, ReceivedEntries: 2, ReceivedCash: 301, ReceivedUPI: 500}) {
		t.Fatalf("DayTotals = %+v", got)
	}
	flows, err := db.Flows(ctx, storeA)
	if err != nil || len(flows) != 8 || flows[7].Signed != -8000 || flows[7].Kind != ledger.KindReversal {
		t.Fatalf("Flows = %+v %v", flows, err)
	}
}

func TestSaveCustomer_RejectsBadRowsAtomically(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	before := count(t, db, "outbox")
	bad := customers.Customer{ID: testutil.ID[ids.CustomerID](9), StoreID: storeA, Name: strings.Repeat("x", 300), Active: true, CreatedAt: testutil.T0, UpdatedAt: testutil.T0}
	if err := db.SaveCustomer(ctx, customers.Change{Customer: bad, By: owner, Op: opID(50), Device: devA}); err == nil {
		t.Fatal("a 300-character name passed the CHECK")
	}
	if count(t, db, "outbox") != before {
		t.Fatal("outbox row written without its customer")
	}
	// A customer row may not move to another store through an upsert.
	moved := customers.Customer{ID: custA, StoreID: testutil.ID[ids.StoreID](2), Name: "X", Active: true, CreatedAt: testutil.T0, UpdatedAt: testutil.T0}
	_ = db.SaveCustomer(ctx, customers.Change{Customer: moved, By: owner, Op: opID(51), Device: devA}) //nolint:errcheck // either outcome is fine; the row must stay put
	all, err := db.Customers(ctx, storeA)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range all {
		if c.ID == custA && c.Name != "Ramesh P." {
			t.Fatalf("store A's customer was overwritten: %+v", c)
		}
	}
}
