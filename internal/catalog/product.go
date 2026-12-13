// Package catalog holds the shop's products, their prices and price
// history, and the in-memory search index (PRD F1, F2).
package catalog

import (
	"errors"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// Field length limits, in characters (runes).
const (
	MaxNameRunes     = 80
	MaxBrandRunes    = 40
	MaxSizeRunes     = 20
	MaxCategoryRunes = 40 // one category name
	// a CSV cell may name "Category > Subcategory"
	maxCategoryTextRunes = 2*MaxCategoryRunes + 3
	MaxSupplierRunes     = 60
	MaxAliasRunes        = 40
	MaxAliases           = 20
)

// Validation errors. Each is reported against a field in a FieldErrors.
var (
	ErrRequired        = field.ErrRequired
	ErrTooLong         = field.ErrTooLong
	ErrTextInvalid     = field.ErrTextInvalid
	ErrTooManyAliases  = errors.New("catalog: too many aliases")
	ErrMRPBelowSelling = errors.New("catalog: selling price is above MRP")
	ErrDuplicate       = errors.New("catalog: a product with this name, brand and size already exists")
	ErrNotFound        = errors.New("catalog: product not found")
	ErrSourceInvalid   = errors.New("catalog: unknown price source")
)

// Source says where a price change came from.
type Source string

// Price change sources (AGENTS.md §7.2).
const (
	SourceManual  Source = "manual"
	SourceImport  Source = "import"
	SourceInvoice Source = "invoice"
)

// Valid reports whether s is a known source.
func (s Source) Valid() bool {
	return s == SourceManual || s == SourceImport || s == SourceInvoice
}

// Product is one item on the shelf. MRP and Purchase are zero when unknown;
// a real price is never zero.
type Product struct {
	ID             ids.ProductID
	StoreID        ids.StoreID
	Name           string
	NameMr         string // the name in Marathi, shown under Name
	Brand          string
	Size           string // free text: "1 kg", "500 ml", "pack of 6"
	Category       string
	Supplier       string
	Aliases        []string // local-language names and misspellings, any script
	Selling        money.Paise
	MRP            money.Paise
	Purchase       money.Paise
	Active         bool
	PriceCheckedAt time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	UpdatedBy      ids.PersonID
}

// PriceChange is one row of a product's price history. It is never edited
// or deleted. Old prices are zero for a newly added product.
type PriceChange struct {
	ID         ids.PriceChangeID
	StoreID    ids.StoreID
	ProductID  ids.ProductID
	OldSelling money.Paise
	NewSelling money.Paise
	OldMRP     money.Paise
	NewMRP     money.Paise
	Source     Source
	ChangedBy  ids.PersonID
	ChangedAt  time.Time
}

// Key is what makes two products the same item: the words of the name,
// brand and size after normalising, so "Parle-G, 100g" and "parle g,
// 100 g" are the same. The catalogue keeps keys unique and CSV import
// matches on them.
func (p *Product) Key() string {
	return keyPart(p.Name) + "\x00" + keyPart(p.Brand) + "\x00" + keyPart(p.Size)
}

func keyPart(s string) string { return strings.Join(tokens(normalize(s), nil), " ") }

// Stale reports whether the price was last checked more than days ago.
func (p *Product) Stale(now time.Time, days int) bool {
	return now.Sub(p.PriceCheckedAt) > time.Duration(days)*24*time.Hour
}

// Field names used in FieldErrors; they match the JSON field names the UI
// sends, so it can show each error under its input.
const (
	FieldName     = "name"
	FieldNameMr   = "nameMr"
	FieldBrand    = "brand"
	FieldSize     = "size"
	FieldCategory = "category"
	FieldSupplier = "supplier"
	FieldAliases  = "aliases"
	FieldSelling  = "selling"
	FieldMRP      = "mrp"
	FieldPurchase = "purchase"
)

// FieldError is a problem with one input field.
type FieldError = field.Error

// FieldErrors lists every problem found in an input, so the owner can fix
// them all at once.
type FieldErrors = field.Errors

// Input is a product as typed by the owner (or read from a CSV row).
// Prices are text so parsing and its errors stay in Go.
type Input struct {
	Name     string
	NameMr   string
	Brand    string
	Size     string
	Category string
	Supplier string
	Aliases  []string
	Selling  string
	MRP      string // empty = not known
	Purchase string // empty = not known
	Active   bool
}

// fields is the validated, parsed form of an Input.
type fields struct {
	nameMr                                string
	name, brand, size, category, supplier string
	aliases                               []string
	selling, mrp, purchase                money.Paise
	active                                bool
	categoryGiven                         bool // the row or form had a category, known or not
}

// parse validates every field of in and returns all problems together.
// The category becomes a category ID. Without a guess (the owner's form)
// an unknown category is refused; with one (a CSV row) an unknown or
// missing category is suggested from the products already sorted.
func (in *Input) parse(t *Tree, guess *learner) (fields, error) {
	var (
		f    fields
		errs FieldErrors
		err  error
	)
	f.name, err = cleanText(in.Name, MaxNameRunes, true)
	errs.Add(FieldName, err)
	f.nameMr, err = cleanText(in.NameMr, MaxNameRunes, false)
	errs.Add(FieldNameMr, err)
	f.brand, err = cleanText(in.Brand, MaxBrandRunes, false)
	errs.Add(FieldBrand, err)
	f.size, err = cleanText(in.Size, MaxSizeRunes, false)
	errs.Add(FieldSize, err)
	f.category, err = cleanText(in.Category, maxCategoryTextRunes, false)
	errs.Add(FieldCategory, err)
	f.supplier, err = cleanText(in.Supplier, MaxSupplierRunes, false)
	errs.Add(FieldSupplier, err)
	f.aliases, err = cleanAliases(in.Aliases)
	errs.Add(FieldAliases, err)
	f.placeCategory(t, guess, &errs)
	f.selling, err = parsePrice(in.Selling, true)
	errs.Add(FieldSelling, err)
	f.mrp, err = parsePrice(in.MRP, false)
	errs.Add(FieldMRP, err)
	f.purchase, err = parsePrice(in.Purchase, false)
	errs.Add(FieldPurchase, err)
	// Selling above MRP is illegal in India; only check once both parsed.
	if f.selling > 0 && f.mrp > 0 && f.selling > f.mrp {
		errs.Add(FieldSelling, ErrMRPBelowSelling)
	}
	f.active = in.Active
	if len(errs) > 0 {
		return fields{}, errs
	}
	return f, nil
}

func (f *fields) placeCategory(t *Tree, guess *learner, errs *FieldErrors) {
	f.categoryGiven = f.category != ""
	pl, ok := t.Find(f.category)
	if guess == nil {
		if !ok {
			errs.Add(FieldCategory, ErrCategoryUnknown)
			return
		}
		f.category = pl.Key()
		return
	}
	f.category = ""
	if ok {
		f.category = pl.Key()
	}
	// A CSV row names a whole category or nothing known: the products
	// already sorted say which part of it, if they agree with the row.
	if s := guess.suggest(f.name, f.brand, f.aliases); f.category == "" || (pl.Sub == "" && s.Group == pl.Group) {
		f.category = s.Key()
	}
}

func cleanText(s string, maxRunes int, required bool) (string, error) {
	return field.Text(s, maxRunes, required)
}

// cleanAliases trims each alias, drops empty ones and duplicates (after
// normalising), and checks the limits.
func cleanAliases(in []string) ([]string, error) {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, a := range in {
		a, err := cleanText(a, MaxAliasRunes, false)
		if err != nil {
			return nil, err
		}
		k := normalize(a)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, a)
	}
	if len(out) > MaxAliases {
		return nil, ErrTooManyAliases
	}
	return out, nil
}

