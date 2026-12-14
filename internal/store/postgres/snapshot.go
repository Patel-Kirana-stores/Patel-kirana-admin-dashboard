package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// ErrNoCloudCopy means the database has no shop in it to restore.
var ErrNoCloudCopy = errors.New("postgres: no shop in this cloud database")

// CloudShop is one store in the cloud, as the restore screen lists it.
type CloudShop struct {
	ID        ids.StoreID
	Name      string
	Customers int64
	Entries   int64
	LastEntry time.Time // zero when the khata is empty
}

// Reader reads shops from a cloud database without changing it: the
// restore side of the cloud copy.
type Reader struct{}

// ListShops is the package's ListShops.
func (Reader) ListShops(ctx context.Context, url string) ([]CloudShop, error) {
	return ListShops(ctx, url)
}

// ReadSnapshot is the package's ReadSnapshot.
func (Reader) ReadSnapshot(ctx context.Context, url string, store ids.StoreID) (sync.Snapshot, error) {
	return ReadSnapshot(ctx, url, store)
}

// connect opens a short-lived pool that only reads: no schema changes and
// no laptop registration, unlike Open.
func connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, ErrBadURL
	}
	cfg.MaxConns = 1
	cfg.ConnConfig.ConnectTimeout = 10 * time.Second
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "60000"
	cfg.ConnConfig.RuntimeParams["application_name"] = "patel-kirana-stores restore"
	cfg.ConnConfig.RuntimeParams["TimeZone"] = "UTC"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("reach database: %w", err)
	}
	return pool, nil
}

