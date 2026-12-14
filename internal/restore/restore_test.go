package restore

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

const at = "2026-12-01T10:00:00.000000000Z"

var (
	store  = testutil.ID[ids.StoreID](1)
	owner  = testutil.ID[ids.PersonID](2)
	device = testutil.ID[ids.DeviceID](3)
)

type fakeCloud struct {
	snap sync.Snapshot
	err  error
}

func (f fakeCloud) ReadSnapshot(context.Context, string, ids.StoreID) (sync.Snapshot, error) {
	return f.snap, f.err
}

func shop() sync.Snapshot {
	cust := testutil.ID[ids.CustomerID](10)
	return sync.Snapshot{
		Store:     sync.StoreRow{ID: store, Name: "Patel Kirana Stores", CreatedAt: at},
		People:    []sync.PersonPayload{{ID: owner, StoreID: store, Name: "Suresh", Role: auth.RoleOwner, Active: true, CreatedAt: at, UpdatedAt: at}},
		Customers: []sync.CustomerPayload{{ID: cust, StoreID: store, Name: "Ramesh", Active: true, CreatedAt: at, UpdatedAt: at}},
		Entries: []sync.EntryRow{{
			LedgerEntryPayload: sync.LedgerEntryPayload{
				ID: testutil.ID[ids.EntryID](20), StoreID: store, CustomerID: cust, Kind: ledger.KindUdhaar, Direction: 1,
				AmountPaise: 33000, CreatedAt: at, CreatedBy: testutil.ID[ids.PersonID](9), DeviceID: device,
			},
			Seq: 4, ReceivedAt: at,
		}},
	}
}

