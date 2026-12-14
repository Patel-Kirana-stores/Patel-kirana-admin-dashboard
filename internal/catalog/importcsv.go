package catalog

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// CSV import limits.
const (
	MaxImportBytes = 2 << 20
	MaxImportRows  = 5000
)

// ImportErrorCode says why a whole CSV file was refused.
type ImportErrorCode string

// File-level import problems.
const (
	ImportTooLarge      ImportErrorCode = "too_large"
	ImportTooManyRows   ImportErrorCode = "too_many_rows"
	ImportEmpty         ImportErrorCode = "empty"
	ImportBadCSV        ImportErrorCode = "bad_csv"
	ImportMissingColumn ImportErrorCode = "missing_column"
	ImportDupColumn     ImportErrorCode = "duplicate_column"
)

// ImportError refuses a whole file. Line and Column say where, when known.
type ImportError struct {
	Code   ImportErrorCode
	Line   int
	Column string
}

func (e *ImportError) Error() string {
	return fmt.Sprintf("csv import: %s (line %d, column %q)", e.Code, e.Line, e.Column)
}

// RowStatus is what importing a row would do.
type RowStatus string

// Row outcomes.
const (
	RowNew       RowStatus = "new"
	RowUpdate    RowStatus = "update"
	RowUnchanged RowStatus = "unchanged"
	RowInvalid   RowStatus = "invalid"
)

// ErrDuplicateRow marks a row naming the same product as an earlier row.
var ErrDuplicateRow = errors.New("catalog: same product as an earlier row")

// ImportRow is one data row of the file and what importing it would do.
type ImportRow struct {
	Line        int
	Name        string
	Size        string
	Selling     money.Paise // new selling price; zero for an invalid row
	OldSelling  money.Paise // current price when Status is RowUpdate
	Status      RowStatus
	Errors      FieldErrors // when Status is RowInvalid
	DuplicateOf int         // the earlier line, for ErrDuplicateRow
}

// Preview summarises a CSV file before anything is saved (PRD F2).
type Preview struct {
	Rows           []ImportRow
	New            int
	Updated        int
	Unchanged      int
	Invalid        int
	IgnoredColumns []string
}

// columns maps a header (lower-cased, spaces, "_" and "-" removed) to the
// field it fills.
var columns = map[string]string{
	"name": FieldName, "product": FieldName, "productname": FieldName, "item": FieldName, "itemname": FieldName,
	"namemr": FieldNameMr, "marathiname": FieldNameMr, "marathi": FieldNameMr, "नाव": FieldNameMr,
	"brand": FieldBrand,
	"size":  FieldSize, "pack": FieldSize, "packsize": FieldSize, "weight": FieldSize,
	"selling": FieldSelling, "sellingprice": FieldSelling, "price": FieldSelling, "rate": FieldSelling,
	"saleprice": FieldSelling, "sp": FieldSelling,
	"mrp":      FieldMRP,
	"purchase": FieldPurchase, "purchaseprice": FieldPurchase, "cost": FieldPurchase, "costprice": FieldPurchase,
	"cp":       FieldPurchase,
	"category": FieldCategory,
	"supplier": FieldSupplier, "vendor": FieldSupplier,
	"aliases": FieldAliases, "alias": FieldAliases, "othernames": FieldAliases, "localname": FieldAliases,
	"localnames": FieldAliases,
	"active":     fieldActive,
}

const fieldActive = "active"

// planned is a row ready to save.
type planned struct {
	row    ImportRow
	before Product // zero for a new product
	after  Product
}

// PreviewImport parses a CSV file and reports, row by row, what Import
// would do. It saves nothing.
func (c *Catalog) PreviewImport(text string) (Preview, error) {
	pv, _, err := plan(text, c.index.Load(), c.tree.Load())
	return pv, err
}

// ImportResult counts what an import saved.
type ImportResult struct {
	New, Updated, Unchanged, Skipped int
}

