package sqlite

import (
	"context"
	"errors"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite/sqlitedb"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func entryID(n uint64) ids.EntryID { return testutil.ID[ids.EntryID](n) }
func opID(n uint64) ids.OpID       { return testutil.ID[ids.OpID](n) }

func newEntry(t testing.TB, n uint64, customer ids.CustomerID, k ledger.Kind, amount money.Paise) ledger.Entry {
	t.Helper()
	e, err := ledger.New(ledger.Draft{
		ID: entryID(n), StoreID: storeA, CustomerID: customer, Kind: k,
		Direction: ledger.Increase, Amount: amount, Note: "test",
		CreatedAt: testutil.T0.Add(time.Duration(n) * time.Second),
		CreatedBy: owner, DeviceID: devA,
	})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func count(t *testing.T, db *DB, table string) int {
	t.Helper()
	var n int
	// table names are fixed strings from the tests, never input.
	if err := db.read.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM "+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAppendEntry_WritesEntryAndOutboxTogether(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	e := newEntry(t, 1, custA, ledger.KindUdhaar, 11000)
	if err := db.AppendEntry(ctx, e, opID(1)); err != nil {
		t.Fatal(err)
	}
	got, err := db.Entries(ctx, storeA, custA)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Entry != e || got[0].InCloud {
		t.Fatalf("Entries() = %+v, want [%+v] not in cloud", got, e)
	}
	var entity, payload string
	if err := db.read.QueryRowContext(ctx, "SELECT entity, payload FROM outbox WHERE entity_id = ?", e.ID.String()).
		Scan(&entity, &payload); err != nil {
		t.Fatal(err)
	}
	if entity != "ledger_entry" || !strings.Contains(payload, `"amount_paise":11000`) {
		t.Fatalf("outbox row = %s %s", entity, payload)
	}
	if n, err := db.PendingOps(ctx); err != nil || n != 1 {
		t.Fatalf("PendingOps() = %d, %v", n, err)
	}
}

func TestAppendEntry_FailureLeavesNeitherEntryNorOutbox(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	e := newEntry(t, 1, custA, ledger.KindUdhaar, 11000)
	if err := db.AppendEntry(ctx, e, opID(1)); err != nil {
		t.Fatal(err)
	}

	unknownCustomer := newEntry(t, 2, testutil.ID[ids.CustomerID](77), ledger.KindUdhaar, 500)
	replay := e
	tests := []struct {
		name string
		e    ledger.Entry
		op   ids.OpID
	}{
		{"replayed entry id", replay, opID(2)},
		{"reused outbox id", newEntry(t, 3, custA, ledger.KindUdhaar, 500), opID(1)},
		{"unknown customer", unknownCustomer, opID(3)},
	}
	for _, tt := range tests {
		if err := db.AppendEntry(ctx, tt.e, tt.op); err == nil {
			t.Errorf("%s: AppendEntry succeeded", tt.name)
		}
	}
	if n := count(t, db, "ledger_entries"); n != 1 {
		t.Fatalf("ledger_entries = %d rows, want 1", n)
	}
	if n := count(t, db, "outbox"); n != 1 {
		t.Fatalf("outbox = %d rows, want 1", n)
	}
}

func TestLedgerEntries_AreAppendOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	e := newEntry(t, 1, custA, ledger.KindUdhaar, 11000)
	if err := db.AppendEntry(ctx, e, opID(1)); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		"UPDATE ledger_entries SET amount_paise = 1",
		"UPDATE ledger_entries SET note = 'edited'",
		"DELETE FROM ledger_entries",
		"INSERT OR REPLACE INTO ledger_entries SELECT * FROM ledger_entries",
		"REPLACE INTO ledger_entries SELECT * FROM ledger_entries",
	} {
		if _, err := db.write.ExecContext(ctx, stmt); err == nil {
			t.Errorf("%q succeeded", stmt)
		}
	}
	if _, err := db.write.ExecContext(ctx,
		"INSERT INTO ledger_entry_sync (entry_id, seq, received_at) VALUES (?, 1, 't')", e.ID.String()); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{"UPDATE ledger_entry_sync SET seq = 2", "DELETE FROM ledger_entry_sync"} {
		if _, err := db.write.ExecContext(ctx, stmt); err == nil {
			t.Errorf("%q succeeded", stmt)
		}
	}
	got, err := db.Entries(ctx, storeA, custA)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Entry != e || !got[0].InCloud {
		t.Fatalf("entry changed or sync state lost: %+v", got)
	}
}

