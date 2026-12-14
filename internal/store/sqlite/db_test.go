package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

var (
	storeA = testutil.ID[ids.StoreID](1)
	owner  = testutil.ID[ids.PersonID](1)
	helper = testutil.ID[ids.PersonID](2)
	custA  = testutil.ID[ids.CustomerID](1)
	custB  = testutil.ID[ids.CustomerID](2)
	devA   = testutil.ID[ids.DeviceID](1)
)

// openTemp opens a fresh database file in the test's temp folder.
func openTemp(t testing.TB) (*DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data", "store.db")
	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(context.Background()); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return db, path
}

// seed adds a store, an owner, a helper and two customers.
func seed(t testing.TB, db *DB) {
	t.Helper()
	ctx := context.Background()
	steps := []error{
		db.CreateStore(ctx, storeA, "Patel Kirana Stores", testutil.T0),
		db.CreatePerson(ctx, storeA, owner, "Owner", auth.RoleOwner, nil, testutil.T0),
		db.CreatePerson(ctx, storeA, helper, "Helper", auth.RoleHelper, nil, testutil.T0),
		db.CreateCustomer(ctx, storeA, custA, "Ramesh P.", "", "near temple", testutil.T0),
		db.CreateCustomer(ctx, storeA, custB, "Sunita", "", "", testutil.T0),
	}
	for _, err := range steps {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func pragma(t *testing.T, db *sql.DB, name string) string {
	t.Helper()
	var v string
	if err := db.QueryRowContext(context.Background(), "PRAGMA "+name).Scan(&v); err != nil {
		t.Fatalf("PRAGMA %s: %v", name, err)
	}
	return v
}

func TestOpen_AppliesPragmasToWriterAndReaders(t *testing.T) {
	t.Parallel()
	db, _ := openTemp(t)
	want := map[string]string{
		"journal_mode":       "wal",
		"synchronous":        "2", // FULL
		"foreign_keys":       "1",
		"busy_timeout":       "5000",
		"temp_store":         "2", // MEMORY
		"recursive_triggers": "1",
	}
	for name, v := range want {
		if got := pragma(t, db.write, name); got != v {
			t.Errorf("writer %s = %s, want %s", name, got, v)
		}
		if got := pragma(t, db.read, name); got != v {
			t.Errorf("reader %s = %s, want %s", name, got, v)
		}
	}
	if got := pragma(t, db.read, "query_only"); got != "1" {
		t.Errorf("reader query_only = %s, want 1", got)
	}
	if got := pragma(t, db.write, "query_only"); got != "0" {
		t.Errorf("writer query_only = %s, want 0", got)
	}
}

func TestMigrations_ApplyToEmptyDBAndAreIdempotent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, path := openTemp(t)
	tables := map[string]bool{}
	rows, err := db.read.QueryContext(ctx, "SELECT name FROM sqlite_schema WHERE type IN ('table','trigger')")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		tables[n] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"stores", "people", "customers", "ledger_entries", "ledger_entry_sync", "outbox", "sync_state",
		"ledger_entries_no_update", "ledger_entries_no_delete", "ledger_entries_reversal_mirrors",
		"ledger_entry_sync_no_update", "ledger_entry_sync_no_delete",
	} {
		if !tables[want] {
			t.Errorf("missing %s after migrations", want)
		}
	}

	// A second open of the same file runs no migration and keeps the data.
	seed(t, db)
	again, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	defer func() {
		if err := again.Close(ctx); err != nil {
			t.Error(err)
		}
	}()
	var n int
	if err := again.read.QueryRowContext(ctx, "SELECT COUNT(*) FROM customers").Scan(&n); err != nil || n != 2 {
		t.Fatalf("customers after reopen = %d, %v", n, err)
	}
}

func TestReaders_CannotWrite(t *testing.T) {
	t.Parallel()
	db, _ := openTemp(t)
	_, err := db.read.ExecContext(context.Background(),
		"INSERT INTO stores (id, name, created_at, updated_at) VALUES (?, 'x', 't', 't')", storeA.String())
	if err == nil {
		t.Fatal("insert through the read pool succeeded")
	}
}

func TestOpen_FailsOnUnusablePath(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	blocker := filepath.Join(dir, "file")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(context.Background(), filepath.Join(blocker, "store.db")); err == nil {
		t.Fatal("Open under a regular file succeeded")
	}
	notDB := filepath.Join(dir, "garbage.db")
	if err := os.WriteFile(notDB, []byte(strings.Repeat("not a database ", 100)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(context.Background(), notDB); err == nil {
		t.Fatal("Open of a non-database file succeeded")
	}
}

func TestClose_CheckpointsTheWAL(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "store.db")
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	seed(t, db)
	if err := db.IntegrityCheck(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(ctx); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path + "-wal")
	if err == nil && info.Size() != 0 {
		t.Fatalf("WAL still holds %d bytes after Close", info.Size())
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

func TestCreatePerson_RejectsUnknownRole(t *testing.T) {
	t.Parallel()
	db, _ := openTemp(t)
	seed(t, db)
	err := db.CreatePerson(context.Background(), storeA, testutil.ID[ids.PersonID](9), "X", "admin", nil, testutil.T0)
	if !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("CreatePerson(admin) = %v", err)
	}
}

func TestCreate_RejectsDuplicatesAndBadRows(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	for name, err := range map[string]error{
		"duplicate store":         db.CreateStore(ctx, storeA, "Again", testutil.T0),
		"store with empty name":   db.CreateStore(ctx, testutil.ID[ids.StoreID](5), "", testutil.T0),
		"person in unknown store": db.CreatePerson(ctx, testutil.ID[ids.StoreID](5), testutil.ID[ids.PersonID](5), "X", auth.RoleHelper, nil, testutil.T0),
		"customer with long note": db.CreateCustomer(ctx, storeA, testutil.ID[ids.CustomerID](5), "X", "", strings.Repeat("a", 201), testutil.T0),
	} {
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
