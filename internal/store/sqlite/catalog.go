package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite/sqlitedb"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// HistoryLimit is how many price changes PriceHistory returns, newest
// first (AGENTS.md §6.2: lists that grow are bounded).
const HistoryLimit = 200

// ErrWrongStore is returned when a write targets a row of another store.
var ErrWrongStore = errors.New("sqlite: row belongs to another store")

var _ catalog.Store = (*DB)(nil)

// SaveProducts writes each product, its price change and its outbox
// operation, all in one transaction (AGENTS.md §4 rule 3).
func (db *DB) SaveProducts(ctx context.Context, changes []catalog.Change) error {
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		for i := range changes {
			if err := saveProduct(ctx, q, &changes[i]); err != nil {
				return fmt.Errorf("save product %s: %w", changes[i].Product.ID, err)
			}
		}
		return nil
	})
}

func saveProduct(ctx context.Context, q *sqlitedb.Queries, c *catalog.Change) error {
	p := &c.Product
	aliases, err := json.Marshal(append([]string{}, p.Aliases...))
	if err != nil {
		return fmt.Errorf("encode aliases: %w", err)
	}
	n, err := q.UpsertProduct(ctx, sqlitedb.UpsertProductParams{
		ID: p.ID.String(), StoreID: p.StoreID.String(),
		Name: p.Name, NameMr: p.NameMr, Brand: p.Brand, Size: p.Size, Category: p.Category, Supplier: p.Supplier,
		Aliases:      string(aliases),
		SellingPaise: int64(p.Selling), MrpPaise: nullPaise(p.MRP), PurchasePaise: nullPaise(p.Purchase),
		Active:         boolInt(p.Active),
		PriceCheckedAt: formatTime(p.PriceCheckedAt),
		CreatedAt:      formatTime(p.CreatedAt),
		UpdatedAt:      formatTime(p.UpdatedAt),
		UpdatedBy:      p.UpdatedBy.String(),
	})
	if err != nil {
		return fmt.Errorf("upsert: %w", err)
	}
	if n != 1 {
		return ErrWrongStore
	}
	if pc := c.Price; pc != nil {
		if err := q.InsertPriceChange(ctx, sqlitedb.InsertPriceChangeParams{
			ID: pc.ID.String(), StoreID: pc.StoreID.String(), ProductID: pc.ProductID.String(),
			OldSellingPaise: nullPaise(pc.OldSelling), NewSellingPaise: int64(pc.NewSelling),
			OldMrpPaise: nullPaise(pc.OldMRP), NewMrpPaise: nullPaise(pc.NewMRP),
			Source: string(pc.Source), ChangedBy: pc.ChangedBy.String(), ChangedAt: formatTime(pc.ChangedAt),
		}); err != nil {
			return fmt.Errorf("insert price change: %w", err)
		}
	}
	payload, err := json.Marshal(sync.PayloadFromChange(c))
	if err != nil {
		return fmt.Errorf("encode payload: %w", err)
	}
	if err := q.InsertOutbox(ctx, sqlitedb.InsertOutboxParams{
		ID: c.Op.String(), Entity: string(sync.EntityProduct), EntityID: p.ID.String(),
		Op: string(sync.OpUpsert), Payload: string(payload), CreatedAt: formatTime(p.UpdatedAt),
	}); err != nil {
		return fmt.Errorf("insert outbox: %w", err)
	}
	return nil
}

// Products returns every product of a store.
func (db *DB) Products(ctx context.Context, store ids.StoreID) ([]catalog.Product, error) {
	rows, err := db.reader().ListProducts(ctx, store.String())
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	out := make([]catalog.Product, 0, len(rows))
	for i := range rows {
		p, err := productFromRow(&rows[i])
		if err != nil {
			return nil, fmt.Errorf("read product %s: %w", rows[i].ID, err)
		}
		out = append(out, p)
	}
	return out, nil
}

func productFromRow(r *sqlitedb.Product) (catalog.Product, error) {
	var (
		p    catalog.Product
		errs [8]error
	)
	p.ID, errs[0] = ids.Parse[ids.ProductID](r.ID)
	p.StoreID, errs[1] = ids.Parse[ids.StoreID](r.StoreID)
	p.UpdatedBy, errs[2] = ids.Parse[ids.PersonID](r.UpdatedBy)
	p.PriceCheckedAt, errs[3] = time.Parse(timeLayout, r.PriceCheckedAt)
	p.CreatedAt, errs[4] = time.Parse(timeLayout, r.CreatedAt)
	p.UpdatedAt, errs[5] = time.Parse(timeLayout, r.UpdatedAt)
	errs[6] = json.Unmarshal([]byte(r.Aliases), &p.Aliases)
	if r.SellingPaise <= 0 {
		errs[7] = money.ErrInvalid
	}
	if err := errors.Join(errs[:]...); err != nil {
		return catalog.Product{}, err
	}
	p.Name, p.NameMr, p.Brand, p.Size = r.Name, r.NameMr, r.Brand, r.Size
	p.Category, p.Supplier = r.Category, r.Supplier
	p.Selling = money.Paise(r.SellingPaise)
	p.MRP = money.Paise(r.MrpPaise.Int64)
	p.Purchase = money.Paise(r.PurchasePaise.Int64)
	p.Active = r.Active == 1
	return p, nil
}

