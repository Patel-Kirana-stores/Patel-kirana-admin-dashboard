package catalog

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

var ctx = context.Background()

func validInput() Input {
	return Input{Name: " Amul  Butter ", Brand: "Amul", Size: "100 g", Selling: "56", MRP: "58", Aliases: []string{"makhan", " ", "Makhan"}, Active: true}
}

func TestSave_NewProductWritesProductHistoryAndIndex(t *testing.T) {
	t.Parallel()
	s := newFakeStore()
	clk := &clock{now: testutil.T0}
	c := openCatalog(t, s, clk)

	p, err := c.Save(ctx, owner, ids.ProductID{}, validInput())
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Amul Butter" || p.Selling != 5600 || p.MRP != 5800 || !slices.Equal(p.Aliases, []string{"makhan"}) {
		t.Fatalf("saved %+v", p)
	}
	if p.ID.IsZero() || p.StoreID != storeA || p.UpdatedBy != owner.Person || !p.PriceCheckedAt.Equal(testutil.T0) {
		t.Fatalf("bookkeeping fields wrong: %+v", p)
	}
	if len(s.saves) != 1 || len(s.saves[0]) != 1 {
		t.Fatalf("saves = %d, want one batch of one", len(s.saves))
	}
	ch := s.saves[0][0]
	if ch.Price == nil || ch.Price.OldSelling != 0 || ch.Price.NewSelling != 5600 || ch.Price.Source != SourceManual {
		t.Fatalf("price change = %+v, want 0 → 56 manual", ch.Price)
	}
	if ch.Op.IsZero() || ch.Device != devA {
		t.Fatalf("outbox op/device missing: %+v", ch)
	}
	if hits := c.Search("makhan", false); len(hits) != 1 || hits[0].Product.ID != p.ID {
		t.Fatalf("new product not searchable: %q", names(hits))
	}
	if c.Count() != 1 {
		t.Fatalf("Count = %d", c.Count())
	}
}

func TestSave_PriceEditWritesHistoryAndResetsCheck(t *testing.T) {
	t.Parallel()
	s := newFakeStore(shop()...)
	clk := &clock{now: testutil.T0.Add(40 * 24 * time.Hour)}
	c := openCatalog(t, s, clk)
	salt := shop()[0]

	in := Input{Name: salt.Name, Brand: salt.Brand, Size: salt.Size, Aliases: salt.Aliases, Selling: "30", Active: true}
	p, err := c.Save(ctx, owner, salt.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if !p.PriceCheckedAt.Equal(clk.now) {
		t.Fatal("a price change should count as a price check")
	}
	h, err := c.History(ctx, salt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(h) != 1 || h[0].OldSelling != 2800 || h[0].NewSelling != 3000 || h[0].ChangedBy != owner.Person {
		t.Fatalf("history = %+v, want one 28 → 30 row by the owner", h)
	}
	if !p.CreatedAt.Equal(salt.CreatedAt) {
		t.Fatal("an edit must keep CreatedAt")
	}
}

func TestSave_NonPriceEditWritesNoHistory(t *testing.T) {
	t.Parallel()
	s := newFakeStore(shop()...)
	clk := &clock{now: testutil.T0.Add(time.Hour)}
	c := openCatalog(t, s, clk)
	salt := shop()[0]
	in := Input{Name: salt.Name, Brand: salt.Brand, Size: salt.Size, Aliases: salt.Aliases, Selling: "28", Category: "Staples", Active: true}
	p, err := c.Save(ctx, owner, salt.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.saves) != 1 || s.saves[0][0].Price != nil {
		t.Fatal("category edit should save without a price change")
	}
	if !p.PriceCheckedAt.Equal(testutil.T0) {
		t.Fatal("a non-price edit must not reset the price check")
	}
}

func TestSave_NoChangeWritesNothing(t *testing.T) {
	t.Parallel()
	s := newFakeStore(shop()...)
	c := openCatalog(t, s, &clock{now: testutil.T0})
	salt := shop()[0]
	in := Input{Name: salt.Name, Brand: salt.Brand, Size: salt.Size, Aliases: salt.Aliases, Selling: "28.00", Active: true}
	if _, err := c.Save(ctx, owner, salt.ID, in); err != nil {
		t.Fatal(err)
	}
	if len(s.saves) != 0 {
		t.Fatal("saving an unchanged product queued a sync operation")
	}
}

func TestSave_Rejections(t *testing.T) {
	t.Parallel()
	salt := shop()[0]
	tests := []struct {
		name   string
		actor  auth.Actor
		id     ids.ProductID
		in     Input
		want   error
		fields []string
	}{
		{"helper", helper, ids.ProductID{}, validInput(), auth.ErrForbidden, nil},
		{"unknown id", owner, testutil.ID[ids.ProductID](999), validInput(), ErrNotFound, nil},
		{"duplicate of another product", owner, ids.ProductID{}, Input{Name: "tata salt", Brand: "TATA", Size: "1 kg", Selling: "1"}, ErrDuplicate, []string{FieldName}},
		{"every field wrong at once", owner, ids.ProductID{}, Input{
			Name: " ", Brand: strings.Repeat("b", 41), Size: "a\x00b", Selling: "1.234", MRP: "-5", Purchase: "0",
			Category: strings.Repeat("c", 41), Supplier: "\x7f", Aliases: make([]string, 0),
		}, ErrRequired, []string{FieldName, FieldBrand, FieldSize, FieldCategory, FieldSupplier, FieldSelling, FieldMRP, FieldPurchase}},
		{"selling above MRP", owner, ids.ProductID{}, Input{Name: "X", Selling: "60", MRP: "58"}, ErrMRPBelowSelling, []string{FieldSelling}},
		{"selling missing", owner, ids.ProductID{}, Input{Name: "X"}, ErrRequired, []string{FieldSelling}},
		{"price too big", owner, ids.ProductID{}, Input{Name: "X", Selling: "1000001"}, money.ErrAboveEntryLimit, []string{FieldSelling}},
		{"too many aliases", owner, ids.ProductID{}, Input{Name: "X", Selling: "1", Aliases: manyAliases(21)}, ErrTooManyAliases, []string{FieldAliases}},
		{"alias too long", owner, ids.ProductID{}, Input{Name: "X", Selling: "1", Aliases: []string{strings.Repeat("अ", 41)}}, ErrTooLong, []string{FieldAliases}},
		{"name too long", owner, salt.ID, Input{Name: strings.Repeat("n", 81), Selling: "1"}, ErrTooLong, []string{FieldName}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newFakeStore(shop()...)
			c := openCatalog(t, s, &clock{now: testutil.T0})
			_, err := c.Save(ctx, tt.actor, tt.id, tt.in)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			var fe FieldErrors
			if tt.fields != nil {
				if !errors.As(err, &fe) {
					t.Fatalf("err %v is not FieldErrors", err)
				}
				got := make([]string, len(fe))
				for i, e := range fe {
					got[i] = e.Field
				}
				if !slices.Equal(got, tt.fields) {
					t.Fatalf("fields = %q, want %q", got, tt.fields)
				}
				if fe.Error() == "" {
					t.Fatal("empty message")
				}
			}
			if len(s.saves) != 0 {
				t.Fatal("a rejected save wrote to the store")
			}
		})
	}
}

func manyAliases(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = string(rune('a'+i%26)) + string(rune('a'+i/26))
	}
	return out
}

