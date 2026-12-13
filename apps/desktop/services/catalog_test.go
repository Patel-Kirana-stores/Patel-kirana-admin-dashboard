package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func ownerSession() *Session {
	return signedIn(auth.Actor{Person: testutil.ID[ids.PersonID](1), Role: auth.RoleOwner}, "Owner")
}

type fixture struct {
	svc   *Catalog
	db    *sqlite.DB
	now   *time.Time
	owner auth.Actor
	logs  *bytes.Buffer
}

// newFixture opens a real SQLite file, bootstraps it and returns the
// service acting as role.
func newFixture(t *testing.T, role auth.Role) *fixture {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(ctx); err != nil {
			t.Error(err)
		}
	})
	id, err := db.Bootstrap(ctx, testutil.T0)
	if err != nil {
		t.Fatal(err)
	}
	now := testutil.T0
	clock := func() time.Time { return now }
	cat, err := catalog.Open(ctx, db, catalog.Config{Store: id.Store, Device: id.Device, Now: clock, NewID: ids.New[[16]byte]})
	if err != nil {
		t.Fatal(err)
	}
	logs := &bytes.Buffer{}
	session := signedIn(auth.Actor{Person: id.Owner, Role: role}, id.OwnerName)
	return &fixture{
		svc: NewCatalog(cat, db, id.Store, session, clock, slog.New(slog.NewJSONHandler(logs, nil))),
		db:  db, now: &now, owner: auth.Actor{Person: id.Owner, Role: auth.RoleOwner}, logs: logs,
	}
}

var ctx = context.Background()

func saltForm() ProductForm {
	return ProductForm{Name: "Tata Salt", Brand: "Tata", Size: "1 kg", Aliases: []string{"नमक"}, Selling: "28", MRP: "30", Active: true}
}

func uiError(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	return string(MarshalError(err))
}

func TestCatalog_SaveSearchAndDetail(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleOwner)
	d, err := f.svc.Save(ctx, "", saltForm())
	if err != nil {
		t.Fatal(err)
	}
	if d.Row.Price != "₹28" || d.Row.MRP != "₹30" || d.Row.CheckedDays != 0 || d.Row.Stale || !d.Row.Active {
		t.Fatalf("row = %+v", d.Row)
	}
	if d.Form.Selling != "28" || d.Form.MRP != "30" || d.Form.Purchase != "" {
		t.Fatalf("form = %+v", d.Form)
	}
	if len(d.History) != 1 || d.History[0].NewSelling != "₹28" || d.History[0].OldSelling != "" ||
		d.History[0].Source != "manual" || d.History[0].By != "Owner" || d.History[0].At != "2026-12-11T05:12:00.000000000Z" {
		t.Fatalf("history = %+v", d.History)
	}

	*f.now = testutil.T0.Add(40 * 24 * time.Hour)
	res, err := f.svc.List(ctx, ListQuery{Text: "namak नमक"})
	if err == nil && len(res.Rows) != 0 {
		t.Fatalf("both words must match: %+v", res.Rows)
	}
	res, err = f.svc.List(ctx, ListQuery{Text: "नमक"})
	if err != nil || res.Total != 1 || res.Catalog != 1 || len(res.Rows) != 1 {
		t.Fatalf("List = %+v, %v", res, err)
	}
	if r := res.Rows[0]; r.CheckedDays != 40 || !r.Stale {
		t.Fatalf("40 days later row = %+v", r)
	}

	// Edit the price: MRP equal to selling is not shown struck through.
	form := saltForm()
	form.Selling, form.MRP = "30", "30"
	d, err = f.svc.Save(ctx, d.Row.ID, form)
	if err != nil {
		t.Fatal(err)
	}
	if d.Row.MRP != "" || d.Row.Stale || len(d.History) != 2 || d.History[0].OldSelling != "₹28" {
		t.Fatalf("after edit = %+v", d)
	}
	again, err := f.svc.Product(ctx, d.Row.ID)
	if err != nil || again.Row != d.Row {
		t.Fatalf("Product() = %+v, %v", again, err)
	}
}