// insertRaw writes an entry bypassing the domain, to prove the database
// enforces the rules on its own.
func insertRaw(ctx context.Context, db *DB, id, customer, kind string, dir, amount int, reverses any, note string) error {
	_, err := db.write.ExecContext(ctx, `INSERT INTO ledger_entries
		(id, store_id, customer_id, kind, direction, amount_paise, reverses_entry_id, note, created_at, created_by, device_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 't', ?, ?)`,
		id, storeA.String(), customer, kind, dir, amount, reverses, note, owner.String(), devA.String())
	return err
}

func TestLedgerEntries_DatabaseEnforcesRules(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	base := newEntry(t, 1, custA, ledger.KindUdhaar, 11000)
	if err := db.AppendEntry(ctx, base, opID(1)); err != nil {
		t.Fatal(err)
	}
	b := base.ID.String()
	n := uint64(100)
	next := func() string { n++; return entryID(n).String() }
	tests := []struct {
		name     string
		customer string
		kind     string
		dir      int
		amount   int
		reverses any
		note     string
	}{
		{"zero amount", custA.String(), "udhaar", 1, 0, nil, ""},
		{"negative amount", custA.String(), "udhaar", 1, -5, nil, ""},
		{"above limit", custA.String(), "udhaar", 1, 100000001, nil, ""},
		{"unknown kind", custA.String(), "gift", 1, 100, nil, ""},
		{"udhaar decreasing", custA.String(), "udhaar", -1, 100, nil, ""},
		{"received increasing", custA.String(), "received", 1, 100, nil, ""},
		{"direction 0", custA.String(), "opening", 0, 100, nil, ""},
		{"udhaar with target", custA.String(), "udhaar", 1, 100, b, ""},
		{"reversal without target", custA.String(), "reversal", -1, 11000, nil, "r"},
		{"reversal without reason", custA.String(), "reversal", -1, 11000, b, "  "},
		{"reversal wrong amount", custA.String(), "reversal", -1, 100, b, "r"},
		{"reversal same direction", custA.String(), "reversal", 1, 11000, b, "r"},
		{"reversal other customer", custB.String(), "reversal", -1, 11000, b, "r"},
		{"reversal unknown target", custA.String(), "reversal", -1, 11000, entryID(999).String(), "r"},
		{"note too long", custA.String(), "udhaar", 1, 100, nil, strings.Repeat("a", 201)},
		{"unknown customer", testutil.ID[ids.CustomerID](55).String(), "udhaar", 1, 100, nil, ""},
	}
	for _, tt := range tests {
		if err := insertRaw(ctx, db, next(), tt.customer, tt.kind, tt.dir, tt.amount, tt.reverses, tt.note); err == nil {
			t.Errorf("%s: insert succeeded", tt.name)
		}
	}

	// A correct reversal goes in once; a second reversal of the same entry,
	// and a reversal of the reversal, do not.
	first := next()
	if err := insertRaw(ctx, db, first, custA.String(), "reversal", -1, 11000, b, "wrong customer"); err != nil {
		t.Fatalf("valid reversal: %v", err)
	}
	if err := insertRaw(ctx, db, next(), custA.String(), "reversal", -1, 11000, b, "again"); err == nil {
		t.Error("second reversal of the same entry succeeded")
	}
	if err := insertRaw(ctx, db, next(), custA.String(), "reversal", 1, 11000, first, "undo"); err == nil {
		t.Error("reversal of a reversal succeeded")
	}
	if bal, err := db.Balance(ctx, storeA, custA); err != nil || bal != 0 {
		t.Fatalf("Balance() = %d, %v; want 0", bal, err)
	}
}

