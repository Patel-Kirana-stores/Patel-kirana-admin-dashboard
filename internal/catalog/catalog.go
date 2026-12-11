package catalog

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

// SearchLimit is the most results a search returns.
const SearchLimit = 50

// Change is one product write: its new state, the price change it causes
// (nil if prices didn't change) and the outbox operation that carries it
// to the cloud. The store saves all of a batch's changes in one
// transaction.
type Change struct {
	Product Product
	Price   *PriceChange
	Op      ids.OpID
	Device  ids.DeviceID
}

// Store is what the catalogue needs from local storage; store/sqlite
// implements it.
type Store interface {
	Products(ctx context.Context, store ids.StoreID) ([]Product, error)
	Lookups(ctx context.Context, store ids.StoreID) (map[ids.ProductID]int64, error)
	SaveProducts(ctx context.Context, changes []Change) error
	RecordLookup(ctx context.Context, id ids.ProductID, at time.Time) error
	PriceHistory(ctx context.Context, store ids.StoreID, id ids.ProductID) ([]PriceChange, error)
}

// Config identifies this laptop and supplies time and IDs, so tests can
// fix both.
type Config struct {
	Store  ids.StoreID
	Device ids.DeviceID
	Now    func() time.Time
	NewID  func() ([16]byte, error)
}

// Catalog is the live catalogue: products in memory with their search
// index, written through to the store. Reads never lock; writes are
// serialised.
type Catalog struct {
	cfg   Config
	store Store
	write sync.Mutex // one writer at a time; readers use the index pointer
	index atomic.Pointer[Index]

	popMu sync.RWMutex
	pop   map[ids.ProductID]int64 // lookups per product: "most searched"
}

// Open loads every product and lookup count and builds the index.
func Open(ctx context.Context, store Store, cfg Config) (*Catalog, error) {
	if cfg.Now == nil || cfg.NewID == nil || cfg.Store.IsZero() || cfg.Device.IsZero() {
		return nil, errors.New("catalog: incomplete config")
	}
	products, err := store.Products(ctx, cfg.Store)
	if err != nil {
		return nil, fmt.Errorf("load products: %w", err)
	}
	pop, err := store.Lookups(ctx, cfg.Store)
	if err != nil {
		return nil, fmt.Errorf("load lookups: %w", err)
	}
	c := &Catalog{cfg: cfg, store: store, pop: pop}
	c.index.Store(NewIndex(products))
	return c, nil
}

// Count is the number of products, active or not.
func (c *Catalog) Count() int { return c.index.Load().Len() }

// Counts returns how many products are active and how many are not.
func (c *Catalog) Counts() (active, inactive int) {
	products := c.index.Load().products
	for i := range products {
		if products[i].Active {
			active++
		} else {
			inactive++
		}
	}
	return active, inactive
}

// Search finds products for a query (PRD F1).
func (c *Catalog) Search(q string, includeInactive bool) []Hit {
	c.popMu.RLock()
	defer c.popMu.RUnlock()
	return c.index.Load().Search(q, SearchLimit, includeInactive, c.lookupsLocked)
}

func (c *Catalog) lookupsLocked(id ids.ProductID) int64 { return c.pop[id] }

// Browse is the empty search's list (DESIGN.md §6.2): the most looked-up
// products, then the rest by name, up to n. The owner also sees inactive
// products, after the active ones.
func (c *Catalog) Browse(n int, includeInactive bool) []Product {
	out := c.Popular(n)
	seen := make(map[ids.ProductID]bool, len(out))
	for i := range out {
		seen[out[i].ID] = true
	}
	ix := c.index.Load()
	for pass := 0; pass < 2 && len(out) < n; pass++ {
		wantActive := pass == 0
		if !wantActive && !includeInactive {
			break
		}
		for _, i := range ix.byName {
			p := &ix.products[i]
			if len(out) == n {
				break
			}
			if p.Active == wantActive && !seen[p.ID] {
				out = append(out, *p)
			}
		}
	}
	return out
}

// Popular returns up to n active products that have been looked up, most
// looked-up first (the empty-search list, DESIGN.md §6.2).
func (c *Catalog) Popular(n int) []Product {
	ix := c.index.Load()
	c.popMu.RLock()
	type item struct {
		p Product
		n int64
	}
	items := make([]item, 0, len(c.pop))
	for id, count := range c.pop {
		if p, ok := ix.Product(id); ok && p.Active && count > 0 {
			items = append(items, item{p, count})
		}
	}
	c.popMu.RUnlock()
	sort.Slice(items, func(i, j int) bool {
		if items[i].n != items[j].n {
			return items[i].n > items[j].n
		}
		return items[i].p.Name < items[j].p.Name
	})
	out := make([]Product, 0, min(n, len(items)))
	for _, it := range items[:min(n, len(items))] {
		out = append(out, it.p)
	}
	return out
}

// Product returns one product.
func (c *Catalog) Product(id ids.ProductID) (Product, error) {
	p, ok := c.index.Load().Product(id)
	if !ok {
		return Product{}, ErrNotFound
	}
	return p, nil
}

// History returns a product's price changes, newest first.
func (c *Catalog) History(ctx context.Context, id ids.ProductID) ([]PriceChange, error) {
	if _, err := c.Product(id); err != nil {
		return nil, err
	}
	h, err := c.store.PriceHistory(ctx, c.cfg.Store, id)
	if err != nil {
		return nil, fmt.Errorf("price history of %s: %w", id, err)
	}
	return h, nil
}