// PriceHistory returns a product's latest price changes, newest first.
func (db *DB) PriceHistory(ctx context.Context, store ids.StoreID, id ids.ProductID) ([]catalog.PriceChange, error) {
	rows, err := db.reader().ListPriceChanges(ctx, sqlitedb.ListPriceChangesParams{
		StoreID: store.String(), ProductID: id.String(), Limit: HistoryLimit,
	})
	if err != nil {
		return nil, fmt.Errorf("list price changes: %w", err)
	}
	out := make([]catalog.PriceChange, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		var (
			pc   catalog.PriceChange
			errs [5]error
		)
		pc.ID, errs[0] = ids.Parse[ids.PriceChangeID](r.ID)
		pc.StoreID, errs[1] = ids.Parse[ids.StoreID](r.StoreID)
		pc.ProductID, errs[2] = ids.Parse[ids.ProductID](r.ProductID)
		pc.ChangedBy, errs[3] = ids.Parse[ids.PersonID](r.ChangedBy)
		pc.ChangedAt, errs[4] = time.Parse(timeLayout, r.ChangedAt)
		if err := errors.Join(errs[:]...); err != nil {
			return nil, fmt.Errorf("read price change %s: %w", r.ID, err)
		}
		pc.OldSelling, pc.NewSelling = money.Paise(r.OldSellingPaise.Int64), money.Paise(r.NewSellingPaise)
		pc.OldMRP, pc.NewMRP = money.Paise(r.OldMrpPaise.Int64), money.Paise(r.NewMrpPaise.Int64)
		pc.Source = catalog.Source(r.Source)
		if !pc.Source.Valid() {
			return nil, fmt.Errorf("read price change %s: %w", r.ID, catalog.ErrSourceInvalid)
		}
		out = append(out, pc)
	}
	return out, nil
}

// RecordLookup counts one lookup of a product on this laptop.
func (db *DB) RecordLookup(ctx context.Context, id ids.ProductID, at time.Time) error {
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		if err := q.RecordLookup(ctx, sqlitedb.RecordLookupParams{ProductID: id.String(), LastLookupAt: formatTime(at)}); err != nil {
			return fmt.Errorf("record lookup: %w", err)
		}
		return nil
	})
}

// Lookups returns how often each product of a store was looked up.
func (db *DB) Lookups(ctx context.Context, store ids.StoreID) (map[ids.ProductID]int64, error) {
	rows, err := db.reader().ListLookups(ctx, store.String())
	if err != nil {
		return nil, fmt.Errorf("list lookups: %w", err)
	}
	out := make(map[ids.ProductID]int64, len(rows))
	for _, r := range rows {
		id, err := ids.Parse[ids.ProductID](r.ProductID)
		if err != nil {
			return nil, fmt.Errorf("read lookup: %w", err)
		}
		out[id] = r.Lookups
	}
	return out, nil
}

// StaleDays is how old a price check may be before the price counts as
// stale (PRD F2, default 30).
func (db *DB) StaleDays(ctx context.Context) (int, error) {
	d, err := db.reader().GetStaleDays(ctx)
	if err != nil {
		return 0, fmt.Errorf("read stale days: %w", err)
	}
	return int(d), nil
}

// SetStaleDays changes the stale-price threshold; the table's CHECK keeps
// it within 1..365.
func (db *DB) SetStaleDays(ctx context.Context, days int) error {
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		if err := q.SetStaleDays(ctx, int64(days)); err != nil {
			return fmt.Errorf("set stale days: %w", err)
		}
		return nil
	})
}

// PriceChangesSince counts the store's price changes at or after since
// (the dashboard's "price changes, last 7 days").
func (db *DB) PriceChangesSince(ctx context.Context, store ids.StoreID, since time.Time) (int, error) {
	n, err := db.reader().CountPriceChangesSince(ctx, sqlitedb.CountPriceChangesSinceParams{
		StoreID: store.String(), ChangedAt: since.UTC().Format(timeLayout),
	})
	if err != nil {
		return 0, fmt.Errorf("count price changes: %w", err)
	}
	return int(n), nil
}

func nullPaise(p money.Paise) sql.NullInt64 {
	return sql.NullInt64{Int64: int64(p), Valid: p != 0}
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