func TestCatalog_ListPagesByName(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleHelper)
	for i := range PageSize + 3 {
		form := saltForm()
		form.Name = fmt.Sprintf("Item %02d", i)
		mustSaveAsOwner(t, f, form)
	}
	res, err := f.svc.List(ctx, ListQuery{Text: "  "})
	if err != nil || res.Page != 1 || res.Pages != 2 || res.From != 1 || res.To != PageSize || res.Total != PageSize+3 || res.Rows[0].Name != "Item 00" {
		t.Fatalf("page 1 = %+v, %v", res, err)
	}
	res, _ = f.svc.List(ctx, ListQuery{Page: 2})
	if res.Page != 2 || res.From != PageSize+1 || res.To != PageSize+3 || len(res.Rows) != 3 {
		t.Fatalf("page 2 = from %d to %d, %d rows", res.From, res.To, len(res.Rows))
	}
	res, _ = f.svc.List(ctx, ListQuery{Page: 9})
	if res.Page != 2 || len(res.Rows) != 3 {
		t.Fatal("a page past the end shows the last page")
	}
	res, _ = f.svc.List(ctx, ListQuery{Text: "nothing like this"})
	if res.Page != 1 || res.Pages != 1 || res.From != 0 || res.To != 0 || res.Catalog != PageSize+3 || len(res.Rows) != 0 {
		t.Fatalf("no match = %+v", res)
	}
}

// addCategory adds a category as the owner and returns its ID.
func addCategory(t *testing.T, f *fixture, parent, name, nameMr string) string {
	t.Helper()
	shelves, err := f.svc.SaveCategory(ctx, "", parent, name, nameMr)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range shelves {
		if parent == "" && g.Label == name {
			return g.Key
		}
		for _, s := range g.Subs {
			if g.Key == parent && s.Label == name {
				return s.Key
			}
		}
	}
	t.Fatalf("%s not in %+v", name, shelves)
	return ""
}

func TestCatalog_CategoriesFilterAndChips(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleOwner)
	if got := f.svc.Shelves(); len(got) != 0 {
		t.Fatalf("a new shop has no categories: %+v", got)
	}
	staples := addCategory(t, f, "", "Staples", "किराणा")
	rice := addCategory(t, f, staples, "Rice", "तांदूळ")
	dal := addCategory(t, f, staples, "Dal", "डाळ")
	house := addCategory(t, f, "", "Household", "")
	for _, p := range []struct{ name, cat string }{
		{"India Gate Basmati", rice}, {"Sona Masoori", rice}, {"Toor Dal", dal},
		{"Surf Excel", house}, {"Loose item", ""},
	} {
		form := saltForm()
		form.Name, form.Category = p.name, p.cat
		mustSaveAsOwner(t, f, form)
	}
	all, err := f.svc.List(ctx, ListQuery{})
	if err != nil || len(all.Subs) != 0 {
		t.Fatal(err, all.Subs)
	}
	want := []ShelfCount{{house, "Household", "", 1}, {staples, "Staples", "किराणा", 3}, {"none", "Not sorted", "", 1}}
	if !slices.Equal(all.Groups, want) {
		t.Fatalf("groups = %+v", all.Groups)
	}
	st, _ := f.svc.List(ctx, ListQuery{Group: staples})
	if st.Total != 3 || st.All != 5 || !slices.Equal(st.Subs, []ShelfCount{{dal, "Dal", "डाळ", 1}, {rice, "Rice", "तांदूळ", 2}}) {
		t.Fatalf("staples = %+v subs %+v", st.Total, st.Subs)
	}
	if r, _ := f.svc.List(ctx, ListQuery{Group: staples, Sub: rice}); r.Total != 2 || r.Rows[0].Shelf != "Rice" {
		t.Fatalf("rice = %+v", r.Rows)
	}
	// A chosen category stays as a chip even when the search finds nothing in it.
	none, _ := f.svc.List(ctx, ListQuery{Text: "surf", Group: staples, Sub: dal})
	if none.Total != 0 || none.All != 1 || !slices.Contains(none.Groups, ShelfCount{staples, "Staples", "किराणा", 0}) || !slices.Equal(none.Subs, []ShelfCount{{dal, "Dal", "डाळ", 0}}) {
		t.Fatalf("empty category = %+v / %+v", none.Groups, none.Subs)
	}
	if sub, _ := f.svc.List(ctx, ListQuery{Sub: rice}); sub.Total != 5 {
		t.Fatalf("sub alone = %d", sub.Total)
	}
	if u, _ := f.svc.List(ctx, ListQuery{Group: "none"}); u.Total != 1 || u.Rows[0].Shelf != "" {
		t.Fatalf("not sorted = %+v", u.Rows)
	}
	if sh := f.svc.Shelves(); sh[1].Count != 3 || sh[1].Subs[1].Count != 2 {
		t.Fatalf("counts = %+v", sh)
	}

	// Deleting a category leaves its products, not sorted.
	after, err := f.svc.DeleteCategory(ctx, staples)
	if err != nil || len(after) != 1 {
		t.Fatal(err, after)
	}
	if u, _ := f.svc.List(ctx, ListQuery{Group: "none"}); u.Total != 4 || u.All != 5 {
		t.Fatalf("after delete = %d of %d", u.Total, u.All)
	}
}

