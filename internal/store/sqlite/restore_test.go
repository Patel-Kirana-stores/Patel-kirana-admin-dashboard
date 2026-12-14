package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

const at = "2026-12-01T10:00:00.000000000Z"

// cloudCopy is a small snapshot as the cloud would hand it over.
func cloudCopy() *sync.Snapshot {
	parent := testutil.ID[ids.CategoryID](20)
	cust := testutil.ID[ids.CustomerID](30)
	prod := testutil.ID[ids.ProductID](40)
	first := testutil.ID[ids.EntryID](50)
	limit, mrp := money.Paise(500000), money.Paise(13500)
	entry := func(n uint64, seq int64, kind ledger.Kind, dir int8, amount money.Paise) sync.EntryRow {
		return sync.EntryRow{
			LedgerEntryPayload: sync.LedgerEntryPayload{
				ID: testutil.ID[ids.EntryID](n), StoreID: storeA, CustomerID: cust, Kind: kind, Direction: dir,
				AmountPaise: amount, CreatedAt: at, CreatedBy: owner, DeviceID: devA,
			},
			Seq: seq, ReceivedAt: at,
		}
	}
	reversal := entry(52, 12, ledger.KindReversal, -1, 9000)
	reversal.ReversesEntryID, reversal.Note = &first, "wrong amount"
	return &sync.Snapshot{
		Store: sync.StoreRow{ID: storeA, Name: "Patel Kirana Stores", CreatedAt: at},
		People: []sync.PersonPayload{
			{ID: owner, StoreID: storeA, Name: "Suresh", Role: auth.RoleOwner, Active: true, CreatedAt: at, UpdatedAt: at},
			{ID: testutil.ID[ids.PersonID](2), StoreID: storeA, Name: "Raju", Role: auth.RoleHelper, CreatedAt: at, UpdatedAt: at},
		},
		Customers: []sync.CustomerPayload{{ID: cust, StoreID: storeA, Name: "Ramesh", Phone: "9000000101", CreditLimitPaise: &limit, Active: true, CreatedAt: at, UpdatedAt: at}},
		Categories: []sync.CategoryPayload{
			{ID: parent, StoreID: storeA, Name: "Grains", Active: true, CreatedAt: at, UpdatedAt: at, UpdatedBy: owner},
			{ID: testutil.ID[ids.CategoryID](21), StoreID: storeA, ParentID: &parent, Name: "Rice", Active: true, CreatedAt: at, UpdatedAt: at, UpdatedBy: owner},
		},
		Products: []sync.ProductPayload{{
			ID: prod, StoreID: storeA, Name: "Basmati Rice", Aliases: []string{"chawal"}, SellingPaise: 12500, MRPPaise: &mrp,
			Active: true, PriceCheckedAt: at, CreatedAt: at, UpdatedAt: at, UpdatedBy: owner,
		}},
		PriceChanges: []sync.PriceChangeRow{{ProductID: prod, PriceChangePayload: sync.PriceChangePayload{
			ID: testutil.ID[ids.PriceChangeID](60), NewSellingPaise: 12500, NewMRPPaise: &mrp, Source: "manual", ChangedBy: owner, ChangedAt: at,
		}}},
		Entries: []sync.EntryRow{entry(50, 10, ledger.KindUdhaar, 1, 9000), entry(51, 11, ledger.KindReceived, -1, 2000), reversal},
	}
}

func TestRestore_WritesTheWholeCopyMarkedAsSaved(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	if ok, err := db.Fresh(ctx); err != nil || !ok {
		t.Fatalf("Fresh = %v, %v", ok, err)
	}
	snap := cloudCopy()
	if err := snap.Check(); err != nil {
		t.Fatal(err)
	}
	device := testutil.ID[ids.DeviceID](9)
	if err := db.Restore(ctx, snap, device, testutil.T0); err != nil {
		t.Fatal(err)
	}
	got, err := db.Totals(ctx)
	if err != nil || got != snap.Totals() {
		t.Fatalf("Totals = %+v, %v; want %+v", got, err, snap.Totals())
	}
	if got.Balance != -2000 {
		t.Fatalf("balance = %d", got.Balance)
	}
	id, err := db.Bootstrap(ctx, testutil.T0)
	if err != nil || id.Store != storeA || id.Device != device || id.Owner != owner || id.OwnerName != "Suresh" {
		t.Fatalf("identity = %+v, %v", id, err)
	}
	if n, err := db.PendingOps(ctx); err != nil || n != 0 {
		t.Fatalf("pending = %d, %v", n, err)
	}
	if ok, _ := db.Fresh(ctx); ok { //nolint:errcheck // checked by value
		t.Fatal("a restored shop counts as fresh")
	}
	if names, _ := db.PeopleNames(ctx, storeA); names[testutil.ID[ids.PersonID](2)] != "Raju" { //nolint:errcheck // checked by value
		t.Fatalf("people = %v", names)
	}
	// A second restore into the same file would mix two copies.
	if err := db.Restore(ctx, snap, device, testutil.T0); !errors.Is(err, ErrNotEmpty) {
		t.Fatalf("second restore: %v", err)
	}
}

func TestRestore_RefusesAShopInUseAndRollsBackOnError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	if err := db.Restore(ctx, cloudCopy(), devA, testutil.T0); !errors.Is(err, ErrNotEmpty) {
		t.Fatalf("restore over a shop: %v", err)
	}

	broken, _ := openTemp(t)
	snap := cloudCopy()
	snap.Entries[1].CustomerID = testutil.ID[ids.CustomerID](99) // no such customer
	if err := broken.Restore(ctx, snap, devA, testutil.T0); err == nil {
		t.Fatal("want the foreign key error")
	}
	if got, err := broken.Totals(ctx); err != nil || got != (sync.Totals{}) {
		t.Fatalf("after a failed restore: %+v, %v", got, err)
	}
	if ok, _ := broken.Fresh(ctx); !ok { //nolint:errcheck // checked by value
		t.Fatal("a failed restore left rows behind")
	}
}

func TestRestore_EachTableReportsItsError(t *testing.T) {
	t.Parallel()
	other := testutil.ID[ids.PersonID](77) // not in People: breaks a foreign key
	breaks := map[string]func(s *sync.Snapshot){
		"person":       func(s *sync.Snapshot) { s.People[1].Role = "boss" },
		"inactive":     func(s *sync.Snapshot) { s.People[1].Name = "" },
		"customer":     func(s *sync.Snapshot) { s.Customers[0].Name = "" },
		"category":     func(s *sync.Snapshot) { s.Categories[0].UpdatedBy = other },
		"product":      func(s *sync.Snapshot) { s.Products[0].UpdatedBy = other },
		"price change": func(s *sync.Snapshot) { s.PriceChanges[0].ChangedBy = other },
		"entry sync":   func(s *sync.Snapshot) { s.Entries[1].Seq = s.Entries[0].Seq },
	}
	for name, breakIt := range breaks {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			db, _ := openTemp(t)
			snap := cloudCopy()
			breakIt(snap)
			if err := db.Restore(context.Background(), snap, devA, testutil.T0); err == nil {
				t.Fatal("want an error")
			}
		})
	}
}