// Import saves every valid row of a CSV file in one transaction: new
// products are added and matching products (same name, brand and size)
// get the file's prices, with history rows of source "import". Invalid
// rows are skipped and counted; the preview lists them. Owner only.
func (c *Catalog) Import(ctx context.Context, actor auth.Actor, text string) (ImportResult, error) {
	if err := actor.RequireOwner(); err != nil {
		return ImportResult{}, err
	}
	c.write.Lock()
	defer c.write.Unlock()
	ix := c.index.Load()
	pv, rows, err := plan(text, ix, c.tree.Load())
	if err != nil {
		return ImportResult{}, err
	}
	now := c.cfg.Now().UTC()
	changes := make([]Change, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		if r.row.Status != RowNew && r.row.Status != RowUpdate {
			continue
		}
		p := r.after
		if r.row.Status == RowNew {
			p.StoreID, p.CreatedAt, p.PriceCheckedAt = c.cfg.Store, now, now
			if p.ID, err = newID[ids.ProductID](c.cfg.NewID); err != nil {
				return ImportResult{}, err
			}
		}
		ch, err := c.change(actor, now, &r.before, p, SourceImport)
		if err != nil {
			return ImportResult{}, err
		}
		changes = append(changes, ch)
	}
	res := ImportResult{New: pv.New, Updated: pv.Updated, Unchanged: pv.Unchanged, Skipped: pv.Invalid}
	if len(changes) == 0 {
		return res, nil
	}
	if err := c.commit(ctx, ix, changes); err != nil {
		return ImportResult{}, err
	}
	return res, nil
}

// plan parses the file and works out each row's outcome against ix.
func plan(text string, ix *Index, tree *Tree) (Preview, []planned, error) {
	if len(text) > MaxImportBytes {
		return Preview{}, nil, &ImportError{Code: ImportTooLarge}
	}
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(text, "\ufeff")))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	header, err := r.Read()
	if errors.Is(err, io.EOF) {
		return Preview{}, nil, &ImportError{Code: ImportEmpty}
	}
	if err != nil {
		return Preview{}, nil, badCSV(err)
	}
	cols, ignored, err := mapHeader(header)
	if err != nil {
		return Preview{}, nil, err
	}
	pv := Preview{IgnoredColumns: ignored}
	var rows []planned
	seen := map[string]int{} // key → line
	guess := newLearner(tree, ix.products)
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Preview{}, nil, badCSV(err)
		}
		if len(rows) == MaxImportRows {
			return Preview{}, nil, &ImportError{Code: ImportTooManyRows}
		}
		line, _ := r.FieldPos(0)
		p := planRow(line, rec, cols, ix, seen, guess)
		pv.count(p.row.Status)
		pv.Rows = append(pv.Rows, p.row)
		rows = append(rows, p)
	}
	if len(rows) == 0 {
		return Preview{}, nil, &ImportError{Code: ImportEmpty}
	}
	return pv, rows, nil
}

func badCSV(err error) error {
	line := 0
	var pe *csv.ParseError
	if errors.As(err, &pe) {
		line = pe.Line
	}
	return &ImportError{Code: ImportBadCSV, Line: line}
}

func (pv *Preview) count(s RowStatus) {
	switch s {
	case RowNew:
		pv.New++
	case RowUpdate:
		pv.Updated++
	case RowUnchanged:
		pv.Unchanged++
	default:
		pv.Invalid++
	}
}

// mapHeader returns, for each column, the field it fills ("" = ignored).
func mapHeader(header []string) ([]string, []string, error) {
	cols := make([]string, len(header))
	used := map[string]bool{}
	var ignored []string
	for i, h := range header {
		key := strings.NewReplacer(" ", "", "_", "", "-", "").Replace(strings.ToLower(strings.TrimSpace(h)))
		f, ok := columns[key]
		if !ok {
			if strings.TrimSpace(h) != "" {
				ignored = append(ignored, strings.TrimSpace(h))
			}
			continue
		}
		if used[f] {
			return nil, nil, &ImportError{Code: ImportDupColumn, Line: 1, Column: strings.TrimSpace(h)}
		}
		used[f] = true
		cols[i] = f
	}
	for _, need := range []string{FieldName, FieldSelling} {
		if !used[need] {
			return nil, nil, &ImportError{Code: ImportMissingColumn, Line: 1, Column: need}
		}
	}
	return cols, ignored, nil
}