func TestCatalog_SuggestAndMarathiName(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleOwner)
	staples := addCategory(t, f, "", "Staples", "")
	sugar := addCategory(t, f, staples, "Sugar and salt", "")
	if got := f.svc.Suggest("Tata Salt Lite", "Tata", nil); got != (Placement{}) {
		t.Fatalf("nothing sorted yet = %+v", got)
	}
	form := saltForm()
	form.Category, form.NameMr = sugar, "टाटा मीठ"
	d, err := f.svc.Save(ctx, "", form)
	if err != nil || d.Form.Category != sugar || d.Place.Label != "Staples › Sugar and salt" || d.Row.Shelf != "Sugar and salt" || d.Row.NameMr != "टाटा मीठ" || d.Form.NameMr != "टाटा मीठ" {
		t.Fatalf("saved = %+v, %v", d, err)
	}
	// What is sorted teaches where the next one goes.
	if got := f.svc.Suggest("Annapurna Salt", "", nil); got != (Placement{Key: sugar, Group: staples, Label: "Staples › Sugar and salt"}) {
		t.Fatalf("suggest = %+v", got)
	}
	if res, _ := f.svc.List(ctx, ListQuery{Text: "मीठ"}); len(res.Rows) != 1 {
		t.Fatal("the Marathi name is searchable")
	}
	form.Category = "Groceries"
	got := uiError(t, func() error { _, err := f.svc.Save(ctx, d.Row.ID, form); return err }())
	if !strings.Contains(got, `"field":"category","code":"category_unknown"`) {
		t.Fatalf("unknown category = %s", got)
	}
}

func TestCatalog_CategoryErrors(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleOwner)
	staples := addCategory(t, f, "", "Staples", "")
	rice := addCategory(t, f, staples, "Rice", "")
	for _, tc := range []struct{ name, id, parent, label, want string }{
		{"blank", "", "", "  ", `"field":"name","code":"required"`},
		{"too long", "", "", strings.Repeat("a", 41), `"field":"name","code":"too_long"`},
		{"duplicate", "", "", " staples ", `"field":"name","code":"category_duplicate"`},
		{"duplicate sub", "", staples, "rice", `"field":"name","code":"category_duplicate"`},
		{"under a sub", "", rice, "Basmati", `"not_found"`},
		{"bad parent", "", "x", "Basmati", `"not_found"`},
		{"bad id", "x", "", "Basmati", `"not_found"`},
		{"unknown id", testutil.ID[ids.CategoryID](99).String(), "", "Basmati", `"not_found"`},
	} {
		_, err := f.svc.SaveCategory(ctx, tc.id, tc.parent, tc.label, "")
		if got := uiError(t, err); !strings.Contains(got, tc.want) {
			t.Errorf("%s = %s, want %s", tc.name, got, tc.want)
		}
	}
	// The same name may sit under another category, and renaming works.
	house := addCategory(t, f, "", "Household", "")
	addCategory(t, f, house, "Rice", "")
	sh, err := f.svc.SaveCategory(ctx, staples, "", "Grocery", "किराणा")
	if err != nil || sh[0].Label != "Grocery" || sh[0].LabelMr != "किराणा" || len(sh[0].Subs) != 1 {
		t.Fatal(err, sh)
	}
	if _, err := f.svc.DeleteCategory(ctx, "x"); !strings.Contains(uiError(t, err), "not_found") {
		t.Fatal("bad id")
	}
	if _, err := f.svc.DeleteCategory(ctx, testutil.ID[ids.CategoryID](99).String()); !strings.Contains(uiError(t, err), "not_found") {
		t.Fatal("unknown id")
	}
}

