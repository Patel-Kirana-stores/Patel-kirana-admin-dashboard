package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite/sqlitedb"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// ErrNotEmpty means the database already holds a shop, so a restore would
// mix two of them.
var ErrNotEmpty = errors.New("sqlite: this database already holds a shop")

// Totals counts what a database holds, to compare a restore with the
// cloud copy it came from.
func (db *DB) Totals(ctx context.Context) (sync.Totals, error) {
	c, err := db.reader().ShopCounts(ctx)
	if err != nil {
		return sync.Totals{}, fmt.Errorf("count shop: %w", err)
	}
	return totalsOf(c), nil
}

func totalsOf(c sqlitedb.ShopCountsRow) sync.Totals {
	return sync.Totals{
		People: int(c.People), Customers: int(c.Customers), Categories: int(c.Categories),
		Products: int(c.Products), PriceChanges: int(c.PriceChanges), Entries: int(c.Entries),
		Balance: money.Paise(c.Balance), LastSeq: c.LastPulledSeq,
	}
}

// Fresh reports whether this database holds no shop work yet: no login,
// customers, products, khata or pending uploads. Only then may a restore
// replace it.
func (db *DB) Fresh(ctx context.Context) (bool, error) {
	c, err := db.reader().ShopCounts(ctx)
	if err != nil {
		return false, fmt.Errorf("count shop: %w", err)
	}
	return c.Logins == 0 && c.Customers == 0 && c.Products == 0 && c.Categories == 0 &&
		c.Entries == 0 && c.Outbox == 0, nil
}

// Restore writes a checked cloud snapshot into this new, empty database in
// one transaction, as the laptop device. Nothing goes to the outbox: every
// row is already in the cloud, and each ledger entry is marked as saved
// there with its cloud seq.
func (db *DB) Restore(ctx context.Context, s *sync.Snapshot, device ids.DeviceID, now time.Time) error {
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		c, err := q.ShopCounts(ctx)
		if err != nil {
			return fmt.Errorf("count shop: %w", err)
		}
		if c.Identities != 0 || c.People != 0 {
			return ErrNotEmpty
		}
		if err := restoreStore(ctx, q, s, device, now); err != nil {
			return err
		}
		steps := []func(context.Context, *sqlitedb.Queries, *sync.Snapshot) error{
			restoreCustomers, restoreCategories, restoreProducts, restoreEntries,
		}
		for _, step := range steps {
			if err := step(ctx, q, s); err != nil {
				return err
			}
		}
		if err := q.SetPulledSeq(ctx, s.Totals().LastSeq); err != nil {
			return fmt.Errorf("save cloud position: %w", err)
		}
		return nil
	})
}

func restoreStore(ctx context.Context, q *sqlitedb.Queries, s *sync.Snapshot, device ids.DeviceID, now time.Time) error {
	store := s.Store.ID.String()
	if err := q.InsertStore(ctx, sqlitedb.InsertStoreParams{ID: store, Name: s.Store.Name, CreatedAt: s.Store.CreatedAt, UpdatedAt: s.Store.CreatedAt}); err != nil {
		return fmt.Errorf("insert store: %w", err)
	}
	for _, p := range s.People {
		if err := q.InsertPerson(ctx, sqlitedb.InsertPersonParams{
			ID: p.ID.String(), StoreID: store, Name: p.Name, Role: string(p.Role), CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
		}); err != nil {
			return fmt.Errorf("insert person %s: %w", p.ID, err)
		}
		if !p.Active {
			if err := q.UpdatePerson(ctx, sqlitedb.UpdatePersonParams{
				Name: p.Name, Role: string(p.Role), Active: 0, UpdatedAt: p.UpdatedAt, ID: p.ID.String(), StoreID: store,
			}); err != nil {
				return fmt.Errorf("mark person %s inactive: %w", p.ID, err)
			}
		}
	}
	if err := q.InsertIdentity(ctx, sqlitedb.InsertIdentityParams{StoreID: store, DeviceID: device.String(), CreatedAt: formatTime(now)}); err != nil {
		return fmt.Errorf("insert identity: %w", err)
	}
	return nil
}

func restoreCustomers(ctx context.Context, q *sqlitedb.Queries, s *sync.Snapshot) error {
	for _, c := range s.Customers {
		if err := q.UpsertCustomer(ctx, sqlitedb.UpsertCustomerParams{
			ID: c.ID.String(), StoreID: c.StoreID.String(), Name: c.Name, Phone: c.Phone, Note: c.Note,
			CreditLimitPaise: nullPaisePtr(c.CreditLimitPaise), Active: boolInt(c.Active),
			CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
		}); err != nil {
			return fmt.Errorf("insert customer %s: %w", c.ID, err)
		}
	}
	return nil
}

