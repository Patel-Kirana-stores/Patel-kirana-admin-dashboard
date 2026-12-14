package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/whatsapp"
)

// TestClosedDB_EveryCallReportsAnError proves no method swallows a storage
// failure: each one either returns the error or wraps it.
func TestClosedDB_EveryCallReportsAnError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, path := openTemp(t)
	seed(t, db)
	if err := db.Close(ctx); err != nil {
		t.Fatal(err)
	}
	p := auth.Person{ID: testutil.ID[ids.PersonID](7), StoreID: storeA, Name: "R", Role: auth.RoleHelper, Active: true}
	c := customers.Customer{ID: custA, StoreID: storeA, Name: "R", Active: true}
	calls := map[string]func() error{
		"Customers":    func() error { _, err := db.Customers(ctx, storeA); return err },
		"Flows":        func() error { _, err := db.Flows(ctx, storeA); return err },
		"DayTotals":    func() error { _, err := db.DayTotals(ctx, storeA, testutil.T0, testutil.T0); return err },
		"SaveCustomer": func() error { return db.SaveCustomer(ctx, customers.Change{Customer: c, Op: opID(1)}) },
		"Owner":        func() error { _, err := db.Owner(ctx, storeA); return err },
		"OwnerLogin":   func() error { _, err := db.OwnerLogin(ctx); return err },
		"SaveLogin": func() error {
			return db.SaveLogin(ctx, auth.LoginChange{Login: auth.Login{Person: owner, Login: "abc"}, Person: &auth.PersonChange{Person: p, Op: opID(2)}})
		},
		"Failures":     func() error { _, _, err := db.Failures(ctx, owner); return err },
		"SetFailures":  func() error { return db.SetFailures(ctx, owner, 1, time.Time{}) },
		"Clear":        func() error { return db.ClearFailures(ctx, owner) },
		"LoadSession":  func() error { _, _, err := db.LoadSession(ctx); return err },
		"SaveSession":  func() error { return db.SaveSession(ctx, SessionRecord{Person: owner}) },
		"ClearSession": func() error { return db.ClearSession(ctx) },
		"Audit":        func() error { return db.Audit(ctx, auditEvent(1, "x")) },
		"AuditLog":     func() error { _, err := db.AuditLog(ctx, storeA, 5); return err },
		"BackupTo":     func() error { return db.BackupTo(ctx, path+".b") },
		"Balance":      func() error { _, err := db.Balance(ctx, storeA, custA); return err },
		"PendingOps":   func() error { _, err := db.PendingOps(ctx); return err },
		"StaleDays":    func() error { _, err := db.StaleDays(ctx); return err },
		"PeopleNames":  func() error { _, err := db.PeopleNames(ctx, storeA); return err },
		"Integrity":    func() error { return db.IntegrityCheck(ctx) },
		"Lookups":      func() error { _, err := db.Lookups(ctx, storeA); return err },
		"Changes":      func() error { _, err := db.PriceChangesSince(ctx, storeA, testutil.T0); return err },
		"RecordOpened": func() error {
			return db.RecordOpened(ctx, whatsapp.Opened{Customer: custA, Kind: whatsapp.KindReminder, Lang: whatsapp.English})
		},
		"MessageLang":   func() error { _, err := db.MessageLang(ctx); return err },
		"Messaged":      func() error { _, err := db.MessagedEntries(ctx, custA); return err },
		"LastReminders": func() error { _, err := db.LastReminders(ctx); return err },
		"Pending":       func() error { _, err := db.Pending(ctx, 10); return err },
		"Acknowledge":   func() error { return db.Acknowledge(ctx, []sync.Ack{{ID: opID(9)}}, testutil.T0) },
		"RefusedOps":    func() error { _, err := db.RefusedOps(ctx); return err },
	}
	for name, call := range calls {
		if err := call(); err == nil {
			t.Errorf("%s on a closed database returned nil", name)
		}
	}
}
