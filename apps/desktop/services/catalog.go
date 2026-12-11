package services

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// staleListLimit caps the stale list; the total is still reported.
const staleListLimit = 200

// Stale-day bounds, matching the local_settings CHECK.
const (
	minStaleDays = 1
	maxStaleDays = 365
)

var errDaysRange = errors.New("services: days must be 1 to 365")

// CatalogStore is what the Catalog service needs from local storage
// besides the catalogue itself.
type CatalogStore interface {
	StaleDays(ctx context.Context) (int, error)
	SetStaleDays(ctx context.Context, days int) error
	PeopleNames(ctx context.Context, store ids.StoreID) (map[ids.PersonID]string, error)
	PriceChangesSince(ctx context.Context, store ids.StoreID, since time.Time) (int, error)
}

// Catalog is the Prices screen's service: search, product editing, price
// history, the stale list and CSV import.
type Catalog struct {
	cat     *catalog.Catalog
	store   CatalogStore
	storeID ids.StoreID
	session *Session
	shelves *catalog.Shelves
	now     func() time.Time
	log     *slog.Logger
}

// NewCatalog returns the Catalog service.
func NewCatalog(cat *catalog.Catalog, store CatalogStore, storeID ids.StoreID, session *Session, now func() time.Time, log *slog.Logger) *Catalog {
	return &Catalog{cat: cat, store: store, storeID: storeID, session: session, shelves: catalog.NewShelves(), now: now, log: log}
}

// PageSize is how many products one page of the Prices list shows
// (DESIGN.md §6.2): one screen on the reference laptop, and few enough to
// read; the shelf chips and the search box narrow the rest.
const PageSize = 25

// ListQuery is what the Prices list asks for: the search text, a shelf
// (group key, catalog.Unsorted, or "" for all), a subcategory key in it
// ("" for all) and a page number from 1.
type ListQuery struct {
	Text  string `json:"text"`
	Group string `json:"group"`
	Sub   string `json:"sub"`
	Page  int    `json:"page"`
}

// ShelfCount is one chip above the list: a shelf or subcategory and how
// many of the products found sit there.
type ShelfCount struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// ListPage is one page of the Prices list. All counts the products found
// before the shelf filter (the "All" chip); Total counts them after it.
// Page is the page shown, clamped to 1..Pages.
type ListPage struct {
	Rows     []ProductRow `json:"rows"`
	Page     int          `json:"page"`
	Pages    int          `json:"pages"`
	PageSize int          `json:"pageSize"`
	From     int          `json:"from"` // 1-based number of the first row shown; 0 when none
	To       int          `json:"to"`
	Total    int          `json:"total"`
	All      int          `json:"all"`
	Catalog  int          `json:"catalog"` // products in the catalogue, found or not
	Groups   []ShelfCount `json:"groups"`
	Subs     []ShelfCount `json:"subs"`
}

// List returns one page of products for the Prices screen (PRD F1). The
// owner also sees inactive products, after the active ones, so they can
// be switched back on.
func (c *Catalog) List(ctx context.Context, q ListQuery) (ListPage, error) {
	actor, err := c.actor()
	if err != nil {
		return ListPage{}, err
	}
	staleDays, err := c.store.StaleDays(ctx)
	if err != nil {
		return ListPage{}, c.internal(ctx, "read stale days", err)
	}
	pq := catalog.PageQuery{Text: q.Text, Group: q.Group, Sub: q.Sub, IncludeInactive: actor.RequireOwner() == nil, Limit: PageSize}
	if pq.Group == "" {
		pq.Sub = ""
	}
	page := max(q.Page, 1)
	pq.Offset = (page - 1) * PageSize
	res := c.cat.Page(pq)
	pages := max(1, (res.Total+PageSize-1)/PageSize)
	if page > pages { // the list shrank under the owner: show its last page
		page = pages
		pq.Offset = (page - 1) * PageSize
		res = c.cat.Page(pq)
	}
	now := c.now()
	out := ListPage{
		Rows: make([]ProductRow, 0, len(res.Products)), Page: page, Pages: pages, PageSize: PageSize,
		Total: res.Total, All: res.All, Catalog: c.cat.Count(),
	}
	for i := range res.Products {
		out.Rows = append(out.Rows, rowOf(&res.Products[i], c.shelves, now, staleDays))
	}
	if len(out.Rows) > 0 {
		out.From = (page-1)*PageSize + 1
		out.To = out.From + len(out.Rows) - 1
	}
	out.Groups, out.Subs = c.chips(res, q.Group, pq.Sub)
	return out, nil
}