// mustSaveAsOwner saves through a separate owner-session service, so a
// helper fixture can have products.
func mustSaveAsOwner(t *testing.T, f *fixture, form ProductForm) string {
	t.Helper()
	ownerSvc := *f.svc
	ownerSvc.session = signedIn(f.owner, "Owner")
	d, err := ownerSvc.Save(ctx, "", form)
	if err != nil {
		t.Fatal(err)
	}
	return d.Row.ID
}

func TestCatalog_InactiveOnlyForOwner(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleHelper)
	form := saltForm()
	form.Active = false
	mustSaveAsOwner(t, f, form)
	if res, _ := f.svc.List(ctx, ListQuery{Text: "salt"}); len(res.Rows) != 0 {
		t.Fatal("helper sees an inactive product")
	}
	f.svc.session = signedIn(f.owner, "Owner")
	if res, _ := f.svc.List(ctx, ListQuery{Text: "salt"}); len(res.Rows) != 1 || res.Rows[0].Active {
		t.Fatal("owner should see the inactive product, marked inactive")
	}
}

func TestCatalog_HelperCannotChangeProducts(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleHelper)
	salt := mustSaveAsOwner(t, f, saltForm())
	calls := map[string]func() error{
		"Save new":     func() error { _, err := f.svc.Save(ctx, "", saltForm()); return err },
		"Save edit":    func() error { _, err := f.svc.Save(ctx, salt, saltForm()); return err },
		"MarkChecked":  func() error { _, err := f.svc.MarkChecked(ctx, salt); return err },
		"SaveCategory": func() error { _, err := f.svc.SaveCategory(ctx, "", "", "Staples", ""); return err },
		"DeleteCategory": func() error {
			_, err := f.svc.DeleteCategory(ctx, testutil.ID[ids.CategoryID](99).String())
			return err
		},
		"SetStaleDays":  func() error { _, err := f.svc.SetStaleDays(ctx, 10); return err },
		"PreviewImport": func() error { _, err := f.svc.PreviewImport(ctx, "name,price\nX,1\n"); return err },
		"Import":        func() error { _, err := f.svc.Import(ctx, "name,price\nX,1\n"); return err },
	}
	for name, call := range calls {
		if got := uiError(t, call()); got != `{"code":"forbidden"}` {
			t.Errorf("%s as helper = %s, want forbidden", name, got)
		}
	}
	// Helpers can still look prices up.
	if err := f.svc.Lookup(ctx, salt); err != nil {
		t.Fatal(err)
	}
}

func TestCatalog_ValidationErrorsNameTheField(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleOwner)
	form := ProductForm{Name: "", Selling: "1.234", MRP: "abc", Purchase: "2000000", Active: true}
	got := uiError(t, func() error { _, err := f.svc.Save(ctx, "", form); return err }())
	want := `{"code":"validation","fields":[{"field":"name","code":"required"},{"field":"selling","code":"too_many_decimals"},` +
		`{"field":"mrp","code":"amount_invalid"},{"field":"purchase","code":"above_limit"}]}`
	if got != want {
		t.Fatalf("UI error = %s\nwant %s", got, want)
	}
	mustSaveAsOwner(t, f, saltForm())
	got = uiError(t, func() error { _, err := f.svc.Save(ctx, "", saltForm()); return err }())
	if got != `{"code":"validation","fields":[{"field":"name","code":"duplicate"}]}` {
		t.Fatalf("duplicate = %s", got)
	}
	form = saltForm()
	form.Name, form.Selling = "Sugar", "50"
	got = uiError(t, func() error { _, err := f.svc.Save(ctx, "", form); return err }())
	if got != `{"code":"validation","fields":[{"field":"selling","code":"above_mrp"}]}` {
		t.Fatalf("above MRP = %s", got)
	}
}

