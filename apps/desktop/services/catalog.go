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
	now     func() time.Time
	log     *slog.Logger
}

// NewCatalog returns the Catalog service.
func NewCatalog(cat *catalog.Catalog, store CatalogStore, storeID ids.StoreID, session *Session, now func() time.Time, log *slog.Logger) *Catalog {
	return &Catalog{cat: cat, store: store, storeID: storeID, session: session, now: now, log: log}
}

// PageSize is how many products one page of the Prices list shows
// (DESIGN.md §6.2): one screen on the reference laptop, and few enough to
// read; the shelf chips and the search box narrow the rest.
const PageSize = 25

// ListQuery is what the Prices list asks for: the search text, a category
// (its ID, catalog.Unsorted, or "" for all), a subcategory ID in it
// ("" for all) and a page number from 1.
type ListQuery struct {
	Text  string `json:"text"`
	Group string `json:"group"`
	Sub   string `json:"sub"`
	Page  int    `json:"page"`
}

// ShelfCount is one chip above the list: a category or subcategory and how
// many of the products found sit there. LabelMr is its Marathi name.
type ShelfCount struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	LabelMr string `json:"labelMr"`
	Count   int    `json:"count"`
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
	tree := c.cat.Tree()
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
		out.Rows = append(out.Rows, rowOf(&res.Products[i], tree, now, staleDays))
	}
	if len(out.Rows) > 0 {
		out.From = (page-1)*PageSize + 1
		out.To = out.From + len(out.Rows) - 1
	}
	out.Groups, out.Subs = chips(tree, res, q.Group, pq.Sub)
	return out, nil
}

// chips lists the categories that hold something found, in name order,
// with "Not sorted" last; the chosen category and subcategory always stay,
// so a filter can be seen and undone even when it finds nothing.
func chips(t *catalog.Tree, p catalog.Page, group, sub string) (groups, subs []ShelfCount) {
	groups, subs = []ShelfCount{}, []ShelfCount{}
	for _, g := range t.Nodes() {
		key := g.ID.String()
		if n := p.Groups[key]; n > 0 || key == group {
			groups = append(groups, ShelfCount{Key: key, Label: g.Name, LabelMr: g.NameMr, Count: n})
		}
		if key != group {
			continue
		}
		for i := range g.Subs {
			id := g.Subs[i].ID.String()
			if n := p.Subs[id]; n > 0 || id == sub {
				subs = append(subs, ShelfCount{Key: id, Label: g.Subs[i].Name, LabelMr: g.Subs[i].NameMr, Count: n})
			}
		}
	}
	// With no categories yet there is nothing to filter by.
	if n := p.Groups[catalog.Unsorted]; (n > 0 && len(t.Nodes()) > 0) || group == catalog.Unsorted {
		groups = append(groups, ShelfCount{Key: catalog.Unsorted, Label: unsortedLabel, Count: n})
	}
	return groups, subs
}

// unsortedLabel names products with no category yet, in chips and the
// picker.
const unsortedLabel = "Not sorted"

// Shelf is one of the owner's categories with its subcategories, for the
// picker and the category manager. Counts include inactive products.
type Shelf struct {
	Key     string       `json:"key"`
	Label   string       `json:"label"`
	LabelMr string       `json:"labelMr"`
	Count   int          `json:"count"`
	Subs    []ShelfCount `json:"subs"`
}

// Shelves returns the owner's categories in name order (ADR 0008).
func (c *Catalog) Shelves() []Shelf {
	nodes := c.cat.Tree().Nodes()
	out := make([]Shelf, 0, len(nodes))
	for _, g := range nodes {
		page := c.cat.Page(catalog.PageQuery{Group: g.ID.String(), IncludeInactive: true})
		sh := Shelf{Key: g.ID.String(), Label: g.Name, LabelMr: g.NameMr, Count: page.Total, Subs: make([]ShelfCount, 0, len(g.Subs))}
		for i := range g.Subs {
			id := g.Subs[i].ID.String()
			sh.Subs = append(sh.Subs, ShelfCount{Key: id, Label: g.Subs[i].Name, LabelMr: g.Subs[i].NameMr, Count: page.Subs[id]})
		}
		out = append(out, sh)
	}
	return out
}

// SaveCategory adds a category (id "", under parent when given) or renames
// one, and returns the new list. Owner only.
func (c *Catalog) SaveCategory(ctx context.Context, id, parent, name, nameMr string) ([]Shelf, error) {
	actor, err := c.actor()
	if err != nil {
		return nil, err
	}
	cid, err := optCategory(id)
	if err != nil {
		return nil, err
	}
	pid, err := optCategory(parent)
	if err != nil {
		return nil, err
	}
	if _, err := c.cat.SaveCategory(ctx, actor, cid, catalog.CategoryInput{Parent: pid, Name: name, NameMr: nameMr}); err != nil {
		return nil, c.mapErr(ctx, "save category", err)
	}
	return c.Shelves(), nil
}

// DeleteCategory removes a category and its subcategories; their products
// stay, not sorted. Owner only.
func (c *Catalog) DeleteCategory(ctx context.Context, id string) ([]Shelf, error) {
	actor, err := c.actor()
	if err != nil {
		return nil, err
	}
	cid, err := ids.Parse[ids.CategoryID](id)
	if err != nil {
		return nil, fail(CodeNotFound, err)
	}
	if err := c.cat.DeleteCategory(ctx, actor, cid); err != nil {
		return nil, c.mapErr(ctx, "delete category", err)
	}
	return c.Shelves(), nil
}

func optCategory(s string) (ids.CategoryID, error) {
	if s == "" {
		return ids.CategoryID{}, nil
	}
	id, err := ids.Parse[ids.CategoryID](s)
	if err != nil {
		return id, fail(CodeNotFound, err)
	}
	return id, nil
}

// Placement is where a product goes: the stored ID and its label
// ("Staples › Rice"), plus the ID of the top category; all empty when not
// sorted.
type Placement struct {
	Key   string `json:"key"`
	Group string `json:"group"`
	Label string `json:"label"`
}

// Suggest guesses the category for a product being typed in, from the
// products already sorted. The owner confirms or changes it.
func (c *Catalog) Suggest(name, brand string, aliases []string) Placement {
	return placement(c.cat.Tree(), c.cat.Suggest(name, brand, aliases))
}

func placement(t *catalog.Tree, p catalog.Place) Placement {
	if p.Key() == "" {
		return Placement{}
	}
	return Placement{Key: p.Key(), Group: p.Group, Label: t.Label(p)}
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
	now, tree := c.now(), c.cat.Tree()
	out := StaleList{Days: days, Total: total, Rows: make([]ProductRow, 0, len(list))}
	for i := range list {
		out.Rows = append(out.Rows, rowOf(&list[i], tree, now, days))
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
	tree := c.cat.Tree()
	d := ProductDetail{Row: rowOf(p, tree, c.now(), days), Form: formOf(p, tree), Place: placement(tree, tree.Of(p)), History: make([]HistoryRow, 0, len(h))}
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