func TestSave_StoreFailureLeavesCatalogUnchanged(t *testing.T) {
	t.Parallel()
	s := newFakeStore(shop()...)
	c := openCatalog(t, s, &clock{now: testutil.T0})
	s.failSave = errBoom
	_, err := c.Save(ctx, owner, ids.ProductID{}, validInput())
	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v", err)
	}
	if len(c.Search("amul", false)) != 0 || c.Count() != len(shop()) {
		t.Fatal("a failed save changed the in-memory catalogue")
	}
}

func TestSave_IDGeneratorFailure(t *testing.T) {
	t.Parallel()
	c, err := Open(ctx, newFakeStore(), Config{Store: storeA, Device: devA, Now: time.Now, NewID: func() ([16]byte, error) { return [16]byte{}, errBoom }})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Save(ctx, owner, ids.ProductID{}, validInput()); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v", err)
	}
}

func TestMarkChecked(t *testing.T) {
	t.Parallel()
	s := newFakeStore(shop()...)
	clk := &clock{now: testutil.T0.Add(45 * 24 * time.Hour)}
	c := openCatalog(t, s, clk)
	salt := shop()[0]
	if n, _ := c.Stale(30, 10); n != len(shop()) {
		t.Fatalf("stale = %d, want all %d", n, len(shop()))
	}
	p, err := c.MarkChecked(ctx, owner, salt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !p.PriceCheckedAt.Equal(clk.now) || p.Selling != salt.Selling {
		t.Fatalf("MarkChecked = %+v", p)
	}
	if len(s.saves) != 1 || s.saves[0][0].Price != nil || s.saves[0][0].Op.IsZero() {
		t.Fatal("MarkChecked should sync the product without a price change")
	}
	if n, _ := c.Stale(30, 10); n != len(shop())-1 {
		t.Fatalf("stale after check = %d", n)
	}
	if _, err := c.MarkChecked(ctx, helper, salt.ID); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("helper: %v", err)
	}
	if _, err := c.MarkChecked(ctx, owner, testutil.ID[ids.ProductID](999)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown: %v", err)
	}
	s.failSave = errBoom
	if _, err := c.MarkChecked(ctx, owner, salt.ID); !errors.Is(err, errBoom) {
		t.Fatalf("store failure: %v", err)
	}
}