func TestCatalog_UnknownOrMalformedIDsAreNotFound(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleOwner)
	for _, id := range []string{"nope", "'; DROP TABLE products; --", testutil.ID[ids.ProductID](42).String()} {
		calls := map[string]func() error{
			"Product":     func() error { _, err := f.svc.Product(ctx, id); return err },
			"Save":        func() error { _, err := f.svc.Save(ctx, id, saltForm()); return err },
			"MarkChecked": func() error { _, err := f.svc.MarkChecked(ctx, id); return err },
			"Lookup":      func() error { return f.svc.Lookup(ctx, id) },
		}
		for name, call := range calls {
			if got := uiError(t, call()); got != `{"code":"not_found"}` {
				t.Errorf("%s(%q) = %s", name, id, got)
			}
		}
	}
}

func TestCatalog_StaleList(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleOwner)
	d, err := f.svc.Save(ctx, "", saltForm())
	if err != nil {
		t.Fatal(err)
	}
	*f.now = testutil.T0.Add(20 * 24 * time.Hour)
	list, err := f.svc.Stale(ctx)
	if err != nil || list.Days != 30 || list.Total != 0 {
		t.Fatalf("Stale at 20 days = %+v, %v", list, err)
	}
	list, err = f.svc.SetStaleDays(ctx, 14)
	if err != nil || list.Days != 14 || list.Total != 1 || list.Rows[0].ID != d.Row.ID {
		t.Fatalf("Stale at 14-day threshold = %+v, %v", list, err)
	}
	if _, err := f.svc.MarkChecked(ctx, d.Row.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ = f.svc.Stale(ctx); list.Total != 0 {
		t.Fatal("checked product still stale")
	}
	for _, bad := range []int{0, 366, -1} {
		if got := uiError(t, func() error { _, err := f.svc.SetStaleDays(ctx, bad); return err }()); got != `{"code":"validation","fields":[{"field":"days","code":"days_range"}]}` {
			t.Errorf("SetStaleDays(%d) = %s", bad, got)
		}
	}
}

func TestCatalog_Summary(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleHelper)
	if s, err := f.svc.Summary(ctx); err != nil || s != (Summary{StaleDays: 30}) {
		t.Fatalf("empty Summary = %+v, %v", s, err)
	}
	f.svc.session = signedIn(f.owner, "Owner")
	d := mustSaveAsOwner(t, f, saltForm())
	form := saltForm()
	form.Name, form.Active = "Old Soap", false
	mustSaveAsOwner(t, f, form)
	*f.now = testutil.T0.Add(31 * 24 * time.Hour)
	edit := saltForm()
	edit.Selling = "30"
	if _, err := f.svc.Save(ctx, d, edit); err != nil {
		t.Fatal(err)
	}
	*f.now = testutil.T0.Add(40 * 24 * time.Hour)
	// Two price changes 40 days ago fall outside the week; the edit, 9 days
	// ago, too. The edit reset the salt's check, so nothing is stale yet.
	s, err := f.svc.Summary(ctx)
	if err != nil || s != (Summary{Products: 1, Inactive: 1, StaleDays: 30}) {
		t.Fatalf("Summary = %+v, %v", s, err)
	}
	*f.now = testutil.T0.Add(33 * 24 * time.Hour)
	if s, _ = f.svc.Summary(ctx); s.ChangesWeek != 1 {
		t.Fatalf("ChangesWeek = %d, want 1", s.ChangesWeek)
	}
	*f.now = testutil.T0.Add(70 * 24 * time.Hour)
	if s, _ = f.svc.Summary(ctx); s.Stale != 1 {
		t.Fatalf("Stale = %d, want 1", s.Stale)
	}
}

