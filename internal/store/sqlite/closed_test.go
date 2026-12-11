package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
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
		"People":       func() error { _, err := db.People(ctx, storeA); return err },
		"SavePerson":   func() error { return db.SavePerson(ctx, auth.PersonChange{Person: p, New: true, Op: opID(2)}) },
		"UpdatePerson": func() error { return db.SavePerson(ctx, auth.PersonChange{Person: p, Op: opID(3)}) },
		"PINFailures":  func() error { _, _, err := db.PINFailures(ctx, owner); return err },
		"SetFailures":  func() error { return db.SetPINFailures(ctx, owner, 1, time.Time{}) },
		"Clear":        func() error { return db.ClearPINFailures(ctx, owner) },
		"Audit":        func() error { return db.Audit(ctx, auditEvent(1, "x")) },
		"AuditLog":     func() error { _, err := db.AuditLog(ctx, storeA, 5); return err },
		"AutoLock":     func() error { _, err := db.AutoLockMinutes(ctx); return err },
		"SetAutoLock":  func() error { return db.SetAutoLockMinutes(ctx, 5) },
		"BackupTo":     func() error { return db.BackupTo(ctx, path+".b") },
		"Balance":      func() error { _, err := db.Balance(ctx, storeA, custA); return err },
		"PendingOps":   func() error { _, err := db.PendingOps(ctx); return err },
		"StaleDays":    func() error { _, err := db.StaleDays(ctx); return err },
		"PeopleNames":  func() error { _, err := db.PeopleNames(ctx, storeA); return err },
		"Integrity":    func() error { return db.IntegrityCheck(ctx) },
		"Lookups":      func() error { _, err := db.Lookups(ctx, storeA); return err },
		"Changes":      func() error { _, err := db.PriceChangesSince(ctx, storeA, testutil.T0); return err },
	}
	for name, call := range calls {
		if err := call(); err == nil {
			t.Errorf("%s on a closed database returned nil", name)
		}
	}
}
