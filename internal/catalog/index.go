package catalog

import (
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

// maxQueryWords caps how many words of a query are matched; each word gets
// one bit in a uint8 mask.
const maxQueryWords = 8

// fuzzyMinRunes is the shortest query word allowed one typo (PRD F1).
const fuzzyMinRunes = 4

// Match scores for one query word against a product's best word.
const (
	scoreExact  = 4
	scorePrefix = 3
	scoreFuzzy  = 1
	bonusFirst  = 1 // the product's name starts with the first query word
)

// Index is an immutable search index over a snapshot of the products. The
// catalogue builds a new one on every product change and swaps it in, so
// searches never take a lock (AGENTS.md §6.2).
//
// Words of every product's names (English and Marathi), brand, size and aliases go into a sorted
// vocabulary. A query word matches a vocabulary word exactly, as a prefix
// (binary search gives the range), or with one typo; typos are found by
// scanning only vocabulary words whose length is within one of the query
// word's. Trigram filters miss swaps in four-letter words ("sruf" for
// "surf" shares no trigram), and the length scan is fast enough.
type Index struct {
	products  []Product
	byID      map[ids.ProductID]int32
	byKey     map[string]int32 // Product.Key → position
	nameFirst []string         // first word of each normalised name
	byName    []int32          // positions in name order, for browsing
	vocab     []string
	runes     [][]rune  // vocab as runes, for the typo check
	postings  [][]int32 // product positions per vocab word, ascending
	byLen     [][]int32 // vocab positions by rune length
	pool      sync.Pool // *scratch
}

type scratch struct {
	score   []int32
	mask    []uint8
	touched []int32
	query   []rune
}

// NewIndex indexes products. The slice is copied; later changes to it don't
// affect the index.
func NewIndex(products []Product) *Index {
	n := len(products)
	ix := &Index{
		products:  slices.Clone(products),
		byID:      make(map[ids.ProductID]int32, n),
		byKey:     make(map[string]int32, n),
		nameFirst: make([]string, n),
	}
	posts := make(map[string][]int32, n*4)
	names := make([]string, n)
	var words []string
	for i := range ix.products {
		p := &ix.products[i]
		ix.byID[p.ID] = int32(i)     //nolint:gosec // a catalogue never nears 2^31 products
		ix.byKey[p.Key()] = int32(i) //nolint:gosec // as above
		name := normalize(p.Name)
		names[i] = name
		words = tokens(name, words[:0])
		if len(words) > 0 {
			ix.nameFirst[i] = words[0]
		}
		words = tokens(normalize(p.NameMr), words)
		words = tokens(normalize(p.Brand), words)
		words = tokens(normalize(p.Size), words)
		for _, a := range p.Aliases {
			words = tokens(normalize(a), words)
		}
		for _, w := range words {
			l := posts[w]
			if len(l) == 0 || l[len(l)-1] != int32(i) { //nolint:gosec // as above
				posts[w] = append(l, int32(i)) //nolint:gosec // as above
			}
		}
	}
	ix.byName = make([]int32, n)
	for i := range ix.byName {
		ix.byName[i] = int32(i) //nolint:gosec // as above
	}
	slices.SortStableFunc(ix.byName, func(a, b int32) int { return strings.Compare(names[a], names[b]) })
	ix.vocab = make([]string, 0, len(posts))
	for w := range posts {
		ix.vocab = append(ix.vocab, w)
	}
	sort.Strings(ix.vocab)
	ix.runes = make([][]rune, len(ix.vocab))
	ix.postings = make([][]int32, len(ix.vocab))
	for v, w := range ix.vocab {
		ix.runes[v] = []rune(w)
		ix.postings[v] = posts[w]
		l := len(ix.runes[v])
		for len(ix.byLen) <= l {
			ix.byLen = append(ix.byLen, nil)
		}
		ix.byLen[l] = append(ix.byLen[l], int32(v)) //nolint:gosec // as above
	}
	ix.pool.New = func() any {
		return &scratch{score: make([]int32, n), mask: make([]uint8, n)}
	}
	return ix
}

// Len is the number of indexed products.
func (ix *Index) Len() int { return len(ix.products) }

// Product returns the indexed product with id.
func (ix *Index) Product(id ids.ProductID) (Product, bool) {
	i, ok := ix.byID[id]
	if !ok {
		return Product{}, false
	}
	return ix.products[i], true
}

// ByKey returns the indexed product with the given Product.Key.
func (ix *Index) ByKey(key string) (Product, bool) {
	i, ok := ix.byKey[key]
	if !ok {
		return Product{}, false
	}
	return ix.products[i], true
}

// Products returns a copy of every indexed product.
func (ix *Index) Products() []Product { return slices.Clone(ix.products) }

// Hit is one search result.
type Hit struct {
	Product Product
	Score   int32
}

// Search returns up to limit products matching every word of q, best first:
// higher score, then more popular, then by name. Inactive products are
// left out unless includeInactive. popularity may be nil.
func (ix *Index) Search(q string, limit int, includeInactive bool, popularity func(ids.ProductID) int64) []Hit {
	if limit <= 0 {
		return nil
	}
	pos, scores := ix.searchPos(q, includeInactive, popularity)
	if len(pos) == 0 {
		return nil
	}
	out := make([]Hit, 0, min(limit, len(pos)))
	for i := range pos[:min(limit, len(pos))] {
		out = append(out, Hit{Product: ix.products[pos[i]], Score: scores[i]})
	}
	return out
}

// searchPos returns the positions in ix.products of every product matching
// q, best first, with their scores. It copies no products, so a caller
// that needs only a page of them (Catalog.Page) stays fast.
func (ix *Index) searchPos(q string, includeInactive bool, popularity func(ids.ProductID) int64) (pos, scores []int32) {
	var buf [maxQueryWords]string
	words := tokens(normalize(q), buf[:0:maxQueryWords])
	if len(words) == 0 || len(ix.products) == 0 {
		return nil, nil
	}
	sc, _ := ix.pool.Get().(*scratch) //nolint:errcheck // pool.New always returns *scratch
	defer ix.release(sc)
	for wi, w := range words {
		ix.matchWord(sc, w, uint8(1)<<wi)
	}
	full := uint8(1)<<len(words) - 1

	type cand struct {
		pos   int32
		score int32
		pop   int64
	}
	cands := make([]cand, 0, min(len(sc.touched), 64))
	for _, p := range sc.touched {
		if sc.mask[p] != full || (!includeInactive && !ix.products[p].Active) {
			continue
		}
		c := cand{pos: p, score: sc.score[p]}
		if strings.HasPrefix(ix.nameFirst[p], words[0]) {
			c.score += bonusFirst
		}
		if popularity != nil {
			c.pop = popularity(ix.products[p].ID)
		}
		cands = append(cands, c)
	}
	sort.Slice(cands, func(i, j int) bool {
		a, b := cands[i], cands[j]
		if a.score != b.score {
			return a.score > b.score
		}
		if a.pop != b.pop {
			return a.pop > b.pop
		}
		return ix.products[a.pos].Name < ix.products[b.pos].Name
	})
	pos, scores = make([]int32, len(cands)), make([]int32, len(cands))
	for i, c := range cands {
		pos[i], scores[i] = c.pos, c.score
	}
	return pos, scores
}

// matchWord marks every product with a word matching w, keeping only the
// best match per product: exact and prefix matches come first in the
// sorted range, so a product's first mark for this bit is its best.
func (ix *Index) matchWord(sc *scratch, w string, bit uint8) {
	for v := sort.SearchStrings(ix.vocab, w); v < len(ix.vocab) && strings.HasPrefix(ix.vocab[v], w); v++ {
		s := int32(scorePrefix)
		if ix.vocab[v] == w {
			s = scoreExact
		}
		ix.mark(sc, v, bit, s)
	}
	n := utf8.RuneCountInString(w)
	if n < fuzzyMinRunes {
		return
	}
	sc.query = sc.query[:0]
	for _, r := range w {
		sc.query = append(sc.query, r)
	}
	for l := n - 1; l <= n+1; l++ {
		if l >= len(ix.byLen) {
			break
		}
		for _, v := range ix.byLen[l] {
			if withinOneEdit(sc.query, ix.runes[v]) && !strings.HasPrefix(ix.vocab[v], w) {
				ix.mark(sc, int(v), bit, scoreFuzzy)
			}
		}
	}
}

func (ix *Index) mark(sc *scratch, v int, bit uint8, s int32) {
	for _, p := range ix.postings[v] {
		m := sc.mask[p]
		if m&bit != 0 {
			continue
		}
		if m == 0 {
			sc.touched = append(sc.touched, p)
		}
		sc.mask[p] = m | bit
		sc.score[p] += s
	}
}

func (ix *Index) release(sc *scratch) {
	for _, p := range sc.touched {
		sc.mask[p], sc.score[p] = 0, 0
	}
	sc.touched = sc.touched[:0]
	ix.pool.Put(sc)
}
