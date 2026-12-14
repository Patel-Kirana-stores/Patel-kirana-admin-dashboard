package catalog

import (
	"slices"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func TestSearch_FindsByEveryRoute(t *testing.T) {
	t.Parallel()
	ix := NewIndex(shop())
	tests := []struct {
		name, q string
		want    string // the expected top result
	}{
		{"alias in English", "namak", "Tata Salt"},
		{"alias in Devanagari", "नमक", "Tata Salt"},
		{"alias second word", "तूर", "Toor Dal"},
		{"case-insensitive", "TATA SALT", "Tata Salt"},
		{"accent-insensitive", "cafe", "Café Coffee Powder"},
		{"prefix while typing", "parl", "Parle-G Biscuit"},
		{"typo: swapped letters", "sruf", "Surf Excel Easy Wash"},
		{"typo: missing letter", "biscut", "Parle-G Biscuit"},
		{"typo: wrong letter", "suger", "Sugar"},
		{"size without space", "toor 1kg", "Toor Dal"},
		{"brand", "itc", "Aashirvaad Atta"},
		{"words in any order", "gold tea", "Tata Tea Gold"},
		{"alias to Hindi word", "चीनी", "Sugar"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			hits := ix.Search(tt.q, 10, false, nil)
			if len(hits) == 0 || hits[0].Product.Name != tt.want {
				t.Fatalf("Search(%q) = %q, want %q first", tt.q, names(hits), tt.want)
			}
		})
	}
}

func TestSearch_NoMatch(t *testing.T) {
	t.Parallel()
	ix := NewIndex(shop())
	for _, q := range []string{"", "  ", "xyzzy", "srf", "tata xyzzy", "-"} {
		if hits := ix.Search(q, 10, false, nil); len(hits) != 0 {
			t.Errorf("Search(%q) = %q, want nothing", q, names(hits))
		}
	}
}

func TestSearch_ShortWordsGetNoTypoAllowance(t *testing.T) {
	t.Parallel()
	ix := NewIndex([]Product{prod(1, "Oil", "", "", 100), prod(2, "Dal", "", "", 100)})
	if hits := ix.Search("oli", 10, false, nil); len(hits) != 0 {
		t.Fatalf("3-letter typo matched %q; PRD F1 allows typos from 4 letters", names(hits))
	}
}

func TestSearch_EveryWordMustMatch(t *testing.T) {
	t.Parallel()
	ix := NewIndex(shop())
	got := names(ix.Search("tata 500", 10, false, nil))
	if !slices.Equal(got, []string{"Tata Tea Gold"}) {
		t.Fatalf("Search(tata 500) = %q, want only Tata Tea Gold", got)
	}
}

func TestSearch_Ranking(t *testing.T) {
	t.Parallel()
	ps := []Product{
		prod(1, "Teatime Rusk", "", "", 100), // prefix of "tea"
		prod(2, "Green Tea", "", "", 100),    // exact "tea", not first word
		prod(3, "Tea Masala", "", "", 100),   // exact and first word
		prod(4, "Ginger Teas", "", "", 100),  // prefix
		prod(5, "Pea Snacks", "", "", 100),   // no: "tea" is 3 letters, no typos
	}
	ix := NewIndex(ps)
	got := names(ix.Search("tea", 10, false, nil))
	want := []string{"Tea Masala", "Green Tea", "Teatime Rusk", "Ginger Teas"}
	// Teatime Rusk (prefix 3 + first-word bonus 1) ties Green Tea (exact
	// 4); the tie breaks by name.
	if !slices.Equal(got, []string{"Tea Masala", "Green Tea", "Teatime Rusk", "Ginger Teas"}) {
		t.Fatalf("ranking = %q, want %q", got, want)
	}
}

func TestSearch_PopularityBreaksTies(t *testing.T) {
	t.Parallel()
	a, b := prod(1, "Amul Butter", "", "100 g", 100), prod(2, "Amul Butter", "", "500 g", 100)
	ix := NewIndex([]Product{a, b})
	pop := func(id ids.ProductID) int64 {
		if id == b.ID {
			return 5
		}
		return 1
	}
	got := ix.Search("amul butter", 10, false, pop)
	if got[0].Product.ID != b.ID {
		t.Fatalf("more popular product should come first, got %q", got[0].Product.Size)
	}
}

