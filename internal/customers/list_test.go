package customers

import (
	"slices"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
)

func names(rows []Row) []string {
	out := make([]string, len(rows))
	for i := range rows {
		out[i] = rows[i].Name
	}
	return out
}

func TestList_SearchRanksNameStartFirst(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.add(t, "Kamal Ramesh", "")
	f.add(t, "Ramesh Patil", "9876543210")
	f.k.Add(bg, owner, Input{Name: "Sunita", Note: "near ramesh dairy"}) //nolint:errcheck // fixture
	f.add(t, "Mohan", "")
	for q, want := range map[string][]string{
		"ram":        {"Ramesh Patil", "Kamal Ramesh", "Sunita"},
		"RAMESH pat": {"Ramesh Patil"},
		"98765":      {"Ramesh Patil"},
		"dairy":      {"Sunita"},
		"zzz":        {},
		"":           {"Kamal Ramesh", "Mohan", "Ramesh Patil", "Sunita"},
	} {
		got := names(f.k.List(Query{Text: q, Filter: FilterAll, Sort: SortName}))
		if !slices.Equal(got, want) {
			t.Errorf("%q: %v, want %v", q, got, want)
		}
	}
}

func TestList_FiltersAndSorts(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a := f.add(t, "Asha", "")
	b := f.add(t, "Bhola", "")
	c := f.add(t, "Chotu", "")
	gone := f.add(t, "Gone", "")
	f.entry(t, b.ID, ledger.KindUdhaar, "50") // oldest debt
	*f.now = f.now.Add(time.Hour)
	f.entry(t, a.ID, ledger.KindUdhaar, "500")
	*f.now = f.now.Add(time.Hour)
	f.entry(t, c.ID, ledger.KindReceived, "10") // advance
	if _, err := f.k.SetActive(bg, owner, gone.ID, false); err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		q    Query
		want []string
	}{
		"all by name":    {Query{Filter: FilterAll, Sort: SortName}, []string{"Asha", "Bhola", "Chotu"}},
		"dues by amount": {Query{Filter: FilterDues, Sort: SortAmount}, []string{"Asha", "Bhola"}},
		"dues by age":    {Query{Filter: FilterDues, Sort: SortOldest}, []string{"Bhola", "Asha"}},
		"all by age":     {Query{Filter: FilterAll, Sort: SortOldest}, []string{"Bhola", "Asha", "Chotu"}},
		"recent":         {Query{Filter: FilterAll, Sort: SortRecent}, []string{"Chotu", "Asha", "Bhola"}},
		"by amount":      {Query{Filter: FilterAll, Sort: SortAmount}, []string{"Asha", "Bhola", "Chotu"}},
		"removed":        {Query{Filter: FilterRemoved, Sort: SortName}, []string{"Gone"}},
		"default filter": {Query{Sort: SortName}, []string{"Asha", "Bhola", "Chotu"}},
	} {
		if got := names(f.k.List(tt.q)); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %v, want %v", name, got, tt.want)
		}
	}
}

func TestList_TiesBreakByNameThenID(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.add(t, "same", "")
	f.add(t, "Same", "")
	rows := f.k.List(Query{Filter: FilterAll, Sort: SortAmount})
	if len(rows) != 2 || rows[0].ID.String() > rows[1].ID.String() {
		t.Fatalf("order = %v", names(rows))
	}
}

func TestFilterAndSortValid(t *testing.T) {
	t.Parallel()
	for _, f := range []Filter{FilterAll, FilterDues, FilterRemoved} {
		if !f.Valid() {
			t.Errorf("%s invalid", f)
		}
	}
	for _, s := range []Sort{SortName, SortAmount, SortOldest, SortRecent} {
		if !s.Valid() {
			t.Errorf("%s invalid", s)
		}
	}
	if Filter("x").Valid() || Sort("x").Valid() {
		t.Error("unknown accepted")
	}
}