func restoreCategories(ctx context.Context, q *sqlitedb.Queries, s *sync.Snapshot) error {
	for _, c := range s.Categories {
		var parent sql.NullString
		if c.ParentID != nil {
			parent = sql.NullString{String: c.ParentID.String(), Valid: true}
		}
		if _, err := q.UpsertCategory(ctx, sqlitedb.UpsertCategoryParams{
			ID: c.ID.String(), StoreID: c.StoreID.String(), ParentID: parent, Name: c.Name, NameMr: c.NameMr,
			Active: boolInt(c.Active), CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt, UpdatedBy: c.UpdatedBy.String(),
		}); err != nil {
			return fmt.Errorf("insert category %s: %w", c.ID, err)
		}
	}
	return nil
}

func restoreProducts(ctx context.Context, q *sqlitedb.Queries, s *sync.Snapshot) error {
	for _, p := range s.Products {
		aliases, err := json.Marshal(p.Aliases)
		if err != nil {
			return fmt.Errorf("encode aliases: %w", err)
		}
		if _, err := q.UpsertProduct(ctx, sqlitedb.UpsertProductParams{
			ID: p.ID.String(), StoreID: p.StoreID.String(), Name: p.Name, Brand: p.Brand, Size: p.Size,
			Category: p.Category, Supplier: p.Supplier, Aliases: string(aliases),
			SellingPaise: int64(p.SellingPaise), MrpPaise: nullPaisePtr(p.MRPPaise), PurchasePaise: nullPaisePtr(p.PurchasePaise),
			Active: boolInt(p.Active), PriceCheckedAt: p.PriceCheckedAt, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
			UpdatedBy: p.UpdatedBy.String(), NameMr: p.NameMr,
		}); err != nil {
			return fmt.Errorf("insert product %s: %w", p.ID, err)
		}
	}
	store := s.Store.ID.String()
	for _, pc := range s.PriceChanges {
		if err := q.InsertPriceChange(ctx, sqlitedb.InsertPriceChangeParams{
			ID: pc.ID.String(), StoreID: store, ProductID: pc.ProductID.String(),
			OldSellingPaise: nullPaisePtr(pc.OldSellingPaise), NewSellingPaise: int64(pc.NewSellingPaise),
			OldMrpPaise: nullPaisePtr(pc.OldMRPPaise), NewMrpPaise: nullPaisePtr(pc.NewMRPPaise),
			Source: string(pc.Source), ChangedBy: pc.ChangedBy.String(), ChangedAt: pc.ChangedAt,
		}); err != nil {
			return fmt.Errorf("insert price change %s: %w", pc.ID, err)
		}
	}
	return nil
}

func restoreEntries(ctx context.Context, q *sqlitedb.Queries, s *sync.Snapshot) error {
	for i := range s.Entries {
		e := &s.Entries[i]
		var reverses sql.NullString
		if e.ReversesEntryID != nil {
			reverses = sql.NullString{String: e.ReversesEntryID.String(), Valid: true}
		}
		if err := q.InsertLedgerEntry(ctx, sqlitedb.InsertLedgerEntryParams{
			ID: e.ID.String(), StoreID: e.StoreID.String(), CustomerID: e.CustomerID.String(), Kind: string(e.Kind),
			Direction: int64(e.Direction), AmountPaise: int64(e.AmountPaise), ReversesEntryID: reverses, Note: e.Note,
			CreatedAt: e.CreatedAt, CreatedBy: e.CreatedBy.String(), DeviceID: e.DeviceID.String(), PaymentMethod: string(e.PaymentMethod),
		}); err != nil {
			return fmt.Errorf("insert entry %s: %w", e.ID, err)
		}
		if err := q.InsertLedgerEntrySync(ctx, sqlitedb.InsertLedgerEntrySyncParams{EntryID: e.ID.String(), Seq: e.Seq, ReceivedAt: e.ReceivedAt}); err != nil {
			return fmt.Errorf("mark entry %s saved: %w", e.ID, err)
		}
	}
	return nil
}

func nullPaisePtr(p *money.Paise) sql.NullInt64 {
	if p == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*p), Valid: true}
}