// parsePrice parses a price with money.Parse. A price is never zero.
func parsePrice(s string, required bool) (money.Paise, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		if required {
			return 0, ErrRequired
		}
		return 0, nil
	}
	p, err := money.Parse(s)
	if err != nil {
		return 0, err
	}
	if p == 0 {
		return 0, money.ErrInvalid
	}
	return p, nil
}

func (f *fields) apply(p *Product) {
	p.Name, p.NameMr, p.Brand, p.Size = f.name, f.nameMr, f.brand, f.size
	p.Category, p.Supplier = f.category, f.supplier
	p.Aliases = f.aliases
	p.Selling, p.MRP, p.Purchase = f.selling, f.mrp, f.purchase
	p.Active = f.active
}

// sameContent reports whether a and b differ in nothing the owner edits.
func sameContent(a, b *Product) bool {
	if a.Name != b.Name || a.NameMr != b.NameMr || a.Brand != b.Brand || a.Size != b.Size ||
		a.Category != b.Category || a.Supplier != b.Supplier ||
		a.Selling != b.Selling || a.MRP != b.MRP || a.Purchase != b.Purchase ||
		a.Active != b.Active || len(a.Aliases) != len(b.Aliases) {
		return false
	}
	for i := range a.Aliases {
		if a.Aliases[i] != b.Aliases[i] {
			return false
		}
	}
	return true
}