// ListShops returns every store in the cloud database, newest activity first.
func ListShops(ctx context.Context, url string) ([]CloudShop, error) {
	pool, err := connect(ctx, url)
	if err != nil {
		return nil, err
	}
	defer pool.Close()
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT to_regclass('pks.stores') IS NOT NULL`).Scan(&exists); err != nil {
		return nil, fmt.Errorf("look for the shop tables: %w", err)
	}
	if !exists {
		return nil, ErrNoCloudCopy
	}
	rows, err := pool.Query(ctx, `
		SELECT s.id::text, s.name,
		       (SELECT count(*) FROM pks.customers c WHERE c.store_id = s.id),
		       (SELECT count(*) FROM pks.ledger_entries e WHERE e.store_id = s.id),
		       (SELECT max(e.received_at) FROM pks.ledger_entries e WHERE e.store_id = s.id)
		FROM pks.stores s
		ORDER BY 5 DESC NULLS LAST, s.created_at`)
	if err != nil {
		return nil, fmt.Errorf("list shops: %w", err)
	}
	defer rows.Close()
	var out []CloudShop
	for rows.Next() {
		var (
			s    CloudShop
			id   string
			last *time.Time
		)
		if err := rows.Scan(&id, &s.Name, &s.Customers, &s.Entries, &last); err != nil {
			return nil, fmt.Errorf("read shop: %w", err)
		}
		if s.ID, err = ids.Parse[ids.StoreID](id); err != nil {
			return nil, fmt.Errorf("read shop id: %w", err)
		}
		if last != nil {
			s.LastEntry = last.UTC()
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list shops: %w", err)
	}
	if len(out) == 0 {
		return nil, ErrNoCloudCopy
	}
	return out, nil
}

// ReadSnapshot reads everything the cloud holds for store, in one
// read-only transaction so the copy is consistent even while another
// laptop uploads.
func ReadSnapshot(ctx context.Context, url string, store ids.StoreID) (sync.Snapshot, error) {
	pool, err := connect(ctx, url)
	if err != nil {
		return sync.Snapshot{}, err
	}
	defer pool.Close()
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return sync.Snapshot{}, fmt.Errorf("begin read: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // read-only: nothing to undo
	snap := sync.Snapshot{}
	var created time.Time
	err = tx.QueryRow(ctx, `SELECT name, created_at FROM pks.stores WHERE id = $1`, store.String()).Scan(&snap.Store.Name, &created)
	if errors.Is(err, pgx.ErrNoRows) {
		return sync.Snapshot{}, ErrNoCloudCopy
	}
	if err != nil {
		return sync.Snapshot{}, fmt.Errorf("read shop: %w", err)
	}
	snap.Store.ID, snap.Store.CreatedAt = store, stamp(created)
	readers := []func(context.Context, pgx.Tx, *sync.Snapshot) error{
		readPeople, readCustomers, readCategories, readProducts, readPriceChanges, readEntries,
	}
	for _, read := range readers {
		if err := read(ctx, tx, &snap); err != nil {
			return sync.Snapshot{}, err
		}
	}
	return snap, nil
}

func stamp(t time.Time) string { return t.UTC().Format(sync.TimeLayout) }

// scanAll runs query for the snapshot's store and hands each row to scan.
func scanAll(ctx context.Context, tx pgx.Tx, what, query string, store ids.StoreID, scan func(pgx.Rows) error) error {
	rows, err := tx.Query(ctx, query, store.String())
	if err != nil {
		return fmt.Errorf("read %s: %w", what, err)
	}
	defer rows.Close()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return fmt.Errorf("read %s: %w", what, err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read %s: %w", what, err)
	}
	return nil
}

func readPeople(ctx context.Context, tx pgx.Tx, s *sync.Snapshot) error {
	return scanAll(ctx, tx, "people", `
		SELECT id::text, name, role, active, created_at, updated_at, device_id::text
		FROM pks.people WHERE store_id = $1 ORDER BY created_at, id`, s.Store.ID,
		func(r pgx.Rows) error {
			var (
				p          sync.PersonPayload
				id, device string
				role       string
				c, u       time.Time
			)
			if err := r.Scan(&id, &p.Name, &role, &p.Active, &c, &u, &device); err != nil {
				return err
			}
			p.StoreID, p.Role, p.CreatedAt, p.UpdatedAt = s.Store.ID, auth.Role(role), stamp(c), stamp(u)
			if err := errors.Join(into(&p.ID, id), into(&p.DeviceID, device)); err != nil {
				return err
			}
			s.People = append(s.People, p)
			return nil
		})
}

func readCustomers(ctx context.Context, tx pgx.Tx, s *sync.Snapshot) error {
	return scanAll(ctx, tx, "customers", `
		SELECT id::text, name, phone, note, credit_limit_paise, active, created_at, updated_at,
		       updated_by::text, device_id::text
		FROM pks.customers WHERE store_id = $1 ORDER BY created_at, id`, s.Store.ID,
		func(r pgx.Rows) error {
			var (
				c                  sync.CustomerPayload
				id, by, device     string
				limit              *int64
				created, updatedAt time.Time
			)
			if err := r.Scan(&id, &c.Name, &c.Phone, &c.Note, &limit, &c.Active, &created, &updatedAt, &by, &device); err != nil {
				return err
			}
			c.StoreID, c.CreditLimitPaise = s.Store.ID, paise(limit)
			c.CreatedAt, c.UpdatedAt = stamp(created), stamp(updatedAt)
			if err := errors.Join(into(&c.ID, id), into(&c.UpdatedBy, by), into(&c.DeviceID, device)); err != nil {
				return err
			}
			s.Customers = append(s.Customers, c)
			return nil
		})
}

func readCategories(ctx context.Context, tx pgx.Tx, s *sync.Snapshot) error {
	// Parents first: the laptop's parent_id is a foreign key.
	return scanAll(ctx, tx, "categories", `
		SELECT id::text, parent_id::text, name, name_mr, active, created_at, updated_at,
		       updated_by::text, device_id::text
		FROM pks.categories WHERE store_id = $1 ORDER BY parent_id IS NOT NULL, created_at, id`, s.Store.ID,
		func(r pgx.Rows) error {
			var (
				c                  sync.CategoryPayload
				id, by, device     string
				parent             *string
				created, updatedAt time.Time
			)
			if err := r.Scan(&id, &parent, &c.Name, &c.NameMr, &c.Active, &created, &updatedAt, &by, &device); err != nil {
				return err
			}
			c.StoreID, c.CreatedAt, c.UpdatedAt = s.Store.ID, stamp(created), stamp(updatedAt)
			if err := errors.Join(into(&c.ID, id), into(&c.UpdatedBy, by), into(&c.DeviceID, device)); err != nil {
				return err
			}
			if parent != nil {
				p, err := ids.Parse[ids.CategoryID](*parent)
				if err != nil {
					return err
				}
				c.ParentID = &p
			}
			s.Categories = append(s.Categories, c)
			return nil
		})
}

func readProducts(ctx context.Context, tx pgx.Tx, s *sync.Snapshot) error {
	return scanAll(ctx, tx, "products", `
		SELECT id::text, name, name_mr, brand, size, category, supplier, aliases,
		       selling_paise, mrp_paise, purchase_paise, active, price_checked_at,
		       created_at, updated_at, updated_by::text, device_id::text
		FROM pks.products WHERE store_id = $1 ORDER BY created_at, id`, s.Store.ID,
		func(r pgx.Rows) error {
			var (
				p                       sync.ProductPayload
				id, by, device          string
				mrp, purchase           *int64
				checked, created, updAt time.Time
				selling                 int64
			)
			if err := r.Scan(&id, &p.Name, &p.NameMr, &p.Brand, &p.Size, &p.Category, &p.Supplier, &p.Aliases,
				&selling, &mrp, &purchase, &p.Active, &checked, &created, &updAt, &by, &device); err != nil {
				return err
			}
			p.StoreID, p.SellingPaise, p.MRPPaise, p.PurchasePaise = s.Store.ID, money.Paise(selling), paise(mrp), paise(purchase)
			p.PriceCheckedAt, p.CreatedAt, p.UpdatedAt = stamp(checked), stamp(created), stamp(updAt)
			if p.Aliases == nil {
				p.Aliases = []string{}
			}
			if err := errors.Join(into(&p.ID, id), into(&p.UpdatedBy, by), into(&p.DeviceID, device)); err != nil {
				return err
			}
			s.Products = append(s.Products, p)
			return nil
		})
}

func readPriceChanges(ctx context.Context, tx pgx.Tx, s *sync.Snapshot) error {
	return scanAll(ctx, tx, "price history", `
		SELECT id::text, product_id::text, old_selling_paise, new_selling_paise, old_mrp_paise,
		       new_mrp_paise, source, changed_by::text, changed_at
		FROM pks.price_changes WHERE store_id = $1 ORDER BY changed_at, id`, s.Store.ID,
		func(r pgx.Rows) error {
			var (
				pc                      sync.PriceChangeRow
				id, product, by, source string
				oldSell, oldMRP, newMRP *int64
				newSell                 int64
				changed                 time.Time
			)
			if err := r.Scan(&id, &product, &oldSell, &newSell, &oldMRP, &newMRP, &source, &by, &changed); err != nil {
				return err
			}
			pc.OldSellingPaise, pc.NewSellingPaise, pc.OldMRPPaise, pc.NewMRPPaise = paise(oldSell), money.Paise(newSell), paise(oldMRP), paise(newMRP)
			pc.Source, pc.ChangedAt = catalog.Source(source), stamp(changed)
			if err := errors.Join(into(&pc.ID, id), into(&pc.ProductID, product), into(&pc.ChangedBy, by)); err != nil {
				return err
			}
			s.PriceChanges = append(s.PriceChanges, pc)
			return nil
		})
}

func readEntries(ctx context.Context, tx pgx.Tx, s *sync.Snapshot) error {
	return scanAll(ctx, tx, "khata", `
		SELECT id::text, customer_id::text, kind, payment_method, direction, amount_paise,
		       reverses_entry_id::text, note, created_at, created_by::text, device_id::text, seq, received_at
		FROM pks.ledger_entries WHERE store_id = $1 ORDER BY seq`, s.Store.ID,
		func(r pgx.Rows) error {
			var (
				e                        sync.EntryRow
				id, customer, by, device string
				kind, method             string
				reverses                 *string
				direction                int16
				amount                   int64
				created, received        time.Time
			)
			if err := r.Scan(&id, &customer, &kind, &method, &direction, &amount, &reverses, &e.Note,
				&created, &by, &device, &e.Seq, &received); err != nil {
				return err
			}
			e.StoreID, e.Kind, e.PaymentMethod = s.Store.ID, ledger.Kind(kind), ledger.Method(method)
			e.Direction, e.AmountPaise = int8(direction), money.Paise(amount) //nolint:gosec // the cloud's CHECK keeps direction at ±1
			e.CreatedAt, e.ReceivedAt = stamp(created), stamp(received)
			if err := errors.Join(into(&e.ID, id), into(&e.CustomerID, customer), into(&e.CreatedBy, by), into(&e.DeviceID, device)); err != nil {
				return err
			}
			if reverses != nil {
				t, err := ids.Parse[ids.EntryID](*reverses)
				if err != nil {
					return err
				}
				e.ReversesEntryID = &t
			}
			s.Entries = append(s.Entries, e)
			return nil
		})
}

// into parses an ID read as text from the cloud.
func into[T ~[16]byte](dst *T, s string) error {
	v, err := ids.Parse[T](s)
	*dst = v
	return err
}

func paise(p *int64) *money.Paise {
	if p == nil {
		return nil
	}
	v := money.Paise(*p)
	return &v
}
