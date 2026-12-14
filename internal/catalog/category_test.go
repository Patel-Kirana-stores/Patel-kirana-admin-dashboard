package catalog

import (
	"errors"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func TestTree_Find(t *testing.T) {
	t.Parallel()
	tree := NewTree(shopCategories())
	rice := Place{idStaples, idRice}
	for _, tc := range []struct {
		in   string
		want Place
		ok   bool
	}{
		{"", Place{Group: Unsorted}, true},
		{idRice, rice, true},
		{idStaples, Place{Group: idStaples}, true},
		{"  STAPLES ", Place{Group: idStaples}, true},
		{"किराणा", Place{Group: idStaples}, true},
		{"Rice", rice, true},
		{"तांदूळ", rice, true},
		{"Staples > Rice", rice, true},
		{"Staples › Rice", rice, true},
		{"staples/rice", rice, true},
		{"किराणा > तांदूळ", rice, true},
		{"Groceries", Place{}, false},
		{"Drinks > Rice", Place{}, false},
	} {
		got, ok := tree.Find(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("Find(%q) = %+v %v, want %+v %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestTree_LabelsNodesAndDeleted(t *testing.T) {
	t.Parallel()
	cats := shopCategories()
	cats[4].Active = false // Drinks: its Tea goes with it
	tree := NewTree(cats)
	rice := Place{idStaples, idRice}
	if tree.Label(rice) != "Staples › Rice" || tree.SubLabel(rice) != "Rice" || rice.Key() != idRice {
		t.Fatal(tree.Label(rice), tree.SubLabel(rice))
	}
	top := Place{Group: idStaples}
	if tree.Label(top) != "Staples" || tree.SubLabel(top) != "Staples" || top.Key() != idStaples {
		t.Fatal(tree.Label(top))
	}
	none := Place{Group: Unsorted}
	if tree.Label(none) != "" || tree.SubLabel(none) != "" || none.Key() != "" || (Place{}).Key() != "" {
		t.Fatal("unsorted has no label or key")
	}
	n := tree.Nodes()
	if len(n) != 2 || n[0].Name != "Household" || n[1].Name != "Staples" || len(n[1].Subs) != 3 || n[1].Subs[0].Name != "Dal" {
		t.Fatalf("nodes in name order = %+v", n)
	}
	for _, gone := range []string{idDrinks, idTea} {
		if got := tree.Of(&Product{Category: gone}); got != (Place{Group: Unsorted}) {
			t.Fatalf("deleted category = %+v", got)
		}
	}
}

func TestSuggest_LearnsFromSortedProducts(t *testing.T) {
	t.Parallel()
	ps := shop()
	ps[0].Category = idSalt // Tata Salt, "namak"
	ps[5].Category = idTea  // Tata Tea Gold, "chai"
	ps[3].Category = idDal  // Toor Dal
	c := openCatalog(t, newFakeStore(ps...), &clock{now: testutil.T0})
	for _, tc := range []struct {
		name, brand string
		aliases     []string
		want        string
	}{
		{"Annapurna Salt", "", nil, idSalt},
		{"Saffola Masala Chai", "", []string{"chai"}, idTea},
		{"Moong Dal", "", nil, idDal},
		{"India Gate Basmati Rice", "", nil, idRice}, // the category's own name
		{"इंडिया गेट तांदूळ", "", nil, idRice},       // and its Marathi name
		{"Tata Sampann", "Tata", nil, ""},            // a brand on two shelves tells nothing
		{"Kitchen towel", "", nil, ""},
		{"1 kg pack", "", nil, ""}, // sizes tell nothing
		{"", "", nil, ""},
	} {
		if got := c.Suggest(tc.name, tc.brand, tc.aliases).Key(); got != tc.want {
			t.Errorf("Suggest(%q, %q) = %q, want %q", tc.name, tc.brand, got, tc.want)
		}
	}
}

func TestSaveCategory_AddRenameDelete(t *testing.T) {
	t.Parallel()
	s := newFakeStore()
	clk := &clock{now: testutil.T0}
	c := openCatalog(t, s, clk)

	snacks, err := c.SaveCategory(ctx, owner, ids.CategoryID{}, CategoryInput{Name: " Snacks ", NameMr: "खाऊ"})
	if err != nil || snacks.Name != "Snacks" || snacks.NameMr != "खाऊ" || !snacks.Active {
		t.Fatal(snacks, err)
	}
	chips, err := c.SaveCategory(ctx, owner, ids.CategoryID{}, CategoryInput{Parent: snacks.ID, Name: "Chips"})
	if err != nil || chips.Parent != snacks.ID {
		t.Fatal(chips, err)
	}
	p, err := c.Save(ctx, owner, ids.ProductID{}, Input{Name: "Lays", Selling: "20", Category: chips.ID.String(), Active: true})
	if err != nil {
		t.Fatal(err)
	}

	writes := len(s.catSaves)
	if _, err := c.SaveCategory(ctx, owner, snacks.ID, CategoryInput{Name: "Snacks", NameMr: "खाऊ"}); err != nil || len(s.catSaves) != writes {
		t.Fatal("saving without changes writes nothing", err)
	}
	renamed, err := c.SaveCategory(ctx, owner, snacks.ID, CategoryInput{Name: "Namkeen"})
	if err != nil || renamed.ID != snacks.ID || c.Tree().Label(c.Tree().Of(&p)) != "Namkeen › Chips" {
		t.Fatal(renamed, err)
	}

	if err := c.DeleteCategory(ctx, owner, snacks.ID); err != nil {
		t.Fatal(err)
	}
	last := s.catSaves[len(s.catSaves)-1]
	if len(last) != 2 || last[0].Category.ID != chips.ID || last[1].Category.ID != snacks.ID || last[0].Category.Active || last[0].Op == last[1].Op {
		t.Fatalf("delete writes subcategories first, inactive: %+v", last)
	}
	if len(c.Tree().Nodes()) != 3 || c.Tree().Of(&p).Group != Unsorted {
		t.Fatal("its products are not sorted")
	}
	if err := c.DeleteCategory(ctx, owner, snacks.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	// The name is free again.
	if _, err := c.SaveCategory(ctx, owner, ids.CategoryID{}, CategoryInput{Name: "Namkeen"}); err != nil {
		t.Fatal(err)
	}
}

func TestSaveCategory_Refusals(t *testing.T) {
	t.Parallel()
	s := newFakeStore()
	c := openCatalog(t, s, &clock{now: testutil.T0})
	add := func(a auth.Actor, id ids.CategoryID, in CategoryInput) error {
		_, err := c.SaveCategory(ctx, a, id, in)
		return err
	}
	name := CategoryInput{Name: "New"}
	for label, tc := range map[string]struct {
		err  error
		want error
	}{
		"helper add":     {add(helper, ids.CategoryID{}, name), auth.ErrForbidden},
		"helper delete":  {c.DeleteCategory(ctx, helper, catID(1)), auth.ErrForbidden},
		"unknown":        {add(owner, catID(90), name), ErrNotFound},
		"unknown parent": {add(owner, ids.CategoryID{}, CategoryInput{Parent: catID(90), Name: "New"}), ErrNotFound},
		"third level":    {add(owner, ids.CategoryID{}, CategoryInput{Parent: catID(2), Name: "New"}), ErrNotFound},
		"duplicate":      {add(owner, ids.CategoryID{}, CategoryInput{Name: "staples"}), ErrCategoryDuplicate},
		"bad name":       {add(owner, ids.CategoryID{}, CategoryInput{Name: ""}), ErrRequired},
	} {
		var fe FieldErrors
		ok := errors.Is(tc.err, tc.want)
		if errors.As(tc.err, &fe) {
			ok = errors.Is(fe[0].Err, tc.want)
		}
		if !ok {
			t.Errorf("%s: err = %v, want %v", label, tc.err, tc.want)
		}
	}
	s.failSave = errBoom
	if err := add(owner, ids.CategoryID{}, name); !errors.Is(err, errBoom) {
		t.Fatal(err)
	}
	if err := c.DeleteCategory(ctx, owner, catID(1)); !errors.Is(err, errBoom) || len(c.Tree().Nodes()) != 3 {
		t.Fatal("a failed write changes nothing", err)
	}
	s.failSave = nil
	for i := len(shopCategories()); i < MaxCategories; i++ {
		if err := add(owner, ids.CategoryID{}, CategoryInput{Name: "C" + catID(uint64(i)).String()[24:]}); err != nil {
			t.Fatal(i, err)
		}
	}
	if err := add(owner, ids.CategoryID{}, name); !errors.Is(err, ErrTooManyCategories) {
		t.Fatal(err)
	}
	s.failCategories = errBoom
	if _, err := Open(ctx, s, Config{Store: storeA, Device: devA, Now: (&clock{}).Now, NewID: seqIDs()}); !errors.Is(err, errBoom) {
		t.Fatal(err)
	}
}

func TestSave_CategoryMustExist(t *testing.T) {
	t.Parallel()
	c := openCatalog(t, newFakeStore(), &clock{now: testutil.T0})
	in := Input{Name: "Basmati", NameMr: "बासमती", Selling: "120", Category: "Groceries", Active: true}
	_, err := c.Save(ctx, owner, ids.ProductID{}, in)
	var fe FieldErrors
	if !errors.As(err, &fe) || len(fe) != 1 || fe[0].Field != FieldCategory || !errors.Is(fe[0].Err, ErrCategoryUnknown) {
		t.Fatalf("err = %v", err)
	}
	in.Category = idRice
	p, err := c.Save(ctx, owner, ids.ProductID{}, in)
	if err != nil || p.Category != idRice || p.NameMr != "बासमती" {
		t.Fatalf("saved %+v, %v", p, err)
	}
	if hits := c.Search("बासमती", false); len(hits) != 1 {
		t.Fatal("the Marathi name is searchable")
	}
	in.Name, in.Category = "Loose item", ""
	if p, err = c.Save(ctx, owner, ids.ProductID{}, in); err != nil || p.Category != "" {
		t.Fatalf("an empty category stays unsorted: %q, %v", p.Category, err)
	}
}

func TestImport_CategoriesAndMarathiNames(t *testing.T) {
	t.Parallel()
	ps := shop()
	ps[0].Category = idSalt
	c := openCatalog(t, newFakeStore(ps...), &clock{now: testutil.T0})
	csv := "name,brand,size,price,category,marathi\n" +
		"Tata Salt,Tata,1 kg,29,,टाटा मीठ\n" + // existing, empty cell: keep its category
		"Rock Salt,,1 kg,40,,\n" + // new: learned from Tata Salt
		"Kaju,,250 g,300,Groceries,\n" + // unknown text, nothing alike: not sorted
		"Room freshener,,1,99,Household,\n" +
		"Kolam,,1 kg,90,Staples > Rice,कोलम\n" +
		"Basmati Rice,,1 kg,90,Staples,\n" // a category refined by the name
	if _, err := c.Import(ctx, owner, csv); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"Tata Salt": idSalt, "Rock Salt": idSalt, "Kaju": "", "Room freshener": idHouse, "Kolam": idRice, "Basmati Rice": idRice}
	got := map[string]Product{}
	for _, p := range c.Page(PageQuery{Limit: 100}).Products {
		got[p.Name] = p
	}
	for name, w := range want {
		if got[name].Category != w {
			t.Errorf("%s = %q, want %q", name, got[name].Category, w)
		}
	}
	if got["Tata Salt"].NameMr != "टाटा मीठ" || got["Kolam"].NameMr != "कोलम" {
		t.Error("Marathi names come from the file")
	}
}