func planRow(line int, rec, cols []string, ix *Index, seen map[string]int, guess *learner) planned {
	in, has, activeErr := rowInput(rec, cols)
	row := ImportRow{Line: line, Name: strings.TrimSpace(in.Name), Size: strings.TrimSpace(in.Size)}
	f, err := in.parse(guess.tree, guess)
	var fe FieldErrors
	if err != nil {
		errors.As(err, &fe)
	}
	if activeErr != nil {
		fe = append(fe, FieldError{Field: fieldActive, Err: activeErr})
	}
	if len(fe) > 0 {
		row.Status, row.Errors = RowInvalid, fe
		return planned{row: row}
	}
	var p Product
	f.apply(&p)
	key := p.Key()
	if first, dup := seen[key]; dup {
		row.Status, row.DuplicateOf = RowInvalid, first
		row.Errors = FieldErrors{{Field: FieldName, Err: ErrDuplicateRow}}
		return planned{row: row}
	}
	seen[key] = line
	row.Name, row.Size, row.Selling = p.Name, p.Size, p.Selling
	old, exists := ix.ByKey(key)
	if !exists {
		row.Status = RowNew
		return planned{row: row, after: p}
	}
	after, errs := mergeInto(old, &f, has)
	if len(errs) > 0 {
		row.Status, row.Selling, row.Errors = RowInvalid, 0, errs
		return planned{row: row}
	}
	row.OldSelling, row.Status = old.Selling, RowUpdate
	if sameContent(&old, &after) {
		row.Status = RowUnchanged
	}
	return planned{row: row, before: old, after: after}
}

// rowInput reads one record into an Input; has says which optional
// columns hold a value in this row.
func rowInput(rec, cols []string) (Input, map[string]bool, error) {
	in := Input{Active: true}
	has := map[string]bool{}
	var activeErr error
	for i, f := range cols {
		if f == "" || i >= len(rec) {
			continue
		}
		v := strings.TrimSpace(rec[i])
		if v != "" {
			has[f] = true
		}
		switch f {
		case FieldName:
			in.Name = v
		case FieldNameMr:
			in.NameMr = v
		case FieldBrand:
			in.Brand = v
		case FieldSize:
			in.Size = v
		case FieldSelling:
			in.Selling = v
		case FieldMRP:
			in.MRP = v
		case FieldPurchase:
			in.Purchase = v
		case FieldCategory:
			in.Category = v
		case FieldSupplier:
			in.Supplier = v
		case FieldAliases:
			in.Aliases = strings.FieldsFunc(v, func(r rune) bool { return r == ';' || r == '|' })
		case fieldActive:
			in.Active, activeErr = parseYesNo(v)
		}
	}
	return in, has, activeErr
}

// ErrActiveInvalid is a value in the active column that isn't yes or no.
var ErrActiveInvalid = errors.New("catalog: active must be yes or no")

func parseYesNo(v string) (bool, error) {
	switch strings.ToLower(v) {
	case "", "yes", "y", "true", "1":
		return true, nil
	case "no", "n", "false", "0":
		return false, nil
	}
	return true, ErrActiveInvalid
}

// mergeInto applies a row to an existing product: prices always (MRP and
// purchase only when given), category and supplier when given, aliases
// added to the existing ones, active when the column has a value.
func mergeInto(old Product, f *fields, has map[string]bool) (Product, FieldErrors) {
	p := old
	cloneAliases(&p)
	p.Selling = f.selling
	if has[FieldNameMr] {
		p.NameMr = f.nameMr
	}
	if has[FieldMRP] {
		p.MRP = f.mrp
	}
	if has[FieldPurchase] {
		p.Purchase = f.purchase
	}
	if has[FieldCategory] && f.categoryGiven {
		p.Category = f.category
	}
	if has[FieldSupplier] {
		p.Supplier = f.supplier
	}
	if has[fieldActive] {
		p.Active = f.active
	}
	var errs FieldErrors
	if has[FieldAliases] {
		merged, err := cleanAliases(append(p.Aliases, f.aliases...))
		errs.Add(FieldAliases, err)
		if err == nil {
			p.Aliases = merged
		}
	}
	if p.MRP > 0 && p.Selling > p.MRP {
		errs.Add(FieldSelling, ErrMRPBelowSelling)
	}
	return p, errs
}