func TestCatalog_ImportPreviewAndSave(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleOwner)
	mustSaveAsOwner(t, f, saltForm())
	csv := "Item,Price,MRP,Rack\nTata Salt,29,30,A\nSugar,46,,B\nBad,1.234,,C\n"
	pv, err := f.svc.PreviewImport(ctx, csv)
	if err != nil {
		t.Fatal(err)
	}
	// "Tata Salt" without brand and size is a different product from
	// "Tata Salt, Tata, 1 kg", so it is new, like Sugar.
	if pv.New != 2 || pv.Updated != 0 || pv.Invalid != 1 || len(pv.Rows) != 3 || pv.IgnoredColumns[0] != "Rack" {
		t.Fatalf("preview = %+v", pv)
	}
	bad := pv.Rows[2]
	if bad.Status != "invalid" || bad.Line != 4 || bad.Errors[0] != (FieldIssue{Field: "selling", Code: "too_many_decimals"}) {
		t.Fatalf("bad row = %+v", bad)
	}
	sum, err := f.svc.Import(ctx, csv)
	if err != nil || sum.Skipped != 1 {
		t.Fatalf("Import = %+v, %v", sum, err)
	}
	if res, _ := f.svc.List(ctx, ListQuery{Text: "sugar"}); len(res.Rows) != 1 || res.Rows[0].Shelf != "" {
		t.Fatal("imported Sugar not found")
	}
	got := uiError(t, func() error { _, err := f.svc.PreviewImport(ctx, "brand,price\nX,1\n"); return err }())
	if got != `{"code":"import","import":"missing_column","line":1,"column":"name"}` {
		t.Fatalf("missing column = %s", got)
	}
	if got := uiError(t, func() error { _, err := f.svc.Import(ctx, ""); return err }()); got != `{"code":"import","import":"empty"}` {
		t.Fatalf("empty import = %s", got)
	}
}

func TestCatalog_PreviewCapsRows(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleOwner)
	var b strings.Builder
	b.WriteString("name,price\n")
	for i := range 300 {
		b.WriteString("Bad " + strings.Repeat("x", i%5+1) + string(rune('a'+i%26)) + string(rune('a'+i/26)) + ",0\n")
		b.WriteString("Good " + string(rune('a'+i%26)) + string(rune('a'+i/26)) + ",1\n")
	}
	pv, err := f.svc.PreviewImport(ctx, b.String())
	if err != nil {
		t.Fatal(err)
	}
	if pv.Invalid != 300 || pv.New != 300 || len(pv.Rows) != previewInvalidLimit+previewOtherLimit {
		t.Fatalf("preview counts %d/%d, %d rows shown", pv.Invalid, pv.New, len(pv.Rows))
	}
}

type brokenSettings struct{ CatalogStore }

type brokenHistory struct{ CatalogStore }

func (brokenHistory) PriceChangesSince(context.Context, ids.StoreID, time.Time) (int, error) {
	return 0, errors.New("disk I/O error")
}

func TestCatalog_SummaryCountFailureIsHidden(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleOwner)
	f.svc.store = brokenHistory{f.svc.store}
	if got := uiError(t, func() error { _, err := f.svc.Summary(ctx); return err }()); got != `{"code":"storage_unavailable"}` {
		t.Fatalf("Summary = %s", got)
	}
}

func (brokenSettings) StaleDays(context.Context) (int, error) {
	return 0, errors.New("disk I/O error at C:\\Users\\someone\\store.db")
}

func TestCatalog_StorageErrorsAreLoggedNotShown(t *testing.T) {
	t.Parallel()
	f := newFixture(t, auth.RoleOwner)
	id := mustSaveAsOwner(t, f, saltForm())
	f.svc.store = brokenSettings{f.svc.store}
	calls := map[string]func() error{
		"List":    func() error { _, err := f.svc.List(ctx, ListQuery{Text: "salt"}); return err },
		"Stale":   func() error { _, err := f.svc.Stale(ctx); return err },
		"Summary": func() error { _, err := f.svc.Summary(ctx); return err },
		"Product": func() error { _, err := f.svc.Product(ctx, id); return err },
	}
	for name, call := range calls {
		if got := uiError(t, call()); got != `{"code":"storage_unavailable"}` {
			t.Errorf("%s = %s", name, got)
		}
	}
	if !strings.Contains(f.logs.String(), "disk I/O error") {
		t.Fatalf("cause not logged: %s", f.logs.String())
	}
}

func TestFieldCode_UnknownIsInvalid(t *testing.T) {
	t.Parallel()
	if got := fieldCode(errors.New("new kind of problem")); got != "invalid" {
		t.Fatalf("fieldCode = %q", got)
	}
	if domainError(errors.New("x"), testutil.T0) != nil {
		t.Fatal("unknown error mapped as a domain error")
	}
}