// chips lists the shelves that hold something found, in shelf order, with
// "Not sorted" last; the chosen shelf and subcategory always stay, so a
// filter can be seen and undone even when it finds nothing.
func (c *Catalog) chips(p catalog.Page, group, sub string) (groups, subs []ShelfCount) {
	groups, subs = []ShelfCount{}, []ShelfCount{}
	for _, g := range c.shelves.Groups() {
		if n := p.Groups[g.Key]; n > 0 || g.Key == group {
			groups = append(groups, ShelfCount{Key: g.Key, Label: g.Label, Count: n})
		}
		if g.Key != group {
			continue
		}
		for _, s := range g.Subs {
			if n := p.Subs[s.Key]; n > 0 || s.Key == sub {
				subs = append(subs, ShelfCount{Key: s.Key, Label: s.Label, Count: n})
			}
		}
	}
	if n := p.Groups[catalog.Unsorted]; n > 0 || group == catalog.Unsorted {
		groups = append(groups, ShelfCount{Key: catalog.Unsorted, Label: unsortedLabel, Count: n})
	}
	return groups, subs
}

// unsortedLabel names products with no shelf yet, in chips and the picker.
const unsortedLabel = "Not sorted"

// Shelf is a category with its subcategories, for the category picker.
type Shelf struct {
	Key   string       `json:"key"`
	Label string       `json:"label"`
	Subs  []ShelfCount `json:"subs"` // Count is unused (0) here
}

// Shelves returns the built-in categories in shelf order (ADR 0006).
func (c *Catalog) Shelves() []Shelf {
	groups := c.shelves.Groups()
	out := make([]Shelf, 0, len(groups))
	for _, g := range groups {
		sh := Shelf{Key: g.Key, Label: g.Label, Subs: make([]ShelfCount, 0, len(g.Subs))}
		for _, s := range g.Subs {
			sh.Subs = append(sh.Subs, ShelfCount{Key: s.Key, Label: s.Label})
		}
		out = append(out, sh)
	}
	return out
}

// Placement is where a product goes: the stored key ("staples/rice") and
// its label ("Staples › Rice and poha"); both empty when not sorted.
type Placement struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// Suggest guesses the shelf for a product being typed in, from its name,
// brand and local names. The owner confirms or changes it.
func (c *Catalog) Suggest(name, brand string, aliases []string) Placement {
	return c.placement(c.shelves.Suggest(name, brand, aliases))
}

func (c *Catalog) placement(p catalog.Place) Placement {
	return Placement{Key: p.Key(), Label: c.shelves.Label(p)}
}

// Lookup records that a product's price was looked at, for "most searched".
func (c *Catalog) Lookup(ctx context.Context, id string) error {
	pid, err := ids.Parse[ids.ProductID](id)
	if err != nil {
		return fail(CodeNotFound, err)
	}
	return c.mapErr(ctx, "record lookup", c.cat.RecordLookup(ctx, pid))
}

// Product returns one product for the product panel.
func (c *Catalog) Product(ctx context.Context, id string) (ProductDetail, error) {
	pid, err := ids.Parse[ids.ProductID](id)
	if err != nil {
		return ProductDetail{}, fail(CodeNotFound, err)
	}
	p, err := c.cat.Product(pid)
	if err != nil {
		return ProductDetail{}, c.mapErr(ctx, "read product", err)
	}
	return c.detail(ctx, &p)
}

// Save adds a product (id "") or edits one. Owner only.
func (c *Catalog) Save(ctx context.Context, id string, form ProductForm) (ProductDetail, error) {
	var pid ids.ProductID
	if id != "" {
		var err error
		if pid, err = ids.Parse[ids.ProductID](id); err != nil {
			return ProductDetail{}, fail(CodeNotFound, err)
		}
	}
	actor, err := c.actor()
	if err != nil {
		return ProductDetail{}, err
	}
	p, err := c.cat.Save(ctx, actor, pid, form.input())
	if err != nil {
		return ProductDetail{}, c.mapErr(ctx, "save product", err)
	}
	return c.detail(ctx, &p)
}

// MarkChecked confirms a product's price without changing it. Owner only.
func (c *Catalog) MarkChecked(ctx context.Context, id string) (ProductDetail, error) {
	pid, err := ids.Parse[ids.ProductID](id)
	if err != nil {
		return ProductDetail{}, fail(CodeNotFound, err)
	}
	actor, err := c.actor()
	if err != nil {
		return ProductDetail{}, err
	}
	p, err := c.cat.MarkChecked(ctx, actor, pid)
	if err != nil {
		return ProductDetail{}, c.mapErr(ctx, "mark price checked", err)
	}
	return c.detail(ctx, &p)
}

