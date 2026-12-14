package postgres_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/postgres"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// checksumQueries read every synced row of a laptop database in a fixed
// order. Times are compared to the microsecond, the cloud's precision.
var checksumQueries = map[string]string{
	"customers": `SELECT id, store_id, name, phone, note, ifnull(credit_limit_paise, ''), active,
		created_at, updated_at FROM customers ORDER BY id`,
	"categories": `SELECT id, store_id, ifnull(parent_id, ''), name, name_mr, active,
		created_at, updated_at, updated_by FROM categories ORDER BY id`,
	"products": `SELECT id, store_id, name, name_mr, brand, size, category, supplier, aliases, selling_paise,
		ifnull(mrp_paise, ''), ifnull(purchase_paise, ''), active, price_checked_at,
		created_at, updated_at, updated_by FROM products ORDER BY id`,
	"price_changes": `SELECT id, store_id, product_id, ifnull(old_selling_paise, ''), new_selling_paise,
		ifnull(old_mrp_paise, ''), ifnull(new_mrp_paise, ''), source, changed_by, changed_at
		FROM price_changes ORDER BY id`,
	"ledger_entries": `SELECT e.id, e.store_id, e.customer_id, e.kind, e.direction, e.amount_paise,
		ifnull(e.reverses_entry_id, ''), e.note, e.created_at, e.created_by, e.device_id,
		e.payment_method, s.seq FROM ledger_entries e JOIN ledger_entry_sync s ON s.entry_id = e.id ORDER BY e.id`,
	"people": `SELECT id, store_id, name, role, active FROM people ORDER BY id`,
}

// rows reads a query's result as strings, one per row.
func rows(t *testing.T, path, query string) [][]string {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // read-only test handle
	r, err := db.QueryContext(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close() //nolint:errcheck // read-only test handle
	cols, err := r.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for r.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := r.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		line := make([]string, len(vals))
		for i, v := range vals {
			line[i] = toString(v)
		}
		out = append(out, line)
	}
	if err := r.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func toString(v any) string {
	switch x := v.(type) {
	case []byte:
		return string(x)
	case string:
		return x
	case nil:
		return ""
	default:
		return fmt.Sprint(x)
	}
}

// sameRow compares two rows; times may differ by the cloud's rounding to
// the microsecond, and by nothing more.
func sameRow(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] == b[i] {
			continue
		}
		ta, errA := time.Parse(time.RFC3339Nano, a[i])
		tb, errB := time.Parse(time.RFC3339Nano, b[i])
		if errA != nil || errB != nil || ta.Sub(tb).Abs() > time.Microsecond {
			return false
		}
	}
	return true
}

