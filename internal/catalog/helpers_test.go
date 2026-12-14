package catalog

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

var (
	storeA = testutil.ID[ids.StoreID](1)
	devA   = testutil.ID[ids.DeviceID](2)
	owner  = auth.Actor{Person: testutil.ID[ids.PersonID](3), Role: auth.RoleOwner}
	helper = auth.Actor{Person: testutil.ID[ids.PersonID](4), Role: auth.RoleHelper}
)

// fakeStore is an in-memory Store. It is a test double for the catalogue's
// own logic; store/sqlite has its own tests against a real database.
type fakeStore struct {
	mu       sync.Mutex
	products map[ids.ProductID]Product
	history  []PriceChange
	lookups  map[ids.ProductID]int64
	saves    [][]Change
	cats     map[ids.CategoryID]Category
	catSaves [][]CategoryChange
	failSave error
	failLoad error

	failCategories error
}

func newFakeStore(ps ...Product) *fakeStore {
	s := &fakeStore{products: map[ids.ProductID]Product{}, lookups: map[ids.ProductID]int64{}, cats: map[ids.CategoryID]Category{}}
	for _, c := range shopCategories() {
		s.cats[c.ID] = c
	}
	for _, p := range ps {
		s.products[p.ID] = p
	}
	return s
}

func (s *fakeStore) Products(context.Context, ids.StoreID) ([]Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failLoad != nil {
		return nil, s.failLoad
	}
	out := make([]Product, 0, len(s.products))
	for _, p := range s.products {
		out = append(out, p)
	}
	return out, nil
}

func (s *fakeStore) Categories(context.Context, ids.StoreID) ([]Category, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failCategories != nil {
		return nil, s.failCategories
	}
	out := make([]Category, 0, len(s.cats))
	for _, c := range s.cats {
		out = append(out, c)
	}
	return out, nil
}

func (s *fakeStore) SaveCategories(_ context.Context, changes []CategoryChange) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failSave != nil {
		return s.failSave
	}
	s.catSaves = append(s.catSaves, changes)
	for _, c := range changes {
		s.cats[c.Category.ID] = c.Category
	}
	return nil
}

func (s *fakeStore) Lookups(context.Context, ids.StoreID) (map[ids.ProductID]int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[ids.ProductID]int64, len(s.lookups))
	for k, v := range s.lookups {
		out[k] = v
	}
	return out, nil
}

func (s *fakeStore) SaveProducts(_ context.Context, changes []Change) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failSave != nil {
		return s.failSave
	}
	s.saves = append(s.saves, changes)
	for _, c := range changes {
		s.products[c.Product.ID] = c.Product
		if c.Price != nil {
			s.history = append(s.history, *c.Price)
		}
	}
	return nil
}

func (s *fakeStore) RecordLookup(_ context.Context, id ids.ProductID, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lookups[id]++
	return nil
}

func (s *fakeStore) PriceHistory(_ context.Context, _ ids.StoreID, id ids.ProductID) ([]PriceChange, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []PriceChange
	for i := len(s.history) - 1; i >= 0; i-- {
		if s.history[i].ProductID == id {
			out = append(out, s.history[i])
		}
	}
	return out, nil
}

// clock is a settable fake clock.
type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

// seqIDs returns deterministic UUIDv7-shaped IDs from 1000 upwards.
func seqIDs() func() ([16]byte, error) {
	var mu sync.Mutex
	n := uint64(1000)
	return func() ([16]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		n++
		return testutil.ID[[16]byte](n), nil
	}
}