func TestSearch_InactiveOnlyWhenAsked(t *testing.T) {
	t.Parallel()
	p := prod(1, "Old Soap", "", "", 100)
	p.Active = false
	ix := NewIndex([]Product{p})
	if len(ix.Search("soap", 10, false, nil)) != 0 {
		t.Fatal("inactive product shown to a normal search")
	}
	if len(ix.Search("soap", 10, true, nil)) != 1 {
		t.Fatal("inactive product hidden when includeInactive")
	}
}

func TestSearch_Limit(t *testing.T) {
	t.Parallel()
	ix := NewIndex(genCatalog(300, 1))
	if got := ix.Search("tata", 5, false, nil); len(got) != 5 {
		t.Fatalf("got %d results, want limit 5", len(got))
	}
	if got := ix.Search("tata", 0, false, nil); got != nil {
		t.Fatalf("limit 0 returned %d results", len(got))
	}
	if got := NewIndex(nil).Search("tata", 5, false, nil); got != nil {
		t.Fatal("empty index returned results")
	}
}

func TestIndex_Lookups(t *testing.T) {
	t.Parallel()
	ps := shop()
	ix := NewIndex(ps)
	ps[0].Name = "changed" // the index keeps its own copy
	p, ok := ix.Product(testutil.ID[ids.ProductID](1))
	if !ok || p.Name != "Tata Salt" {
		t.Fatalf("Product = %q, %v", p.Name, ok)
	}
	if _, ok := ix.Product(testutil.ID[ids.ProductID](99)); ok {
		t.Fatal("found a product that doesn't exist")
	}
	k := shop()[1]
	if got, ok := ix.ByKey(k.Key()); !ok || got.ID != k.ID {
		t.Fatal("ByKey didn't find Surf Excel")
	}
	if _, ok := ix.ByKey("nope"); ok {
		t.Fatal("ByKey found a missing key")
	}
	if ix.Len() != len(ps) || len(ix.Products()) != len(ps) {
		t.Fatal("Len/Products mismatch")
	}
}

// Property: in any generated catalogue, every product is found by its own
// full name, and by its name with one letter of a long word swapped.
func TestSearch_EveryProductFindableByItsName(t *testing.T) {
	t.Parallel()
	for seed := uint64(1); seed <= 5; seed++ {
		ps := genCatalog(600, seed)
		ix := NewIndex(ps)
		for _, p := range ps {
			if !containsID(ix.Search(p.Name+" "+p.Size, SearchLimit, false, nil), p.ID) {
				t.Fatalf("seed %d: %q not found by its name and size", seed, p.Name)
			}
			typo := swapInLongWord(p.Name)
			if !containsID(ix.Search(typo+" "+p.Brand+" "+p.Size, SearchLimit, false, nil), p.ID) {
				t.Fatalf("seed %d: %q not found by %q", seed, p.Name, typo)
			}
		}
	}
}

func containsID(hits []Hit, id ids.ProductID) bool {
	for _, h := range hits {
		if h.Product.ID == id {
			return true
		}
	}
	return false
}

// swapInLongWord swaps the 2nd and 3rd letters of the first word of 4+
// letters.
func swapInLongWord(s string) string {
	ws := tokens(normalize(s), nil)
	for i, w := range ws {
		r := []rune(w)
		if len(r) >= 4 && classOf(r[0]) == classLetter {
			r[1], r[2] = r[2], r[1]
			ws[i] = string(r)
			break
		}
	}
	out := ""
	for i, w := range ws {
		if i > 0 {
			out += " "
		}
		out += w
	}
	return out
}

func BenchmarkSearch3000(b *testing.B) {
	ix := NewIndex(genCatalog(3000, 42))
	queries := []string{"t", "ta", "tata", "tata gold", "masala 100", "biscut", "nestle noodles", "xyz"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		ix.Search(queries[i%len(queries)], SearchLimit, false, nil)
	}
}

func BenchmarkNewIndex3000(b *testing.B) {
	ps := genCatalog(3000, 42)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		NewIndex(ps)
	}
}