func uploadAll(t *testing.T, s *shop, url string) {
	t.Helper()
	ctx := context.Background()
	cloud, err := postgres.Open(ctx, url, identity(s))
	if err != nil {
		t.Fatal(err)
	}
	defer cloud.Close()
	w := sync.NewWorker(s.db, func() sync.Cloud { return cloud }, time.Now, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if _, err := w.Once(ctx); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.db.PendingOps(ctx); n != 0 { //nolint:errcheck // checked by value
		t.Fatalf("%d changes not uploaded", n)
	}
}

// TestRestore_BackupWipeRestoreIsIdentical is the restore drill of
// AGENTS.md §12.2.5: a laptop's shop goes to the cloud, a new laptop
// restores it, and every synced row is the same.
func TestRestore_BackupWipeRestoreIsIdentical(t *testing.T) {
	url := testURL(t)
	freshSchema(t, url)
	ctx := context.Background()
	s := newShop(t)
	uploadAll(t, s, url)

	shops, err := postgres.ListShops(ctx, url)
	if err != nil || len(shops) != 1 {
		t.Fatalf("ListShops = %+v, %v", shops, err)
	}
	if got := shops[0]; got.ID != s.id.Store || got.Customers != 2 || got.Entries != 5 || got.LastEntry.IsZero() || got.Name != "Patel Kirana Stores" {
		t.Fatalf("shop = %+v", got)
	}
	snap, err := postgres.ReadSnapshot(ctx, url, s.id.Store)
	if err != nil {
		t.Fatal(err)
	}
	snap.AddMissingPeople()
	if err := snap.Check(); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "new-laptop.db")
	fresh, err := sqlite.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := fresh.Fresh(ctx); err != nil || !ok {
		t.Fatalf("Fresh = %v, %v", ok, err)
	}
	device := must(ids.New[ids.DeviceID]())(t)
	if err := fresh.Restore(ctx, &snap, device, time.Now()); err != nil {
		t.Fatal(err)
	}
	got, err := fresh.Totals(ctx)
	if err != nil || got != snap.Totals() {
		t.Fatalf("Totals = %+v, %v; cloud %+v", got, err, snap.Totals())
	}
	id, err := fresh.Bootstrap(ctx, time.Now())
	if err != nil || id.Store != s.id.Store || id.Owner != s.id.Owner || id.Device != device {
		t.Fatalf("identity = %+v, %v; old %+v", id, err, s.id)
	}
	k, err := customers.Open(ctx, fresh, customers.Config{Store: id.Store, Device: id.Device, Now: time.Now, NewID: ids.New[[16]byte]})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []ids.CustomerID{s.ramesh, s.sunita} {
		was, _ := s.db.Balance(ctx, s.id.Store, c) //nolint:errcheck // compared below
		now, _ := fresh.Balance(ctx, id.Store, c)  //nolint:errcheck // compared below
		if was != now || was == 0 {
			t.Errorf("customer %s: balance %d on the old laptop, %d restored", c, was, now)
		}
	}
	if k.Totals().Active != 2 {
		t.Errorf("restored customers = %+v", k.Totals())
	}
	if n, _ := fresh.PendingOps(ctx); n != 0 { //nolint:errcheck // checked by value
		t.Errorf("restore queued %d uploads", n)
	}
	if err := fresh.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.db.Close(ctx); err != nil {
		t.Fatal(err)
	}
	for table, q := range checksumQueries {
		a, b := rows(t, s.path, q), rows(t, path, q)
		if len(a) == 0 || len(a) != len(b) {
			t.Errorf("%s: %d rows on the old laptop, %d restored", table, len(a), len(b))
			continue
		}
		for i := range a {
			if !sameRow(a[i], b[i]) {
				t.Errorf("%s row %d:\n old %q\n new %q", table, i, a[i], b[i])
			}
		}
	}
}

func TestRestore_NothingToRestore(t *testing.T) {
	url := testURL(t)
	freshSchema(t, url)
	ctx := context.Background()
	if _, err := postgres.ListShops(ctx, url); !errors.Is(err, postgres.ErrNoCloudCopy) {
		t.Fatalf("no tables: %v", err)
	}
	if _, err := postgres.Migrate(ctx, url); err != nil {
		t.Fatal(err)
	}
	if _, err := postgres.ListShops(ctx, url); !errors.Is(err, postgres.ErrNoCloudCopy) {
		t.Fatalf("no shops: %v", err)
	}
	if _, err := postgres.ReadSnapshot(ctx, url, must(ids.New[ids.StoreID]())(t)); !errors.Is(err, postgres.ErrNoCloudCopy) {
		t.Fatalf("unknown shop: %v", err)
	}
	if _, err := postgres.ListShops(ctx, "not a url"); !errors.Is(err, postgres.ErrBadURL) {
		t.Fatalf("bad url: %v", err)
	}
	if _, err := postgres.ReadSnapshot(ctx, "postgres://nobody@127.0.0.1:1/none?connect_timeout=1", must(ids.New[ids.StoreID]())(t)); err == nil {
		t.Fatal("want an error for an unreachable database")
	}
}
