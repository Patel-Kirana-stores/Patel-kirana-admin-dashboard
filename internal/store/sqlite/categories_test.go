package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func categoryChange(n, op uint64, store ids.StoreID, parent ids.CategoryID) catalog.CategoryChange {
	return catalog.CategoryChange{
		Category: catalog.Category{
			ID: testutil.ID[ids.CategoryID](n), StoreID: store, Parent: parent, Name: "Staples", NameMr: "किराणा",
			Active: true, CreatedAt: testutil.T0, UpdatedAt: testutil.T0, UpdatedBy: owner,
		},
		Op: opID(op), Device: devA,
	}
}

func TestSaveCategories_RoundTripOutboxAndGuards(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	top := categoryChange(1, 1, storeA, ids.CategoryID{})
	sub := categoryChange(2, 2, storeA, top.Category.ID)
	if err := db.SaveCategories(ctx, []catalog.CategoryChange{top, sub}); err != nil {
		t.Fatal(err)
	}
	got, err := db.Categories(ctx, storeA)
	if err != nil || len(got) != 2 {
		t.Fatal(got, err)
	}
	for _, c := range got {
		want := top.Category
		if c.ID == sub.Category.ID {
			want = sub.Category
		}
		if c != want {
			t.Errorf("category = %+v, want %+v", c, want)
		}
	}
	if n := count(t, db, `outbox WHERE entity = 'category' AND payload LIKE '%"name_mr":"किराणा"%'`); n != 2 {
		t.Fatalf("category outbox rows = %d, want 2", n)
	}

	// Another store cannot take over a category.
	storeB := testutil.ID[ids.StoreID](2)
	if err := db.CreateStore(ctx, storeB, "Other", testutil.T0); err != nil {
		t.Fatal(err)
	}
	hijack := categoryChange(1, 3, storeB, ids.CategoryID{})
	if err := db.SaveCategories(ctx, []catalog.CategoryChange{hijack}); !errors.Is(err, ErrWrongStore) {
		t.Fatalf("err = %v, want ErrWrongStore", err)
	}
	// A failed batch writes nothing.
	bad := categoryChange(3, 4, storeA, testutil.ID[ids.CategoryID](99))
	good := categoryChange(4, 5, storeA, ids.CategoryID{})
	if err := db.SaveCategories(ctx, []catalog.CategoryChange{good, bad}); err == nil {
		t.Fatal("a subcategory of nothing was saved")
	}
	if n := count(t, db, "categories"); n != 2 {
		t.Fatalf("categories = %d, want 2", n)
	}
}
