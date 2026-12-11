package catalog

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

const sampleCSV = "\ufeffProduct Name,Brand,Size,Selling Price,MRP,Aliases,Shelf\n" +
	"Tata Salt,Tata,1 kg,30,32,lavan;नमक,A1\n" + // update: price and a new alias
	"Sugar,,1 kg,46,,,A2\n" + // unchanged
	"Amul Butter,Amul,100 g,56,58,makhan,B1\n" + // new
	"Bad Row,,,1.234,,,B2\n" + // invalid price
	"amul butter,AMUL,100g,57,,,B3\n" + // same product as line 4
	"Parle-G Biscuit,Parle,250 g,26,25,,C1\n" // selling above MRP

func TestPreviewImport(t *testing.T) {
	t.Parallel()
	c := openCatalog(t, newFakeStore(shop()...), &clock{now: testutil.T0})
	pv, err := c.PreviewImport(sampleCSV)
	if err != nil {
		t.Fatal(err)
	}
	if pv.New != 1 || pv.Updated != 1 || pv.Unchanged != 1 || pv.Invalid != 3 {
		t.Fatalf("counts = %+v", pv)
	}
	if !slices.Equal(pv.IgnoredColumns, []string{"Shelf"}) {
		t.Fatalf("ignored = %q", pv.IgnoredColumns)
	}
	want := []struct {
		line   int
		status RowStatus
		field  string
	}{
		{2, RowUpdate, ""}, {3, RowUnchanged, ""}, {4, RowNew, ""},
		{5, RowInvalid, FieldSelling}, {6, RowInvalid, FieldName}, {7, RowInvalid, FieldSelling},
	}
	for i, w := range want {
		r := pv.Rows[i]
		if r.Line != w.line || r.Status != w.status {
			t.Errorf("row %d = line %d %s, want line %d %s", i, r.Line, r.Status, w.line, w.status)
		}
		if w.field != "" && (len(r.Errors) == 0 || r.Errors[0].Field != w.field) {
			t.Errorf("line %d errors = %v, want one on %s", r.Line, r.Errors, w.field)
		}
	}
	if pv.Rows[0].OldSelling != 2800 || pv.Rows[0].Selling != 3000 {
		t.Errorf("update row prices = %v → %v", pv.Rows[0].OldSelling, pv.Rows[0].Selling)
	}
	if pv.Rows[4].DuplicateOf != 4 || !errors.Is(pv.Rows[4].Errors, ErrDuplicateRow) {
		t.Errorf("duplicate row = %+v", pv.Rows[4])
	}
}

func TestImport_SavesValidRowsInOneBatch(t *testing.T) {
	t.Parallel()
	s := newFakeStore(shop()...)
	c := openCatalog(t, s, &clock{now: testutil.T0})
	res, err := c.Import(ctx, owner, sampleCSV)
	if err != nil {
		t.Fatal(err)
	}
	if res != (ImportResult{New: 1, Updated: 1, Unchanged: 1, Skipped: 3}) {
		t.Fatalf("result = %+v", res)
	}
	if len(s.saves) != 1 || len(s.saves[0]) != 2 {
		t.Fatalf("want one transaction with 2 changes, got %d batches", len(s.saves))
	}
	for _, ch := range s.saves[0] {
		if ch.Price == nil || ch.Price.Source != SourceImport {
			t.Fatalf("change for %q lacks an import price change", ch.Product.Name)
		}
	}
	salt, err := c.Product(shop()[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if salt.Selling != 3000 || salt.MRP != 3200 || !slices.Equal(salt.Aliases, []string{"namak", "नमक", "lavan"}) {
		t.Fatalf("merged salt = %+v", salt)
	}
	if len(c.Search("makhan", false)) != 1 {
		t.Fatal("imported product not searchable")
	}
	// Importing the same file again changes nothing.
	res, err = c.Import(ctx, owner, sampleCSV)
	if err != nil {
		t.Fatal(err)
	}
	if res.New != 0 || res.Updated != 0 || len(s.saves) != 1 {
		t.Fatalf("re-import = %+v, %d batches; want no writes", res, len(s.saves))
	}
}

func TestImport_KeepsMRPAndPurchaseWhenBlank(t *testing.T) {
	t.Parallel()
	ps := shop()
	ps[0].MRP, ps[0].Purchase = 3000, 2500
	c := openCatalog(t, newFakeStore(ps...), &clock{now: testutil.T0})
	if _, err := c.Import(ctx, owner, "name,brand,size,price,mrp,cost,category,supplier,active\nTata Salt,Tata,1 kg,29,,,Staples,Ravi Traders,no\n"); err != nil {
		t.Fatal(err)
	}
	p, _ := c.Product(ps[0].ID)
	if p.Selling != 2900 || p.MRP != 3000 || p.Purchase != 2500 || p.Category != "staples/sugar-salt" || p.Supplier != "Ravi Traders" || p.Active {
		t.Fatalf("merged = %+v", p)
	}
}

func TestImport_FileErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, text string
		code       ImportErrorCode
		line       int
		column     string
	}{
		{"empty", "", ImportEmpty, 0, ""},
		{"header only", "name,price\n", ImportEmpty, 0, ""},
		{"no name column", "brand,price\nTata,1\n", ImportMissingColumn, 1, FieldName},
		{"no price column", "name,brand\nSalt,Tata\n", ImportMissingColumn, 1, FieldSelling},
		{"same field twice", "name,price,rate\nSalt,1,2\n", ImportDupColumn, 1, "rate"},
		{"broken quote", "name,price\n\"Salt,1\nSugar,2\n", ImportBadCSV, 0, ""},
		{"too large", "name,price\n" + strings.Repeat("x", MaxImportBytes), ImportTooLarge, 0, ""},
		{"too many rows", "name,price\n" + strings.Repeat("a,1\n", MaxImportRows+1), ImportTooManyRows, 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := openCatalog(t, newFakeStore(), &clock{now: testutil.T0})
			_, err := c.PreviewImport(tt.text)
			var ie *ImportError
			if !errors.As(err, &ie) || ie.Code != tt.code || ie.Column != tt.column {
				t.Fatalf("err = %v, want %s %q", err, tt.code, tt.column)
			}
			if tt.line != 0 && ie.Line != tt.line {
				t.Fatalf("line = %d, want %d", ie.Line, tt.line)
			}
			if ie.Error() == "" {
				t.Fatal("empty message")
			}
		})
	}
}

