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
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite/sqlitedb"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// SaveCategories writes each category and its outbox operation, all in one
// transaction.
func (db *DB) SaveCategories(ctx context.Context, changes []catalog.CategoryChange) error {
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		for i := range changes {
			if err := saveCategory(ctx, q, &changes[i]); err != nil {
				return fmt.Errorf("save category %s: %w", changes[i].Category.ID, err)
			}
		}
		return nil
	})
}

func saveCategory(ctx context.Context, q *sqlitedb.Queries, ch *catalog.CategoryChange) error {
	c := &ch.Category
	n, err := q.UpsertCategory(ctx, sqlitedb.UpsertCategoryParams{
		ID: c.ID.String(), StoreID: c.StoreID.String(),
		ParentID: sql.NullString{String: c.Parent.String(), Valid: !c.Parent.IsZero()},
		Name:     c.Name, NameMr: c.NameMr, Active: boolInt(c.Active),
		CreatedAt: formatTime(c.CreatedAt), UpdatedAt: formatTime(c.UpdatedAt),
		UpdatedBy: c.UpdatedBy.String(),
	})
	if err != nil {
		return fmt.Errorf("upsert: %w", err)
	}
	if n != 1 {
		return ErrWrongStore
	}
	payload, err := json.Marshal(sync.PayloadFromCategory(ch))
	if err != nil {
		return fmt.Errorf("encode payload: %w", err)
	}
	if err := q.InsertOutbox(ctx, sqlitedb.InsertOutboxParams{
		ID: ch.Op.String(), Entity: string(sync.EntityCategory), EntityID: c.ID.String(),
		Op: string(sync.OpUpsert), Payload: string(payload), CreatedAt: formatTime(c.UpdatedAt),
	}); err != nil {
		return fmt.Errorf("insert outbox: %w", err)
	}
	return nil
}

// Categories returns every category of a store, deleted ones included.
func (db *DB) Categories(ctx context.Context, store ids.StoreID) ([]catalog.Category, error) {
	rows, err := db.reader().ListCategories(ctx, store.String())
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	out := make([]catalog.Category, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		var (
			c    catalog.Category
			errs [6]error
		)
		c.ID, errs[0] = ids.Parse[ids.CategoryID](r.ID)
		c.StoreID, errs[1] = ids.Parse[ids.StoreID](r.StoreID)
		c.UpdatedBy, errs[2] = ids.Parse[ids.PersonID](r.UpdatedBy)
		c.CreatedAt, errs[3] = time.Parse(timeLayout, r.CreatedAt)
		c.UpdatedAt, errs[4] = time.Parse(timeLayout, r.UpdatedAt)
		if r.ParentID.Valid {
			c.Parent, errs[5] = ids.Parse[ids.CategoryID](r.ParentID.String)
		}
		if err := errors.Join(errs[:]...); err != nil {
			return nil, fmt.Errorf("read category %s: %w", r.ID, err)
		}
		c.Name, c.NameMr, c.Active = r.Name, r.NameMr, r.Active == 1
		out = append(out, c)
	}
	return out, nil
}
