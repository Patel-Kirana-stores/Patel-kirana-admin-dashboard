package catalog

import (
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func shelvedShop() []Product {
	ps := shop()
	cats := []string{"staples/sugar-salt", "household/detergent", "packaged/biscuits", "staples/dal", "drinks/coffee", "drinks/tea", "Staples", ""}
	for i := range ps {
		ps[i].Category = cats[i]
	}
	ps[4].Active = false
	return ps
}

func pageNames(ps []Product) []string {
	out := make([]string, len(ps))
	for i := range ps {
		out[i] = ps[i].Name
	}
	return out
}

func TestPage_ByNameWithCountsAndPages(t *testing.T) {
	t.Parallel()
	c := openCatalog(t, newFakeStore(shelvedShop()...), &clock{now: testutil.T0})
	p := c.Page(PageQuery{Limit: 3})
	if p.All != 7 || p.Total != 7 || len(p.Products) != 3 || p.Products[0].Name != "Aashirvaad Atta" {
		t.Fatalf("page = %v all %d total %d", pageNames(p.Products), p.All, p.Total)
	}
	if p.Groups["staples"] != 3 || p.Groups["drinks"] != 1 || p.Groups[Unsorted] != 1 || len(p.Subs) != 0 {
		t.Fatalf("groups = %v subs = %v", p.Groups, p.Subs)
	}
	if p.Places[0] != (Place{Group: "staples"}) { // legacy "Staples" text
		t.Fatalf("place = %+v", p.Places[0])
	}
	last := c.Page(PageQuery{Offset: 6, Limit: 3})
	if len(last.Products) != 1 || last.Products[0].Name != "Toor Dal" {
		t.Fatalf("last page = %v", pageNames(last.Products))
	}
	if beyond := c.Page(PageQuery{Offset: 50, Limit: 3}); len(beyond.Products) != 0 || beyond.Total != 7 {
		t.Fatal("a page past the end is empty")
	}
	owner := c.Page(PageQuery{Limit: 10, IncludeInactive: true})
	if owner.All != 8 || owner.Products[7].Name != "Café Coffee Powder" {
		t.Fatalf("inactive products come last for the owner: %v", pageNames(owner.Products))
	}
}

func TestPage_FiltersByShelfAndSearch(t *testing.T) {
	t.Parallel()
	c := openCatalog(t, newFakeStore(shelvedShop()...), &clock{now: testutil.T0})
	st := c.Page(PageQuery{Group: "staples", Limit: 10})
	if st.Total != 3 || st.All != 7 || st.Subs["sugar-salt"] != 1 || st.Subs["dal"] != 1 || st.Subs[""] != 1 {
		t.Fatalf("staples = %v subs %v", pageNames(st.Products), st.Subs)
	}
	dal := c.Page(PageQuery{Group: "staples", Sub: "dal", Limit: 10})
	if dal.Total != 1 || dal.Products[0].Name != "Toor Dal" || dal.Places[0] != (Place{"staples", "dal"}) {
		t.Fatalf("dal = %v", pageNames(dal.Products))
	}
	none := c.Page(PageQuery{Group: Unsorted, Limit: 10})
	if none.Total != 1 || none.Products[0].Name != "Sugar" {
		t.Fatalf("unsorted = %v", pageNames(none.Products))
	}
	// "atta" is one swap away from "tata", so Aashirvaad Atta matches too.
	tata := c.Page(PageQuery{Text: "tata", Limit: 10})
	if tata.All != 3 || tata.Groups["staples"] != 2 || tata.Groups["drinks"] != 1 {
		t.Fatalf("search counts = %v", tata.Groups)
	}
	if tea := c.Page(PageQuery{Text: "tata", Group: "drinks", Limit: 10}); tea.Total != 1 || tea.Products[0].Name != "Tata Tea Gold" {
		t.Fatalf("search in a shelf = %v", pageNames(tea.Products))
	}
	if blank := c.Page(PageQuery{Text: " - ", Limit: 2}); blank.All != 7 {
		t.Fatal("punctuation alone is no search")
	}
}

// BenchmarkPage3000 is the Prices list's call per keystroke or chip:
// search everything, count by shelf, cut one page (AGENTS.md §6.1: ≤ 2 ms).
func BenchmarkPage3000(b *testing.B) {
	ps := genCatalog(3000, 42)
	sh := NewShelves()
	for i := range ps {
		ps[i].Category = sh.Suggest(ps[i].Name, ps[i].Brand, ps[i].Aliases).Key()
	}
	c := openCatalog(b, newFakeStore(ps...), &clock{now: testutil.T0})
	queries := []PageQuery{
		{Limit: 25}, {Group: "staples", Limit: 25, Offset: 25}, {Text: "t", Limit: 25},
		{Text: "tata", Limit: 25}, {Text: "masala 100", Group: "staples", Limit: 25}, {Text: "biscut", Limit: 25},
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		c.Page(queries[i%len(queries)])
	}
}
