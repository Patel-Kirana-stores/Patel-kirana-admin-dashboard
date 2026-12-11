package catalog

// PageQuery asks for one page of the Prices list: products matching Text
// (all when empty), on one shelf when Group is set (Unsorted for products
// without a category) and in one subcategory when Sub is set.
type PageQuery struct {
	Text            string
	Group           string
	Sub             string
	IncludeInactive bool
	Offset          int
	Limit           int
}

// Page is one page of products with the counts the shelf chips show.
// Groups counts every match by group (so chips show what the search finds
// on each shelf); Subs counts the matches in the chosen group.
type Page struct {
	Products []Product
	Places   []Place // where each of Products sits
	Total    int     // matches after the shelf filter
	All      int     // matches before it
	Groups   map[string]int
	Subs     map[string]int
}

// Page returns one page of the list. A search keeps its best-first order;
// without one the list is by name, so a page always shows the same
// products. The search index is complete, so this is a scan of at most
// a few thousand products in memory.
func (c *Catalog) Page(q PageQuery) Page {
	ix := c.index.Load()
	var matched []int32
	if isBlankQuery(q.Text) {
		matched = ix.byNameActiveFirst(q.IncludeInactive)
	} else {
		c.popMu.RLock()
		matched, _ = ix.searchPos(q.Text, q.IncludeInactive, c.lookupsLocked)
		c.popMu.RUnlock()
	}

	out := Page{All: len(matched), Groups: map[string]int{}, Subs: map[string]int{}}
	places := make(map[string]Place, 64) // few distinct categories: read each known one once
	kept := matched[:0]
	var keptPlaces []Place
	for _, i := range matched {
		p := &ix.products[i]
		pl, ok := places[p.Category]
		if !ok {
			var known bool
			if pl, known = c.shelves.Find(p.Category); known {
				places[p.Category] = pl
			} else {
				pl = c.shelves.Of(p)
			}
		}
		out.Groups[pl.Group]++
		if q.Group != "" && pl.Group != q.Group {
			continue
		}
		if q.Group != "" {
			out.Subs[pl.Sub]++
		}
		if q.Sub != "" && pl.Sub != q.Sub {
			continue
		}
		kept = append(kept, i)
		keptPlaces = append(keptPlaces, pl)
	}
	out.Total = len(kept)
	lo := min(max(q.Offset, 0), len(kept))
	hi := min(lo+max(q.Limit, 0), len(kept))
	out.Products = make([]Product, 0, hi-lo)
	for _, i := range kept[lo:hi] {
		out.Products = append(out.Products, ix.products[i])
	}
	out.Places = keptPlaces[lo:hi]
	return out
}

// byNameActiveFirst returns product positions by name: active products,
// then (when asked) the inactive ones.
func (ix *Index) byNameActiveFirst(includeInactive bool) []int32 {
	out := make([]int32, 0, len(ix.byName))
	for pass := 0; pass < 2; pass++ {
		wantActive := pass == 0
		if !wantActive && !includeInactive {
			break
		}
		for _, i := range ix.byName {
			if ix.products[i].Active == wantActive {
				out = append(out, i)
			}
		}
	}
	return out
}

func isBlankQuery(s string) bool {
	var buf [maxQueryWords]string
	return len(tokens(normalize(s), buf[:0:maxQueryWords])) == 0
}
