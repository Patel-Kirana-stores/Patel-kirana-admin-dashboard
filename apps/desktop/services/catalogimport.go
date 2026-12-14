package services

import (
	"context"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
)

// Preview limits: every problem row is listed (up to a cap), plus a sample
// of the rest, so a 5,000-row file doesn't flood the dialog.
const (
	previewInvalidLimit = 200
	previewOtherLimit   = 50
)

// ImportPreview is what the import dialog shows before anything is saved.
type ImportPreview struct {
	New            int         `json:"new"`
	Updated        int         `json:"updated"`
	Unchanged      int         `json:"unchanged"`
	Invalid        int         `json:"invalid"`
	IgnoredColumns []string    `json:"ignoredColumns"`
	Rows           []ImportRow `json:"rows"`
}

// ImportRow is one previewed CSV row.
type ImportRow struct {
	Line        int          `json:"line"`
	Name        string       `json:"name"`
	Size        string       `json:"size"`
	Price       string       `json:"price"`
	OldPrice    string       `json:"oldPrice"`
	Status      string       `json:"status"`
	Errors      []FieldIssue `json:"errors"`
	DuplicateOf int          `json:"duplicateOf"`
}

// ImportSummary is what an import saved.
type ImportSummary struct {
	New       int `json:"new"`
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
	Skipped   int `json:"skipped"`
}

// PreviewImport reads a CSV file's text and shows what importing it would
// do. Owner only, like the import itself.
func (c *Catalog) PreviewImport(ctx context.Context, text string) (ImportPreview, error) {
	if err := c.requireOwner(); err != nil {
		return ImportPreview{}, c.mapErr(ctx, "preview import", err)
	}
	pv, err := c.cat.PreviewImport(text)
	if err != nil {
		return ImportPreview{}, c.mapErr(ctx, "preview import", err)
	}
	out := ImportPreview{
		New: pv.New, Updated: pv.Updated, Unchanged: pv.Unchanged, Invalid: pv.Invalid,
		IgnoredColumns: append([]string{}, pv.IgnoredColumns...),
		Rows:           []ImportRow{},
	}
	invalid, other := 0, 0
	for i := range pv.Rows {
		r := &pv.Rows[i]
		if r.Status == catalog.RowInvalid {
			if invalid++; invalid > previewInvalidLimit {
				continue
			}
		} else if other++; other > previewOtherLimit {
			continue
		}
		out.Rows = append(out.Rows, importRowOf(r))
	}
	return out, nil
}

func importRowOf(r *catalog.ImportRow) ImportRow {
	row := ImportRow{
		Line: r.Line, Name: r.Name, Size: r.Size,
		Price: shown(r.Selling), OldPrice: shown(r.OldSelling),
		Status: string(r.Status), Errors: []FieldIssue{}, DuplicateOf: r.DuplicateOf,
	}
	for _, e := range r.Errors {
		row.Errors = append(row.Errors, FieldIssue{Field: e.Field, Code: fieldCode(e.Err)})
	}
	return row
}

// Import saves every valid row of a CSV file. Owner only.
func (c *Catalog) Import(ctx context.Context, text string) (ImportSummary, error) {
	actor, err := c.actor()
	if err != nil {
		return ImportSummary{}, err
	}
	res, err := c.cat.Import(ctx, actor, text)
	if err != nil {
		return ImportSummary{}, c.mapErr(ctx, "import products", err)
	}
	c.log.InfoContext(ctx, "products imported", "new", res.New, "updated", res.Updated, "skipped", res.Skipped)
	return ImportSummary{New: res.New, Updated: res.Updated, Unchanged: res.Unchanged, Skipped: res.Skipped}, nil
}