func TestStale_OrderAndInactive(t *testing.T) {
	t.Parallel()
	ps := shop()
	ps[2].PriceCheckedAt = testutil.T0.Add(-10 * 24 * time.Hour) // checked longest ago
	ps[7].Active = false
	s := newFakeStore(ps...)
	s.lookups[ps[5].ID] = 9 // most looked-up
	c := openCatalog(t, s, &clock{now: testutil.T0.Add(31 * 24 * time.Hour)})
	n, list := c.Stale(30, 3)
	if active, inactive := c.Counts(); active != 7 || inactive != 1 {
		t.Fatalf("Counts = %d active, %d inactive; want 7, 1", active, inactive)
	}
	if n != 7 || len(list) != 3 {
		t.Fatalf("Stale = %d, %d items; want 7 total (one inactive), 3 listed", n, len(list))
	}
	if list[0].ID != ps[5].ID || list[1].ID != ps[2].ID {
		t.Fatalf("order = %q, %q; want most looked-up, then oldest check", list[0].Name, list[1].Name)
	}
}

func TestLookupsAndPopular(t *testing.T) {
	t.Parallel()
	ps := shop()
	ps[3].Active = false
	s := newFakeStore(ps...)
	c := openCatalog(t, s, &clock{now: testutil.T0})
	if len(c.Popular(8)) != 0 {
		t.Fatal("nothing has been looked up yet")
	}
	for i, n := range map[int]int{0: 1, 1: 3, 2: 2, 3: 5} {
		for range n {
			if err := c.RecordLookup(ctx, ps[i].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	got := []string{}
	for _, p := range c.Popular(2) {
		got = append(got, p.Name)
	}
	if !slices.Equal(got, []string{"Surf Excel Easy Wash", "Parle-G Biscuit"}) {
		t.Fatalf("Popular = %q (inactive Toor Dal must not appear)", got)
	}
	if s.lookups[ps[1].ID] != 3 {
		t.Fatal("lookups not persisted")
	}
	if err := c.RecordLookup(ctx, testutil.ID[ids.ProductID](999)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown product: %v", err)
	}
	got = got[:0]
	for _, p := range c.Browse(5, false) {
		got = append(got, p.Name)
	}
	want := []string{"Surf Excel Easy Wash", "Parle-G Biscuit", "Tata Salt", "Aashirvaad Atta", "Café Coffee Powder"}
	if !slices.Equal(got, want) {
		t.Fatalf("Browse(5) = %q, want looked-up first, then A–Z", got)
	}
	all := c.Browse(50, true)
	if len(all) != 8 || all[7].ID != ps[3].ID {
		t.Fatalf("owner Browse: %d products, last %q; want 8 with inactive Toor Dal last", len(all), all[len(all)-1].Name)
	}
	if n := len(c.Browse(50, false)); n != 7 {
		t.Fatalf("helper Browse lists %d products, want the 7 active", n)
	}
	// Popularity breaks search ties.
	hits := c.Search("1 kg", false)
	if hits[0].Product.ID != ps[1].ID {
		t.Fatalf("first 1 kg result = %q, want the most looked-up", hits[0].Product.Name)
	}
}

func TestOpen_Errors(t *testing.T) {
	t.Parallel()
	if _, err := Open(ctx, newFakeStore(), Config{}); err == nil {
		t.Fatal("incomplete config accepted")
	}
	s := newFakeStore()
	s.failLoad = errBoom
	if _, err := Open(ctx, s, Config{Store: storeA, Device: devA, Now: time.Now, NewID: seqIDs()}); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v", err)
	}
}

func TestProductAndHistory_NotFound(t *testing.T) {
	t.Parallel()
	c := openCatalog(t, newFakeStore(), &clock{now: testutil.T0})
	if _, err := c.Product(testutil.ID[ids.ProductID](1)); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := c.History(ctx, testutil.ID[ids.ProductID](1)); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}

func TestSourceValid(t *testing.T) {
	t.Parallel()
	for _, s := range []Source{SourceManual, SourceImport, SourceInvoice} {
		if !s.Valid() {
			t.Errorf("%q invalid", s)
		}
	}
	if Source("magic").Valid() {
		t.Error("unknown source valid")
	}
}

func BenchmarkSave3000(b *testing.B) {
	ps := genCatalog(3000, 42)
	c := openCatalog(b, newFakeStore(ps...), &clock{now: testutil.T0})
	p := ps[100]
	in := Input{Name: p.Name, Brand: p.Brand, Size: p.Size, Active: true}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		in.Selling = money.Paise(100 + i%2).String()[len("₹"):]
		if _, err := c.Save(ctx, owner, p.ID, in); err != nil {
			b.Fatal(err)
		}
	}
}
