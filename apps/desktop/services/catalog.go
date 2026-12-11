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

// browseCount is how many products the empty search lists (DESIGN.md §6.2).
const browseCount = catalog.SearchLimit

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

// SearchResult is what the Prices list shows. Mode is "results" for a
// query, or "popular" for the empty search's list: most looked-up first,
// then the rest by name.
type SearchResult struct {
	Mode  string       `json:"mode"`
	Rows  []ProductRow `json:"rows"`
	Total int          `json:"total"` // products in the catalogue
}

// Search finds products for what's typed in the search box. The owner also
// sees inactive products, so they can be switched back on.
func (c *Catalog) Search(ctx context.Context, query string) (SearchResult, error) {
	actor, err := c.actor()
	if err != nil {
		return SearchResult{}, err
	}
	staleDays, err := c.store.StaleDays(ctx)
	if err != nil {
		return SearchResult{}, c.internal(ctx, "read stale days", err)
	}
	now := c.now()
	res := SearchResult{Mode: "results", Total: c.cat.Count(), Rows: []ProductRow{}}
	owner := actor.RequireOwner() == nil
	if isBlank(query) {
		res.Mode = "popular"
		for _, p := range c.cat.Browse(browseCount, owner) {
			res.Rows = append(res.Rows, rowOf(&p, now, staleDays))
		}
		return res, nil
	}
	for _, h := range c.cat.Search(query, owner) {
		res.Rows = append(res.Rows, rowOf(&h.Product, now, staleDays))
	}
	return res, nil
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
		out.Rows = append(out.Rows, rowOf(&list[i], now, days))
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
	d := ProductDetail{Row: rowOf(p, c.now(), days), Form: formOf(p), History: make([]HistoryRow, 0, len(h))}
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

func isBlank(s string) bool {
	for _, r := range s {
		if r != ' ' && r != '\t' {
			return false
		}
	}
	return true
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