// TestBalance_MatchesDomainSum checks, for random histories, that the SQL
// balance equals Σ direction × amount computed by the ledger package, and
// that entries read back rebuild an identical book.
func TestBalance_MatchesDomainSum(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	rng := rand.New(rand.NewPCG(7, 11))
	book := ledger.NewBook(storeA, custA)
	n := uint64(0)
	for i := 0; i < 300; i++ {
		n++
		var e ledger.Entry
		var err error
		entries := book.Entries()
		if len(entries) > 0 && rng.IntN(5) == 0 {
			target := entries[rng.IntN(len(entries))]
			if _, done := book.ReversedBy(target.ID); done || target.Kind == ledger.KindReversal {
				continue
			}
			e, err = book.Reverse(ledger.ReversalDraft{
				ID: entryID(n), Original: target.ID, Reason: "fix", CreatedAt: testutil.T0,
				CreatedBy: owner, Role: auth.RoleOwner, DeviceID: devA,
			})
		} else {
			kind := []ledger.Kind{ledger.KindUdhaar, ledger.KindReceived}[rng.IntN(2)]
			e = newEntry(t, n, custA, kind, money.Paise(1+rng.Int64N(50000)))
			err = book.Append(e)
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := db.AppendEntry(ctx, e, opID(n)); err != nil {
			t.Fatal(err)
		}
	}
	bal, err := db.Balance(ctx, storeA, custA)
	if err != nil {
		t.Fatal(err)
	}
	if bal != book.Balance() {
		t.Fatalf("SQL balance %d != domain balance %d", bal, book.Balance())
	}
	stored, err := db.Entries(ctx, storeA, custA)
	if err != nil {
		t.Fatal(err)
	}
	plain := make([]ledger.Entry, len(stored))
	for i := range stored {
		plain[i] = stored[i].Entry
	}
	reloaded, err := ledger.Load(storeA, custA, plain)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Balance() != bal || len(plain) != len(book.Entries()) {
		t.Fatalf("reloaded book differs: %d entries, balance %d", len(plain), reloaded.Balance())
	}
	if other, err := db.Balance(ctx, storeA, custB); err != nil || other != 0 {
		t.Fatalf("customer B balance = %d, %v", other, err)
	}
}

func TestEntries_RejectsCorruptRows(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	// A row whose created_at isn't in our layout can only come from outside
	// the app; reading it must fail loudly rather than show a wrong entry.
	if err := insertRaw(ctx, db, entryID(1).String(), custA.String(), "udhaar", 1, 100, nil, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Entries(ctx, storeA, custA); err == nil {
		t.Fatal("Entries() accepted a corrupt row")
	}
}

func BenchmarkAppendEntry(b *testing.B) {
	ctx := context.Background()
	db, _ := openTemp(b)
	seed(b, db)
	n := uint64(0)
	for b.Loop() {
		n++
		if err := db.AppendEntry(ctx, newEntry(b, n, custA, ledger.KindUdhaar, 11000), opID(n)); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEntries1000(b *testing.B) {
	ctx := context.Background()
	db, _ := openTemp(b)
	seed(b, db)
	for n := uint64(1); n <= 1000; n++ {
		if err := db.AppendEntry(ctx, newEntry(b, n, custA, ledger.KindUdhaar, 11000), opID(n)); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for b.Loop() {
		if _, err := db.Entries(ctx, storeA, custA); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBalance1000(b *testing.B) {
	ctx := context.Background()
	db, _ := openTemp(b)
	seed(b, db)
	for n := uint64(1); n <= 1000; n++ {
		if err := db.AppendEntry(ctx, newEntry(b, n, custA, ledger.KindUdhaar, 11000), opID(n)); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for b.Loop() {
		if _, err := db.Balance(ctx, storeA, custA); err != nil {
			b.Fatal(err)
		}
	}
}

func TestEntries_RejectsOutOfRangeDirection(t *testing.T) {
	t.Parallel()
	row := sqlitedb.ListLedgerEntriesRow{
		ID: entryID(1).String(), StoreID: storeA.String(), CustomerID: custA.String(),
		Kind: "udhaar", Direction: 257, AmountPaise: 100, CreatedAt: formatTime(testutil.T0),
		CreatedBy: owner.String(), DeviceID: devA.String(),
	}
	if _, err := entryFromRow(&row); !errors.Is(err, ledger.ErrDirectionInvalid) {
		t.Fatalf("entryFromRow(direction 257) = %v, want ErrDirectionInvalid", err)
	}
}
