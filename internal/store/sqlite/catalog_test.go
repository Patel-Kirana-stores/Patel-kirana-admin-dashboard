package sqlite

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func productID(n uint64) ids.ProductID { return testutil.ID[ids.ProductID](n) }

func newProduct(n uint64, name string, selling money.Paise) catalog.Product {
	return catalog.Product{
		ID: productID(n), StoreID: storeA, Name: name, Brand: "Tata", Size: "1 kg",
		Aliases: []string{"नमक", "namak"}, Selling: selling, Active: true,
		PriceCheckedAt: testutil.T0, CreatedAt: testutil.T0, UpdatedAt: testutil.T0, UpdatedBy: owner,
	}
}

func change(p catalog.Product, op uint64, price *catalog.PriceChange) catalog.Change {
	return catalog.Change{Product: p, Price: price, Op: opID(op), Device: devA}
}

func priceChange(n uint64, p catalog.Product, oldSelling money.Paise, at time.Time) *catalog.PriceChange {
	return &catalog.PriceChange{
		ID: testutil.ID[ids.PriceChangeID](n), StoreID: p.StoreID, ProductID: p.ID,
		OldSelling: oldSelling, NewSelling: p.Selling, NewMRP: p.MRP,
		Source: catalog.SourceManual, ChangedBy: owner, ChangedAt: at,
	}
}

