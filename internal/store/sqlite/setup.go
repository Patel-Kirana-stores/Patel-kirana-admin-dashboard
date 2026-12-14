package sqlite

import (
	"context"
	"fmt"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite/sqlitedb"
)

// CreateStore records the store this laptop belongs to.
func (db *DB) CreateStore(ctx context.Context, id ids.StoreID, name string, at time.Time) error {
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		if err := q.InsertStore(ctx, sqlitedb.InsertStoreParams{
			ID: id.String(), Name: name, CreatedAt: formatTime(at), UpdatedAt: formatTime(at),
		}); err != nil {
			return fmt.Errorf("insert store: %w", err)
		}
		return nil
	})
}

// CreatePerson records someone who can unlock the app. pinHash may be nil
// until a PIN is set (M2).
func (db *DB) CreatePerson(ctx context.Context, store ids.StoreID, id ids.PersonID, name string, role auth.Role, pinHash []byte, at time.Time) error {
	if !role.Valid() {
		return fmt.Errorf("create person: %w", auth.ErrForbidden)
	}
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		if err := q.InsertPerson(ctx, sqlitedb.InsertPersonParams{
			ID: id.String(), StoreID: store.String(), Name: name, Role: string(role),
			PinHash: pinHash, CreatedAt: formatTime(at), UpdatedAt: formatTime(at),
		}); err != nil {
			return fmt.Errorf("insert person: %w", err)
		}
		return nil
	})
}

// CreateCustomer records a khata customer. Full customer management,
// including its outbox row, arrives with M2.
func (db *DB) CreateCustomer(ctx context.Context, store ids.StoreID, id ids.CustomerID, name, phone, note string, at time.Time) error {
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		if err := q.InsertCustomer(ctx, sqlitedb.InsertCustomerParams{
			ID: id.String(), StoreID: store.String(), Name: name, Phone: phone, Note: note,
			CreatedAt: formatTime(at), UpdatedAt: formatTime(at),
		}); err != nil {
			return fmt.Errorf("insert customer: %w", err)
		}
		return nil
	})
}