// Stale returns how many active products haven't had their price checked
// in days, and up to limit of them: most looked-up first, then the longest
// unchecked.
func (c *Catalog) Stale(days, limit int) (int, []Product) {
	now := c.cfg.Now()
	var stale []Product
	for _, p := range c.index.Load().products {
		if p.Active && p.Stale(now, days) {
			stale = append(stale, p)
		}
	}
	c.popMu.RLock()
	sort.Slice(stale, func(i, j int) bool {
		a, b := c.pop[stale[i].ID], c.pop[stale[j].ID]
		if a != b {
			return a > b
		}
		return stale[i].PriceCheckedAt.Before(stale[j].PriceCheckedAt)
	})
	c.popMu.RUnlock()
	return len(stale), stale[:min(limit, len(stale))]
}

// RecordLookup counts that someone looked at a product's price.
func (c *Catalog) RecordLookup(ctx context.Context, id ids.ProductID) error {
	if _, err := c.Product(id); err != nil {
		return err
	}
	if err := c.store.RecordLookup(ctx, id, c.cfg.Now().UTC()); err != nil {
		return fmt.Errorf("record lookup of %s: %w", id, err)
	}
	c.popMu.Lock()
	c.pop[id]++
	c.popMu.Unlock()
	return nil
}

// Save adds a product (id is zero) or edits one. Only the owner may. Every
// change of selling price or MRP writes a price history row and counts as
// a price check. Saving without changes writes nothing.
func (c *Catalog) Save(ctx context.Context, actor auth.Actor, id ids.ProductID, in Input) (Product, error) {
	if err := actor.RequireOwner(); err != nil {
		return Product{}, err
	}
	f, err := in.parse()
	if err != nil {
		return Product{}, err
	}
	c.write.Lock()
	defer c.write.Unlock()
	ix := c.index.Load()
	now := c.cfg.Now().UTC()

	var old Product
	isNew := id.IsZero()
	if !isNew {
		var ok bool
		if old, ok = ix.Product(id); !ok {
			return Product{}, ErrNotFound
		}
	}
	p := old
	if isNew {
		p = Product{StoreID: c.cfg.Store, CreatedAt: now, PriceCheckedAt: now}
		if p.ID, err = newID[ids.ProductID](c.cfg.NewID); err != nil {
			return Product{}, err
		}
	}
	f.apply(&p)
	if dup, ok := ix.ByKey(p.Key()); ok && dup.ID != p.ID {
		return Product{}, FieldErrors{{Field: FieldName, Err: ErrDuplicate}}
	}
	if !isNew && sameContent(&old, &p) {
		return old, nil
	}
	ch, err := c.change(actor, now, &old, p, SourceManual)
	if err != nil {
		return Product{}, err
	}
	if err := c.commit(ctx, ix, []Change{ch}); err != nil {
		return Product{}, err
	}
	return ch.Product, nil
}

// MarkChecked records that the owner confirmed a product's price without
// changing it (PRD F2), resetting its staleness clock.
func (c *Catalog) MarkChecked(ctx context.Context, actor auth.Actor, id ids.ProductID) (Product, error) {
	if err := actor.RequireOwner(); err != nil {
		return Product{}, err
	}
	c.write.Lock()
	defer c.write.Unlock()
	ix := c.index.Load()
	p, ok := ix.Product(id)
	if !ok {
		return Product{}, ErrNotFound
	}
	now := c.cfg.Now().UTC()
	p.PriceCheckedAt, p.UpdatedAt, p.UpdatedBy = now, now, actor.Person
	op, err := newID[ids.OpID](c.cfg.NewID)
	if err != nil {
		return Product{}, err
	}
	ch := Change{Product: p, Op: op, Device: c.cfg.Device}
	if err := c.commit(ctx, ix, []Change{ch}); err != nil {
		return Product{}, err
	}
	return p, nil
}

// change builds the Change that turns old into p. old is the zero Product
// when p is new.
func (c *Catalog) change(actor auth.Actor, now time.Time, old *Product, p Product, src Source) (Change, error) {
	p.UpdatedAt, p.UpdatedBy = now, actor.Person
	ch := Change{Device: c.cfg.Device}
	var err error
	if ch.Op, err = newID[ids.OpID](c.cfg.NewID); err != nil {
		return Change{}, err
	}
	if old.ID.IsZero() || old.Selling != p.Selling || old.MRP != p.MRP {
		p.PriceCheckedAt = now
		pc := PriceChange{
			StoreID: p.StoreID, ProductID: p.ID,
			OldSelling: old.Selling, NewSelling: p.Selling,
			OldMRP: old.MRP, NewMRP: p.MRP,
			Source: src, ChangedBy: actor.Person, ChangedAt: now,
		}
		if pc.ID, err = newID[ids.PriceChangeID](c.cfg.NewID); err != nil {
			return Change{}, err
		}
		ch.Price = &pc
	}
	ch.Product = p
	return ch, nil
}

// commit saves changes, then swaps in an index that includes them. The
// caller holds c.write and passes the index it read under that lock.
func (c *Catalog) commit(ctx context.Context, ix *Index, changes []Change) error {
	if err := c.store.SaveProducts(ctx, changes); err != nil {
		return fmt.Errorf("save %d products: %w", len(changes), err)
	}
	products := ix.Products()
	for i := range changes {
		p := changes[i].Product
		if pos, ok := ix.byID[p.ID]; ok {
			products[pos] = p
		} else {
			products = append(products, p)
		}
	}
	c.index.Store(NewIndex(products))
	return nil
}

func newID[T ~[16]byte](gen func() ([16]byte, error)) (T, error) {
	b, err := gen()
	if err != nil {
		return T{}, fmt.Errorf("new id: %w", err)
	}
	return T(b), nil
}

// cloneAliases keeps a product's alias slice from being shared between the
// index snapshot and an edit in progress.
func cloneAliases(p *Product) { p.Aliases = slices.Clone(p.Aliases) }