func TestSaveProducts_RoundTripWithHistoryAndOutbox(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	p := newProduct(1, "Tata Salt", 2800)
	if err := db.SaveProducts(ctx, []catalog.Change{change(p, 1, priceChange(1, p, 0, testutil.T0))}); err != nil {
		t.Fatal(err)
	}
	// Edit: new price and MRP, a purchase price, deactivated.
	edited := p
	edited.Selling, edited.MRP, edited.Purchase, edited.Active = 3000, 3200, 2500, false
	edited.Aliases = nil
	edited.UpdatedAt = testutil.T0.Add(time.Hour)
	if err := db.SaveProducts(ctx, []catalog.Change{change(edited, 2, priceChange(2, edited, 2800, edited.UpdatedAt))}); err != nil {
		t.Fatal(err)
	}
	got, err := db.Products(ctx, storeA)
	if err != nil {
		t.Fatal(err)
	}
	edited.Aliases = []string{}
	if len(got) != 1 || !equalProduct(got[0], edited) {
		t.Fatalf("Products() = %+v\nwant %+v", got, edited)
	}
	h, err := db.PriceHistory(ctx, storeA, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(h) != 2 || h[0].NewSelling != 3000 || h[0].OldSelling != 2800 || h[0].NewMRP != 3200 || h[1].OldSelling != 0 {
		t.Fatalf("history = %+v, want newest first", h)
	}
	if n := count(t, db, "outbox WHERE entity = 'product'"); n != 2 {
		t.Fatalf("product outbox rows = %d, want 2", n)
	}
	var payload string
	if err := db.read.QueryRowContext(ctx, "SELECT payload FROM outbox WHERE id = ?", opID(2).String()).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"selling_paise":3000`, `"active":false`, `"old_selling_paise":2800`} {
		if !strings.Contains(payload, want) {
			t.Errorf("outbox payload lacks %s: %s", want, payload)
		}
	}
}

func equalProduct(a, b catalog.Product) bool {
	return slices.Equal(a.Aliases, b.Aliases) && a.ID == b.ID && a.StoreID == b.StoreID &&
		a.Name == b.Name && a.NameMr == b.NameMr && a.Brand == b.Brand && a.Size == b.Size && a.Category == b.Category &&
		a.Supplier == b.Supplier && a.Selling == b.Selling && a.MRP == b.MRP && a.Purchase == b.Purchase &&
		a.Active == b.Active && a.PriceCheckedAt.Equal(b.PriceCheckedAt) && a.CreatedAt.Equal(b.CreatedAt) &&
		a.UpdatedAt.Equal(b.UpdatedAt) && a.UpdatedBy == b.UpdatedBy
}

func TestSaveProducts_FailureRollsBackTheWholeBatch(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	good := newProduct(1, "Tata Salt", 2800)
	bad := newProduct(2, "Sugar", 5000)
	bad.MRP = 4000 // selling above MRP: refused by the table's CHECK
	err := db.SaveProducts(ctx, []catalog.Change{change(good, 1, priceChange(1, good, 0, testutil.T0)), change(bad, 2, nil)})
	if err == nil {
		t.Fatal("batch with an invalid product saved")
	}
	for _, table := range []string{"products", "price_changes", "outbox"} {
		if n := count(t, db, table); n != 0 {
			t.Errorf("%s has %d rows after a failed batch", table, n)
		}
	}
}

func TestSaveProducts_RefusesAnotherStoresProduct(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	storeB := testutil.ID[ids.StoreID](2)
	if err := db.CreateStore(ctx, storeB, "Other", testutil.T0); err != nil {
		t.Fatal(err)
	}
	p := newProduct(1, "Tata Salt", 2800)
	if err := db.SaveProducts(ctx, []catalog.Change{change(p, 1, nil)}); err != nil {
		t.Fatal(err)
	}
	hijack := p
	hijack.StoreID, hijack.Selling = storeB, 1
	if err := db.SaveProducts(ctx, []catalog.Change{change(hijack, 2, nil)}); !errors.Is(err, ErrWrongStore) {
		t.Fatalf("err = %v, want ErrWrongStore", err)
	}
	got, err := db.Products(ctx, storeA)
	if err != nil || got[0].Selling != 2800 {
		t.Fatalf("product changed by another store: %+v %v", got, err)
	}
	if n := count(t, db, "outbox"); n != 1 {
		t.Fatalf("outbox = %d rows, want 1", n)
	}
	if other, _ := db.Products(ctx, storeB); len(other) != 0 {
		t.Fatal("store B sees store A's products")
	}
}

func TestPriceChanges_AreAppendOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	p := newProduct(1, "Tata Salt", 2800)
	if err := db.SaveProducts(ctx, []catalog.Change{change(p, 1, priceChange(1, p, 0, testutil.T0))}); err != nil {
		t.Fatal(err)
	}
	id := testutil.ID[ids.PriceChangeID](1).String()
	for _, stmt := range []string{
		"UPDATE price_changes SET new_selling_paise = 1",
		"DELETE FROM price_changes",
		"INSERT OR REPLACE INTO price_changes (id, store_id, product_id, new_selling_paise, source, changed_by, changed_at) " +
			"SELECT id, store_id, product_id, 1, source, changed_by, changed_at FROM price_changes WHERE id = '" + id + "'",
	} {
		if _, err := db.write.ExecContext(ctx, stmt); err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%q: err = %v, want append-only refusal", stmt, err)
		}
	}
}

func TestProducts_DatabaseRules(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	insert := func(selling, mrp any, aliases string) error {
		_, err := db.write.ExecContext(ctx, `INSERT INTO products
			(id, store_id, name, aliases, selling_paise, mrp_paise, price_checked_at, created_at, updated_at, updated_by)
			VALUES (?, ?, 'X', ?, ?, ?, 't', 't', 't', ?)`,
			productID(99).String(), storeA.String(), aliases, selling, mrp, owner.String())
		return err
	}
	tests := []struct {
		name         string
		selling, mrp any
		aliases      string
	}{
		{"zero price", 0, nil, "[]"},
		{"above the entry limit", 100000001, nil, "[]"},
		{"selling above MRP", 500, 400, "[]"},
		{"aliases not JSON", 500, nil, "namak"},
		{"aliases an object", 500, nil, `{"a":1}`},
	}
	for _, tt := range tests {
		if err := insert(tt.selling, tt.mrp, tt.aliases); err == nil {
			t.Errorf("%s: accepted", tt.name)
		}
	}
	if err := insert(500, 500, `["ok"]`); err != nil {
		t.Fatalf("valid row refused: %v", err)
	}
}

func TestProducts_CorruptRowIsReported(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	if _, err := db.write.ExecContext(ctx, `INSERT INTO products
		(id, store_id, name, selling_paise, price_checked_at, created_at, updated_at, updated_by)
		VALUES (?, ?, 'X', 1, 'not a time', 't', 't', ?)`, productID(1).String(), storeA.String(), owner.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Products(ctx, storeA); err == nil {
		t.Fatal("corrupt row read without error")
	}
}

func TestLookups(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	p := newProduct(1, "Tata Salt", 2800)
	if err := db.SaveProducts(ctx, []catalog.Change{change(p, 1, nil)}); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if err := db.RecordLookup(ctx, p.ID, testutil.T0); err != nil {
			t.Fatal(err)
		}
	}
	got, err := db.Lookups(ctx, storeA)
	if err != nil || got[p.ID] != 3 || len(got) != 1 {
		t.Fatalf("Lookups() = %v, %v", got, err)
	}
	if err := db.RecordLookup(ctx, productID(99), testutil.T0); err == nil {
		t.Fatal("lookup of a missing product recorded")
	}
	if n := count(t, db, "outbox"); n != 1 {
		t.Fatal("lookups must stay local, not go to the outbox")
	}
}

func TestStaleDays(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	if d, err := db.StaleDays(ctx); err != nil || d != 30 {
		t.Fatalf("default = %d, %v; want 30", d, err)
	}
	if err := db.SetStaleDays(ctx, 45); err != nil {
		t.Fatal(err)
	}
	if d, _ := db.StaleDays(ctx); d != 45 {
		t.Fatalf("after set = %d", d)
	}
	for _, bad := range []int{0, 366} {
		if err := db.SetStaleDays(ctx, bad); err == nil {
			t.Errorf("SetStaleDays(%d) accepted", bad)
		}
	}
}

func TestBootstrap_CreatesOnceThenReads(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, path := openTemp(t)
	first, err := db.Bootstrap(ctx, testutil.T0)
	if err != nil {
		t.Fatal(err)
	}
	if first.Store.IsZero() || first.Device.IsZero() || first.Owner.IsZero() || first.OwnerName != FirstOwnerName {
		t.Fatalf("identity = %+v", first)
	}
	if err := db.Close(ctx); err != nil {
		t.Fatal(err)
	}
	db = reopen(t, path)
	again, err := db.Bootstrap(ctx, testutil.T0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if again != first {
		t.Fatalf("second start = %+v, want %+v", again, first)
	}
	if n := count(t, db, "stores"); n != 1 {
		t.Fatalf("stores = %d", n)
	}
}

// The catalogue over a real database: what one start saves, the next
// start finds and searches.
func TestCatalog_SurvivesRestart(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, path := openTemp(t)
	id, err := db.Bootstrap(ctx, testutil.T0)
	if err != nil {
		t.Fatal(err)
	}
	cfg := catalog.Config{Store: id.Store, Device: id.Device, Now: func() time.Time { return testutil.T0 }, NewID: func() ([16]byte, error) {
		u, err := ids.New[ids.OpID]()
		return u, err
	}}
	actor := auth.Actor{Person: id.Owner, Role: auth.RoleOwner}
	c, err := catalog.Open(ctx, db, cfg)
	if err != nil {
		t.Fatal(err)
	}
	staples, err := c.SaveCategory(ctx, actor, ids.CategoryID{}, catalog.CategoryInput{Name: "Staples", NameMr: "किराणा"})
	if err != nil {
		t.Fatal(err)
	}
	salt, err := c.SaveCategory(ctx, actor, ids.CategoryID{}, catalog.CategoryInput{Parent: staples.ID, Name: "Salt"})
	if err != nil {
		t.Fatal(err)
	}
	gone, err := c.SaveCategory(ctx, actor, ids.CategoryID{}, catalog.CategoryInput{Name: "Old"})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.DeleteCategory(ctx, actor, gone.ID); err != nil {
		t.Fatal(err)
	}
	p, err := c.Save(ctx, actor, ids.ProductID{}, catalog.Input{Name: "Tata Salt", NameMr: "टाटा मीठ", Size: "1 kg", Selling: "28", Aliases: []string{"नमक"}, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.RecordLookup(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Import(ctx, actor, "name,size,price,category\nTata Salt,1 kg,30,\nSugar,1 kg,46,Staples > Salt\n"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(ctx); err != nil {
		t.Fatal(err)
	}

	db = reopen(t, path)
	c, err = catalog.Open(ctx, db, cfg)
	if err != nil {
		t.Fatal(err)
	}
	hits := c.Search("नमक", false)
	if len(hits) != 1 || hits[0].Product.Selling != 3000 {
		t.Fatalf("after restart: %+v", hits)
	}
	// The lookup survived: it puts Tata Salt before Sugar for "1 kg".
	if kg := c.Search("1 kg", false); len(kg) != 2 || kg[0].Product.ID != p.ID {
		t.Fatalf("1 kg after restart = %+v", kg)
	}
	if hits[0].Product.NameMr != "टाटा मीठ" {
		t.Fatalf("Marathi name after restart = %q", hits[0].Product.NameMr)
	}
	// The categories survived, the deleted one stays deleted, and the
	// import's Sugar is still in its subcategory.
	nodes := c.Tree().Nodes()
	if len(nodes) != 1 || nodes[0].NameMr != "किराणा" || len(nodes[0].Subs) != 1 {
		t.Fatalf("categories after restart = %+v", nodes)
	}
	if sugar := c.Page(catalog.PageQuery{Group: staples.ID.String(), Sub: salt.ID.String(), Limit: 5}); sugar.Total != 1 || sugar.Products[0].Name != "Sugar" {
		t.Fatalf("subcategory after restart = %+v", sugar.Products)
	}
	h, err := c.History(ctx, p.ID)
	if err != nil || len(h) != 2 || h[0].Source != catalog.SourceImport {
		t.Fatalf("history = %+v, %v", h, err)
	}
}

// reopen opens the database at path again, closing it when the test ends.
func reopen(t *testing.T, path string) *DB {
	t.Helper()
	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(context.Background()); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return db
}

func BenchmarkSaveProduct(b *testing.B) {
	ctx := context.Background()
	db, _ := openTemp(b)
	seed(b, db)
	p := newProduct(1, "Tata Salt", 2800)
	b.ResetTimer()
	for i := range b.N {
		p.Selling = money.Paise(2800 + i%2)
		if err := db.SaveProducts(ctx, []catalog.Change{change(p, uint64(i+1), priceChange(uint64(i+1), p, 1, testutil.T0))}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkProducts3000(b *testing.B) {
	ctx := context.Background()
	db, _ := openTemp(b)
	seed(b, db)
	changes := make([]catalog.Change, 3000)
	for i := range changes {
		changes[i] = change(newProduct(uint64(i+1), fmt.Sprintf("Product %d", i), 1000), uint64(i+1), nil)
	}
	if err := db.SaveProducts(ctx, changes); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for range b.N {
		if _, err := db.Products(ctx, storeA); err != nil {
			b.Fatal(err)
		}
	}
}

func TestPeopleNames(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	got, err := db.PeopleNames(ctx, storeA)
	if err != nil || len(got) != 2 || got[owner] == "" {
		t.Fatalf("PeopleNames() = %v, %v", got, err)
	}
}

func TestPriceChangesSince(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	p := newProduct(1, "Tata Salt", 2800)
	changes := []catalog.Change{change(p, 1, priceChange(1, p, 0, testutil.T0))}
	for i := uint64(2); i <= 4; i++ {
		p.Selling += 100
		changes = append(changes, change(p, i, priceChange(i, p, p.Selling-100, testutil.T0.Add(time.Duration(i)*24*time.Hour))))
	}
	if err := db.SaveProducts(ctx, changes); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		since time.Time
		want  int
	}{
		{testutil.T0, 4},
		{testutil.T0.Add(3 * 24 * time.Hour), 2}, // at the boundary counts
		{testutil.T0.Add(5 * 24 * time.Hour), 0},
	} {
		if n, err := db.PriceChangesSince(ctx, storeA, tc.since); err != nil || n != tc.want {
			t.Errorf("PriceChangesSince(%v) = %d, %v; want %d", tc.since, n, err, tc.want)
		}
	}
	if n, err := db.PriceChangesSince(ctx, testutil.ID[ids.StoreID](2), testutil.T0); err != nil || n != 0 {
		t.Errorf("other store sees %d changes, %v", n, err)
	}
}
