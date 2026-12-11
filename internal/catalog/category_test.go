package catalog

import (
	"errors"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func TestGroups_KeysAreUniqueAndLabelled(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, g := range Groups() {
		if g.Key == "" || g.Label == "" || seen[g.Key] || g.Key == Unsorted {
			t.Fatalf("bad group %+v", g)
		}
		seen[g.Key] = true
		for _, s := range g.Subs {
			k := g.Key + "/" + s.Key
			if s.Key == "" || s.Label == "" || seen[k] {
				t.Fatalf("bad sub %s", k)
			}
			seen[k] = true
			if len(Place{Group: g.Key, Sub: s.Key}.Key()) > MaxCategoryRunes {
				t.Fatalf("%s is longer than a category may be", k)
			}
		}
	}
}

func TestShelves_Find(t *testing.T) {
	t.Parallel()
	sh := NewShelves()
	for _, tc := range []struct {
		in   string
		want Place
		ok   bool
	}{
		{"", Place{Group: Unsorted}, true},
		{"staples/rice", Place{"staples", "rice"}, true},
		{"Staples", Place{Group: "staples"}, true},
		{"  STAPLES  ", Place{Group: "staples"}, true},
		{"Rice and poha", Place{"staples", "rice"}, true},
		{"Staples > Rice and poha", Place{"staples", "rice"}, true},
		{"Staples › Rice and poha", Place{"staples", "rice"}, true},
		{"staples>rice", Place{"staples", "rice"}, true},
		{"Household/Detergent", Place{"household", "detergent"}, true},
		{"Rice", Place{"staples", "rice"}, true}, // a part's key alone, from before shelves
		{"dal", Place{"staples", "dal"}, true},
		{"Drinks", Place{Group: "drinks"}, true},
		{"Groceries", Place{}, false},
		{"staples/nothing", Place{}, false},
	} {
		got, ok := sh.Find(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("Find(%q) = %+v %v, want %+v %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
	for _, tc := range []struct {
		p    Product
		want Place
	}{
		{Product{Name: "Basmati rice", Category: "Groceries"}, Place{"staples", "rice"}}, // old text: by the name
		{Product{Name: "Thing", Category: "Groceries"}, Place{Group: "other"}},           // old text, no clue: Other
		{Product{Name: "Basmati rice"}, Place{Group: Unsorted}},                          // never sorted
		{Product{Name: "Basmati rice", Category: "staples"}, Place{Group: "staples"}},
	} {
		if got := sh.Of(&tc.p); got != tc.want {
			t.Errorf("Of(%q in %q) = %+v, want %+v", tc.p.Name, tc.p.Category, got, tc.want)
		}
	}
}

func TestShelves_Labels(t *testing.T) {
	t.Parallel()
	sh := NewShelves()
	rice := Place{"staples", "rice"}
	if sh.Label(rice) != "Staples › Rice and poha" || sh.SubLabel(rice) != "Rice and poha" || rice.Key() != "staples/rice" {
		t.Fatal(sh.Label(rice), sh.SubLabel(rice))
	}
	group := Place{Group: "other"}
	if sh.Label(group) != "Other" || sh.SubLabel(group) != "Other" || group.Key() != "other" {
		t.Fatal(sh.Label(group))
	}
	none := Place{Group: Unsorted}
	if sh.Label(none) != "" || none.Key() != "" || (Place{}).Key() != "" {
		t.Fatal("unsorted has no label or key")
	}
}

func TestShelves_Suggest(t *testing.T) {
	t.Parallel()
	sh := NewShelves()
	for _, tc := range []struct {
		name, brand string
		aliases     []string
		want        string
	}{
		{"Fortune Basmati Rice", "Fortune", nil, "staples/rice"},
		{"Aashirvaad Atta", "ITC", nil, "staples/atta"},
		{"Toor Dal", "", []string{"arhar"}, "staples/dal"},
		{"Parachute Coconut Oil", "Marico", nil, "personal/hair"}, // the brand beats "oil"
		{"Fortune Sunflower Oil", "Fortune", nil, "staples/oil"},
		{"Cadbury Dairy Milk", "Cadbury", nil, "packaged/sweets"}, // not milk
		{"Amul Taaza Milk", "Amul", nil, "dairy/milk"},
		{"Parle-G Biscuits", "Parle", nil, "packaged/biscuits"}, // plural
		{"Surf Excel Easy Wash", "HUL", nil, "household/detergent"},
		{"Tata Tea Gold", "Tata", []string{"chai"}, "drinks/tea"},
		{"Gehu", "", []string{"आटा"}, "staples/atta"},
		{"Kitchen towel", "", nil, ""},
		{"", "", nil, ""},
	} {
		if got := sh.Suggest(tc.name, tc.brand, tc.aliases).Key(); got != tc.want {
			t.Errorf("Suggest(%q, %q) = %q, want %q", tc.name, tc.brand, got, tc.want)
		}
	}
}

func TestSave_CategoryMustBeAShelf(t *testing.T) {
	t.Parallel()
	c := openCatalog(t, newFakeStore(), &clock{now: testutil.T0})
	in := Input{Name: "Basmati", Selling: "120", Category: "Groceries", Active: true}
	_, err := c.Save(ctx, owner, ids.ProductID{}, in)
	var fe FieldErrors
	if !errors.As(err, &fe) || len(fe) != 1 || fe[0].Field != FieldCategory || !errors.Is(fe[0].Err, ErrCategoryUnknown) {
		t.Fatalf("err = %v", err)
	}
	in.Category = "Staples › Rice and poha"
	p, err := c.Save(ctx, owner, ids.ProductID{}, in)
	if err != nil || p.Category != "staples/rice" {
		t.Fatalf("saved %q, %v", p.Category, err)
	}
	in.Name, in.Category = "Loose item", ""
	if p, err = c.Save(ctx, owner, ids.ProductID{}, in); err != nil || p.Category != "" {
		t.Fatalf("an empty category stays unsorted: %q, %v", p.Category, err)
	}
}

func TestImport_SuggestsMissingCategoriesAndKeepsTypedOnes(t *testing.T) {
	t.Parallel()
	ps := shop()
	ps[0].Category = "staples/sugar-salt"
	c := openCatalog(t, newFakeStore(ps...), &clock{now: testutil.T0})
	csv := "name,brand,size,price,category\n" +
		"Tata Salt,Tata,1 kg,29,\n" + // existing, empty cell: keep its category
		"India Gate Basmati,India Gate,1 kg,140,\n" + // new: suggested
		"Kaju,,250 g,300,Groceries\n" + // unknown text: suggested
		"Room freshener,,1,99,Household\n" + // typed group kept: the name says nothing more
		"Basmati Rice,,1 kg,90,Staples\n" + // typed group refined by the name
		"Surf Excel,,1 kg,130,Staples\n" // the name disagrees: the row's shelf wins
	if _, err := c.Import(ctx, owner, csv); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"Tata Salt": "staples/sugar-salt", "India Gate Basmati": "staples/rice", "Kaju": "staples/dry-fruits", "Room freshener": "household", "Basmati Rice": "staples/rice", "Surf Excel": "staples"}
	for _, p := range c.Page(PageQuery{Limit: 100}).Products {
		if w, ok := want[p.Name]; ok && p.Category != w {
			t.Errorf("%s = %q, want %q", p.Name, p.Category, w)
		}
	}
}