func TestPrepareThenApply_SwapsTheDatabaseAndKeepsTheOldOne(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	p := PathsFor(filepath.Join(t.TempDir(), "data", "store.db"))
	if err := os.MkdirAll(filepath.Dir(p.DB), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{p.DB, p.DB + "-wal"} {
		if err := os.WriteFile(f, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Prepare(ctx, fakeCloud{snap: shop()}, "postgres://x", store, p, device, testutil.T0)
	if err != nil {
		t.Fatal(err)
	}
	// The entry's author had no row in the cloud: a placeholder stands in.
	if got.Entries != 1 || got.Customers != 1 || got.People != 2 || got.Balance != 33000 || got.LastSeq != 4 {
		t.Fatalf("totals = %+v", got)
	}
	if !Pending(p) {
		t.Fatal("not marked ready")
	}
	aside, err := Apply(p, testutil.T0)
	if err != nil || aside == "" {
		t.Fatalf("Apply = %q, %v", aside, err)
	}
	if b, err := os.ReadFile(filepath.Join(aside, "store.db-wal")); err != nil || string(b) != "old" {
		t.Fatalf("old database not kept: %v", err)
	}
	if Pending(p) {
		t.Fatal("still pending after Apply")
	}
	db, err := sqlite.Open(ctx, p.DB)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(ctx) //nolint:errcheck // test cleanup
	if n, err := db.Totals(ctx); err != nil || n != got {
		t.Fatalf("live totals = %+v, %v", n, err)
	}
	if again, err := Apply(p, testutil.T0); again != "" || err != nil {
		t.Fatalf("second Apply = %q, %v", again, err)
	}
}

func TestPrepare_RefusesAndLeavesNothingBehind(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	p := PathsFor(filepath.Join(t.TempDir(), "data", "store.db"))
	boom := errors.New("offline")
	if _, err := Prepare(ctx, fakeCloud{err: boom}, "u", store, p, device, testutil.T0); !errors.Is(err, boom) {
		t.Fatalf("cloud error: %v", err)
	}
	bad := shop()
	bad.Entries[0].AmountPaise = 0
	if _, err := Prepare(ctx, fakeCloud{snap: bad}, "u", store, p, device, testutil.T0); !errors.Is(err, sync.ErrSnapshot) {
		t.Fatalf("broken copy: %v", err)
	}
	if Pending(p) {
		t.Fatal("a refused restore is pending")
	}
	if _, err := os.Stat(p.Staged); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("staged file left: %v", err)
	}
}

func TestPrepare_ClearsAFailedWrite(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	p := PathsFor(filepath.Join(t.TempDir(), "data", "store.db"))
	s := shop()
	s.Customers[0].Name = "" // passes the cloud rules, refused by the laptop's CHECK
	if _, err := Prepare(ctx, fakeCloud{snap: s}, "u", store, p, device, testutil.T0); err == nil {
		t.Fatal("want the write error")
	}
	if Pending(p) {
		t.Fatal("a failed restore is pending")
	}
}

func TestApply_FinishesAnInterruptedSwap(t *testing.T) {
	t.Parallel()
	p := PathsFor(filepath.Join(t.TempDir(), "data", "store.db"))
	if err := os.MkdirAll(filepath.Dir(p.Ready), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.Ready, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	// The restored file was already moved into place before the stop.
	if aside, err := Apply(p, testutil.T0); aside != "" || err != nil {
		t.Fatalf("Apply = %q, %v", aside, err)
	}
	if Pending(p) {
		t.Fatal("still pending")
	}
}

// ready stages a complete restore by hand.
func ready(t *testing.T, p Paths) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p.Staged), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{p.Staged, p.Ready} {
		if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPrepare_FolderInTheWay(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	blocker := filepath.Join(dir, "data")
	if err := os.WriteFile(blocker, []byte("a file, not a folder"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := PathsFor(filepath.Join(blocker, "store.db"))
	if _, err := Prepare(context.Background(), fakeCloud{snap: shop()}, "u", store, p, device, testutil.T0); err == nil {
		t.Fatal("want an error when the restore folder can't be made")
	}
}

func TestApply_ReportsWhatBlocksIt(t *testing.T) {
	t.Parallel()
	t.Run("old database can't be moved aside", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		p := PathsFor(filepath.Join(root, "data", "store.db"))
		ready(t, p)
		if err := os.WriteFile(p.DB, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
		// A non-empty folder where the old file should go.
		taken := filepath.Join(root, "before-restore-"+testutil.T0.Format("2006-01-02-150405"), "store.db")
		if err := os.MkdirAll(filepath.Join(taken, "x"), 0o700); err != nil {
			t.Fatal(err)
		}
		if _, err := Apply(p, testutil.T0); err == nil {
			t.Fatal("want an error")
		}
		if !Pending(p) {
			t.Fatal("restore lost after a failed swap")
		}
	})
	t.Run("no room for the aside folder", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		p := PathsFor(filepath.Join(root, "data", "store.db"))
		ready(t, p)
		if err := os.WriteFile(filepath.Join(root, "before-restore-"+testutil.T0.Format("2006-01-02-150405")), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Apply(p, testutil.T0); err == nil {
			t.Fatal("want an error")
		}
	})
	t.Run("restored file can't take its place", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		p := PathsFor(filepath.Join(root, "data", "store.db"))
		ready(t, p)
		// The live name is a non-empty folder that won't move aside.
		if err := os.MkdirAll(filepath.Join(p.DB+"-shm", "x"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(root, "before-restore-"+testutil.T0.Format("2006-01-02-150405"), "store.db-shm", "y"), 0o700); err != nil {
			t.Fatal(err)
		}
		if _, err := Apply(p, testutil.T0); err == nil {
			t.Fatal("want an error")
		}
	})
}

func TestPrepare_RefusesACopyThatDoesNotAddUp(t *testing.T) {
	t.Parallel()
	p := PathsFor(filepath.Join(t.TempDir(), "data", "store.db"))
	s := shop()
	s.Customers = append(s.Customers, s.Customers[0]) // the same customer twice: one row locally
	if _, err := Prepare(context.Background(), fakeCloud{snap: s}, "u", store, p, device, testutil.T0); !errors.Is(err, ErrMismatch) {
		t.Fatalf("Prepare = %v, want ErrMismatch", err)
	}
	if Pending(p) {
		t.Fatal("a mismatched restore is pending")
	}
}