func TestImport_RowErrors(t *testing.T) {
	t.Parallel()
	ps := shop()
	ps[0].MRP = 2900
	c := openCatalog(t, newFakeStore(ps...), &clock{now: testutil.T0})
	pv, err := c.PreviewImport("name,brand,size,price,active,aliases\n" +
		"X,,,1,maybe,\n" + // bad active value
		"Tata Salt,Tata,1 kg,30,,\n" + // above existing MRP of 29
		"Sugar,,1 kg,46,," + strings.Repeat(";a", 30) + "\n") // aliases are de-duplicated, so fine
	if err != nil {
		t.Fatal(err)
	}
	if pv.Rows[0].Status != RowInvalid || !errors.Is(pv.Rows[0].Errors, ErrActiveInvalid) {
		t.Fatalf("row 1 = %+v", pv.Rows[0])
	}
	if pv.Rows[1].Status != RowInvalid || !errors.Is(pv.Rows[1].Errors, ErrMRPBelowSelling) {
		t.Fatalf("row 2 = %+v", pv.Rows[1])
	}
	if pv.Rows[2].Status != RowUpdate {
		t.Fatalf("row 3 = %+v", pv.Rows[2])
	}
	pv, err = c.PreviewImport("name,price,aliases\nSugar,46," + strings.Join(manyAliases(21), "|") + "\n")
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(pv.Rows[0].Errors, ErrTooManyAliases) {
		t.Fatalf("21 aliases accepted: %+v", pv.Rows[0])
	}
}

func TestImport_Forbidden(t *testing.T) {
	t.Parallel()
	s := newFakeStore()
	c := openCatalog(t, s, &clock{now: testutil.T0})
	if _, err := c.Import(ctx, helper, sampleCSV); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("err = %v", err)
	}
	if _, err := c.Import(ctx, owner, ""); err == nil {
		t.Fatal("empty file imported")
	}
	s.failSave = errBoom
	if _, err := c.Import(ctx, owner, sampleCSV); !errors.Is(err, errBoom) {
		t.Fatalf("store failure: %v", err)
	}
	if c.Count() != 0 {
		t.Fatal("failed import changed the catalogue")
	}
}

func TestParseYesNo(t *testing.T) {
	t.Parallel()
	for _, v := range []string{"", "Yes", "y", "TRUE", "1"} {
		if b, err := parseYesNo(v); !b || err != nil {
			t.Errorf("%q = %v, %v", v, b, err)
		}
	}
	for _, v := range []string{"No", "n", "false", "0"} {
		if b, err := parseYesNo(v); b || err != nil {
			t.Errorf("%q = %v, %v", v, b, err)
		}
	}
}

func FuzzPreviewImport(f *testing.F) {
	f.Add(sampleCSV)
	f.Add("name,price\nSalt,1\n")
	f.Add("name,price\n\"a\"\"b\",₹1.50\n")
	c := openCatalog(f, newFakeStore(shop()...), &clock{now: testutil.T0})
	f.Fuzz(func(t *testing.T, text string) {
		pv, err := c.PreviewImport(text)
		if err != nil {
			var ie *ImportError
			if !errors.As(err, &ie) {
				t.Fatalf("non-ImportError %v", err)
			}
			return
		}
		if pv.New+pv.Updated+pv.Unchanged+pv.Invalid != len(pv.Rows) {
			t.Fatalf("counts don't add up: %+v", pv)
		}
		for _, r := range pv.Rows {
			if r.Status != RowInvalid && (r.Selling <= 0 || r.Selling > money.MaxEntry) {
				t.Fatalf("valid row with price %d", r.Selling)
			}
		}
	})
}

func BenchmarkImport3000(b *testing.B) {
	var sb strings.Builder
	sb.WriteString("name,brand,size,price\n")
	for _, p := range genCatalog(3000, 7) {
		sb.WriteString(p.Name + "," + p.Brand + "," + p.Size + "," + p.Selling.String()[len("₹"):] + "\n")
	}
	text := sb.String() // generated prices are below ₹1,000, so no grouping commas
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		c := openCatalog(b, newFakeStore(), &clock{now: testutil.T0})
		if _, err := c.Import(ctx, owner, text); err != nil {
			b.Fatal(err)
		}
	}
}
