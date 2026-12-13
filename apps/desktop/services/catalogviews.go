package services

import (
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// ProductRow is one line of the Prices list. Prices are formatted in Go
// ("₹1,240"); MRP is set only when it is above the selling price, which is
// when DESIGN.md §6.2 shows it struck through.
type ProductRow struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	NameMr      string `json:"nameMr"`
	Brand       string `json:"brand"`
	Size        string `json:"size"`
	Price       string `json:"price"`
	MRP         string `json:"mrp"`
	CheckedDays int    `json:"checkedDays"` // whole days since the price was checked
	Stale       bool   `json:"stale"`
	Active      bool   `json:"active"`
	Shelf       string `json:"shelf"` // subcategory (or category) label; "" when not sorted
}

func rowOf(p *catalog.Product, t *catalog.Tree, now time.Time, staleDays int) ProductRow {
	r := ProductRow{
		ID: p.ID.String(), Name: p.Name, NameMr: p.NameMr, Brand: p.Brand, Size: p.Size, Shelf: t.SubLabel(t.Of(p)),
		Price:       p.Selling.String(),
		CheckedDays: max(0, int(now.Sub(p.PriceCheckedAt)/(24*time.Hour))),
		Stale:       p.Stale(now, staleDays),
		Active:      p.Active,
	}
	if p.MRP > p.Selling {
		r.MRP = p.MRP.String()
	}
	return r
}

// ProductForm is a product as the product page edits it. Prices are plain
// text ("110.50"); Go parses and validates them. Category is a category ID
// or "" for not sorted.
type ProductForm struct {
	Name     string   `json:"name"`
	NameMr   string   `json:"nameMr"`
	Brand    string   `json:"brand"`
	Size     string   `json:"size"`
	Category string   `json:"category"`
	Supplier string   `json:"supplier"`
	Aliases  []string `json:"aliases"`
	Selling  string   `json:"selling"`
	MRP      string   `json:"mrp"`
	Purchase string   `json:"purchase"`
	Active   bool     `json:"active"`
}

func formOf(p *catalog.Product, t *catalog.Tree) ProductForm {
	return ProductForm{
		Name: p.Name, NameMr: p.NameMr, Brand: p.Brand, Size: p.Size, Category: t.Of(p).Key(), Supplier: p.Supplier,
		Aliases: append([]string{}, p.Aliases...),
		Selling: plain(p.Selling), MRP: plain(p.MRP), Purchase: plain(p.Purchase),
		Active: p.Active,
	}
}

func (f *ProductForm) input() catalog.Input {
	return catalog.Input{
		Name: f.Name, NameMr: f.NameMr, Brand: f.Brand, Size: f.Size, Category: f.Category, Supplier: f.Supplier,
		Aliases: f.Aliases, Selling: f.Selling, MRP: f.MRP, Purchase: f.Purchase, Active: f.Active,
	}
}

// HistoryRow is one price change. At is UTC (RFC 3339); the UI shows it in
// Asia/Kolkata. Old values are empty for a newly added product.
type HistoryRow struct {
	At         string `json:"at"`
	OldSelling string `json:"oldSelling"`
	NewSelling string `json:"newSelling"`
	OldMRP     string `json:"oldMrp"`
	NewMRP     string `json:"newMrp"`
	Source     string `json:"source"`
	By         string `json:"by"`
}

func historyOf(pc *catalog.PriceChange, people map[ids.PersonID]string) HistoryRow {
	return HistoryRow{
		At:         pc.ChangedAt.UTC().Format(sync.TimeLayout),
		OldSelling: shown(pc.OldSelling), NewSelling: shown(pc.NewSelling),
		OldMRP: shown(pc.OldMRP), NewMRP: shown(pc.NewMRP),
		Source: string(pc.Source), By: people[pc.ChangedBy],
	}
}

// ProductDetail is what the product page shows.
type ProductDetail struct {
	Row     ProductRow   `json:"row"`
	Form    ProductForm  `json:"form"`
	Place   Placement    `json:"place"`
	History []HistoryRow `json:"history"`
}
