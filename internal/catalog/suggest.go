package catalog

import "unicode/utf8"

// A category is suggested from what the owner has already sorted: the
// words of a new product are compared with the words of the products in
// each category, and with the category's own names. Nothing is built in,
// so the suggestions fit this shop and get better as it is sorted.

// Weights of a matching word, by where it appears in the new product.
const (
	weightName  = 3
	weightAlias = 2
	weightBrand = 1
	// a category's own name in the product ("Basmati Rice" → Rice)
	weightCategoryName = 2 * weightName
	// a suggestion needs at least one telling word
	minScore = 1.0
)

// sizeWords say how much, not what.
var sizeWords = map[string]bool{
	"g": true, "gm": true, "gms": true, "kg": true, "kgs": true, "ml": true, "l": true, "ltr": true,
	"litre": true, "pc": true, "pcs": true, "pack": true, "of": true, "and": true, "the": true,
}

// learner counts, for every word, the sorted products using it per place.
type learner struct {
	tree  *Tree
	words map[string]map[Place]int
	total map[string]int
}

func newLearner(t *Tree, products []Product) *learner {
	l := &learner{tree: t, words: map[string]map[Place]int{}, total: map[string]int{}}
	for i := range products {
		p := &products[i]
		pl := t.Of(p)
		if pl.Group == Unsorted {
			continue
		}
		for w := range productWords(p.Name, p.Brand, p.Aliases) {
			if l.words[w] == nil {
				l.words[w] = map[Place]int{}
			}
			l.words[w][pl]++
			l.total[w]++
		}
	}
	return l
}

// productWords returns each telling word with the weight of the best place
// it appears in.
func productWords(name, brand string, aliases []string) map[string]int {
	out := map[string]int{}
	add := func(s string, weight int) {
		for _, w := range tokens(normalize(s), nil) {
			if utf8.RuneCountInString(w) < 2 || sizeWords[w] || (w[0] >= '0' && w[0] <= '9') {
				continue
			}
			if weight > out[w] {
				out[w] = weight
			}
		}
	}
	add(brand, weightBrand)
	for _, a := range aliases {
		add(a, weightAlias)
	}
	add(name, weightName)
	return out
}

// suggest returns the likeliest place, or Unsorted when nothing tells.
func (l *learner) suggest(name, brand string, aliases []string) Place {
	words := productWords(name, brand, aliases)
	score := map[Place]float64{}
	for w, weight := range words {
		for pl, n := range l.words[w] {
			share := float64(n) / float64(l.total[w])
			score[pl] += float64(weight) * share * share
		}
	}
	for _, n := range l.tree.nodes {
		top := Place{Group: n.ID.String()}
		if named(words, n.Name, n.NameMr) {
			score[top] += weightCategoryName
		}
		for i := range n.Subs {
			if named(words, n.Subs[i].Name, n.Subs[i].NameMr) {
				score[Place{Group: top.Group, Sub: n.Subs[i].ID.String()}] += weightCategoryName
			}
		}
	}
	best, high := Place{Group: Unsorted}, minScore
	for pl, s := range score {
		// ties are settled by the IDs, so the answer never flickers
		if s > high || (s == high && best.Group != Unsorted && pl.Key() < best.Key()) || (s == high && best.Group == Unsorted) {
			best, high = pl, s
		}
	}
	return best
}

// named reports whether every word of one of the names is in words.
func named(words map[string]int, names ...string) bool {
	for _, name := range names {
		parts := tokens(normalize(name), nil)
		all := len(parts) > 0
		for _, w := range parts {
			all = all && words[w] > 0
		}
		if all {
			return true
		}
	}
	return false
}

// Suggest guesses the category for a product being typed in.
func (c *Catalog) Suggest(name, brand string, aliases []string) Place {
	return newLearner(c.tree.Load(), c.index.Load().products).suggest(name, brand, aliases)
}