func openCatalog(t testing.TB, s *fakeStore, clk *clock) *Catalog {
	t.Helper()
	c, err := Open(context.Background(), s, Config{Store: storeA, Device: devA, Now: clk.Now, NewID: seqIDs()})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// prod builds an active product checked at testutil.T0.
func prod(n uint64, name, brand, size string, selling money.Paise, aliases ...string) Product {
	return Product{
		ID: testutil.ID[ids.ProductID](n), StoreID: storeA,
		Name: name, Brand: brand, Size: size, Aliases: aliases,
		Selling: selling, Active: true,
		PriceCheckedAt: testutil.T0, CreatedAt: testutil.T0, UpdatedAt: testutil.T0,
		UpdatedBy: owner.Person,
	}
}

// shop is a small realistic catalogue.
func shop() []Product {
	return []Product{
		prod(1, "Tata Salt", "Tata", "1 kg", 2800, "namak", "नमक"),
		prod(2, "Surf Excel Easy Wash", "HUL", "1 kg", 13000, "surf"),
		prod(3, "Parle-G Biscuit", "Parle", "250 g", 2500, "parle g", "biscuit"),
		prod(4, "Toor Dal", "", "1 kg", 16000, "arhar", "तूर दाल"),
		prod(5, "Café Coffee Powder", "Bru", "100 g", 9500),
		prod(6, "Tata Tea Gold", "Tata", "500 g", 33000, "chai"),
		prod(7, "Aashirvaad Atta", "ITC", "5 kg", 27500, "atta", "गेहूं आटा"),
		prod(8, "Sugar", "", "1 kg", 4600, "cheeni", "चीनी"),
	}
}

var (
	words  = []string{"rice", "oil", "soap", "tea", "dal", "atta", "masala", "ghee", "biscuit", "namkeen", "shampoo", "paste", "powder", "juice", "noodles", "sauce", "jam", "honey", "salt", "sugar"}
	brands = []string{"Tata", "Amul", "Parle", "Britannia", "Dabur", "Patanjali", "HUL", "ITC", "Nestle", "Haldiram", "Everest", "MDH", "Fortune", "Saffola", "Colgate"}
	sizes  = []string{"100 g", "200 g", "250 g", "500 g", "1 kg", "5 kg", "100 ml", "500 ml", "1 l", "pack of 6"}
	adjs   = []string{"Gold", "Premium", "Classic", "Fresh", "Pure", "Super", "Special", "Lite", "Kesar", "Desi", "Royal", "Magic"}
)

// genCatalog returns n distinct, deterministic, plausible products.
func genCatalog(n int, seed uint64) []Product {
	r := rand.New(rand.NewPCG(seed, seed^0x9e3779b9))
	out := make([]Product, 0, n)
	seen := map[string]bool{}
	for i := 0; len(out) < n; i++ {
		name := fmt.Sprintf("%s %s %s", brands[r.IntN(len(brands))], adjs[r.IntN(len(adjs))], words[r.IntN(len(words))])
		if r.IntN(3) == 0 {
			name += fmt.Sprintf(" %d", r.IntN(90)+10)
		}
		p := prod(uint64(10_000+i), name, brands[r.IntN(len(brands))], sizes[r.IntN(len(sizes))], money.Paise(r.IntN(50_000)+100))
		if seen[p.Key()] {
			continue
		}
		seen[p.Key()] = true
		if r.IntN(4) == 0 {
			p.Aliases = []string{words[r.IntN(len(words))] + " " + adjs[r.IntN(len(adjs))]}
		}
		out = append(out, p)
	}
	return out
}

func names(hits []Hit) []string {
	out := make([]string, len(hits))
	for i, h := range hits {
		out[i] = h.Product.Name
	}
	return out
}

var errBoom = errors.New("disk on fire")

// catID numbers the categories of the test shop.
func catID(n uint64) ids.CategoryID { return testutil.ID[ids.CategoryID](500 + n) }

// The test shop's categories, as stored on a product.
var (
	idStaples = catID(1).String()
	idRice    = catID(2).String()
	idDal     = catID(3).String()
	idSalt    = catID(4).String()
	idDrinks  = catID(5).String()
	idTea     = catID(6).String()
	idHouse   = catID(7).String()
)

func category(n uint64, parent ids.CategoryID, name, nameMr string) Category {
	return Category{ID: catID(n), StoreID: storeA, Parent: parent, Name: name, NameMr: nameMr,
		Active: true, CreatedAt: testutil.T0, UpdatedAt: testutil.T0, UpdatedBy: owner.Person}
}

// shopCategories is what an owner might have made.
func shopCategories() []Category {
	top := ids.CategoryID{}
	return []Category{
		category(1, top, "Staples", "किराणा"),
		category(2, catID(1), "Rice", "तांदूळ"),
		category(3, catID(1), "Dal", "डाळ"),
		category(4, catID(1), "Sugar and salt", ""),
		category(5, top, "Drinks", ""),
		category(6, catID(5), "Tea", "चहा"),
		category(7, top, "Household", ""),
	}
}