// StaleList is the list of prices not checked in Days days.
type StaleList struct {
	Days  int          `json:"days"`
	Total int          `json:"total"`
	Rows  []ProductRow `json:"rows"`
}

// Stale returns the stale-price list (PRD F2).
func (c *Catalog) Stale(ctx context.Context) (StaleList, error) {
	days, err := c.store.StaleDays(ctx)
	if err != nil {
		return StaleList{}, c.internal(ctx, "read stale days", err)
	}
	total, list := c.cat.Stale(days, staleListLimit)
	now := c.now()
	out := StaleList{Days: days, Total: total, Rows: make([]ProductRow, 0, len(list))}
	for i := range list {
		out.Rows = append(out.Rows, rowOf(&list[i], c.shelves, now, days))
	}
	return out, nil
}

// Summary is the Prices dashboard's figures.
type Summary struct {
	Products    int `json:"products"` // active
	Inactive    int `json:"inactive"`
	Stale       int `json:"stale"`
	StaleDays   int `json:"staleDays"`
	ChangesWeek int `json:"changesWeek"` // price changes in the last 7 days
}

// summaryWindow is how far back "price changes this week" looks.
const summaryWindow = 7 * 24 * time.Hour

// Summary returns the figures shown above the Prices list.
func (c *Catalog) Summary(ctx context.Context) (Summary, error) {
	days, err := c.store.StaleDays(ctx)
	if err != nil {
		return Summary{}, c.internal(ctx, "read stale days", err)
	}
	changes, err := c.store.PriceChangesSince(ctx, c.storeID, c.now().Add(-summaryWindow))
	if err != nil {
		return Summary{}, c.internal(ctx, "count price changes", err)
	}
	active, inactive := c.cat.Counts()
	stale, _ := c.cat.Stale(days, 0)
	return Summary{Products: active, Inactive: inactive, Stale: stale, StaleDays: days, ChangesWeek: changes}, nil
}

// SetStaleDays changes how many days make a price stale. Owner only.
func (c *Catalog) SetStaleDays(ctx context.Context, days int) (StaleList, error) {
	if err := c.requireOwner(); err != nil {
		return StaleList{}, c.mapErr(ctx, "set stale days", err)
	}
	if days < minStaleDays || days > maxStaleDays {
		return StaleList{}, &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "days", Code: fieldCode(errDaysRange)}}, err: errDaysRange}
	}
	if err := c.store.SetStaleDays(ctx, days); err != nil {
		return StaleList{}, c.internal(ctx, "set stale days", err)
	}
	return c.Stale(ctx)
}

func (c *Catalog) detail(ctx context.Context, p *catalog.Product) (ProductDetail, error) {
	h, err := c.cat.History(ctx, p.ID)
	if err != nil {
		return ProductDetail{}, c.mapErr(ctx, "read price history", err)
	}
	people, err := c.store.PeopleNames(ctx, c.storeID)
	if err != nil {
		return ProductDetail{}, c.internal(ctx, "read people", err)
	}
	days, err := c.store.StaleDays(ctx)
	if err != nil {
		return ProductDetail{}, c.internal(ctx, "read stale days", err)
	}
	d := ProductDetail{Row: rowOf(p, c.shelves, c.now(), days), Form: formOf(p, c.shelves), Place: c.placement(c.shelves.Of(p)), History: make([]HistoryRow, 0, len(h))}
	for i := range h {
		d.History = append(d.History, historyOf(&h[i], people))
	}
	return d, nil
}

func (c *Catalog) mapErr(ctx context.Context, what string, err error) error {
	return mapErr(ctx, c.log, c.now(), what, err)
}

func (c *Catalog) internal(ctx context.Context, what string, err error) error {
	return internalErr(ctx, c.log, what, err)
}

// actor is the signed-in person, or the locked error for the UI.
func (c *Catalog) actor() (auth.Actor, error) {
	a, err := c.session.Actor()
	if err != nil {
		return auth.Actor{}, &Error{Code: CodeLocked, err: err}
	}
	return a, nil
}

// money formatting helpers for view models.
func shown(p money.Paise) string {
	if p == 0 {
		return ""
	}
	return p.String()
}

func plain(p money.Paise) string {
	if p == 0 {
		return ""
	}
	return p.Plain()
}

func (c *Catalog) requireOwner() error {
	a, err := c.actor()
	if err != nil {
		return err
	}
	return a.RequireOwner()
}
