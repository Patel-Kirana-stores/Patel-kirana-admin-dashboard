package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite/sqlitedb"
)

// Identity is who this laptop is: its store and device, and the store's
// first owner.
type Identity struct {
	Store     ids.StoreID
	Device    ids.DeviceID
	Owner     ids.PersonID
	OwnerName string
}

// Names used when the first start creates the store.
const (
	FirstStoreName = "Patel Kirana Stores"
	FirstOwnerName = "Owner"
)

// Bootstrap returns this laptop's identity, creating the store, an owner
// and a device ID on the very first start, all in one transaction. Cloud
// registration (M3) and PIN setup (M2) build on these rows.
func (db *DB) Bootstrap(ctx context.Context, now time.Time) (Identity, error) {
	var id Identity
	err := db.inTx(ctx, func(q *sqlitedb.Queries) error {
		row, err := q.GetIdentity(ctx)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			id, err = createIdentity(ctx, q, now)
			return err
		case err != nil:
			return fmt.Errorf("read identity: %w", err)
		}
		return readIdentity(ctx, q, row, &id)
	})
	if err != nil {
		return Identity{}, fmt.Errorf("bootstrap: %w", err)
	}
	return id, nil
}

func createIdentity(ctx context.Context, q *sqlitedb.Queries, now time.Time) (Identity, error) {
	var (
		id   Identity
		errs [3]error
	)
	id.Store, errs[0] = ids.New[ids.StoreID]()
	id.Device, errs[1] = ids.New[ids.DeviceID]()
	id.Owner, errs[2] = ids.New[ids.PersonID]()
	if err := errors.Join(errs[:]...); err != nil {
		return Identity{}, err
	}
	id.OwnerName = FirstOwnerName
	at := formatTime(now)
	if err := q.InsertStore(ctx, sqlitedb.InsertStoreParams{ID: id.Store.String(), Name: FirstStoreName, CreatedAt: at, UpdatedAt: at}); err != nil {
		return Identity{}, fmt.Errorf("insert store: %w", err)
	}
	if err := q.InsertPerson(ctx, sqlitedb.InsertPersonParams{
		ID: id.Owner.String(), StoreID: id.Store.String(), Name: FirstOwnerName,
		Role: string(auth.RoleOwner), CreatedAt: at, UpdatedAt: at,
	}); err != nil {
		return Identity{}, fmt.Errorf("insert owner: %w", err)
	}
	if err := q.InsertIdentity(ctx, sqlitedb.InsertIdentityParams{StoreID: id.Store.String(), DeviceID: id.Device.String(), CreatedAt: at}); err != nil {
		return Identity{}, fmt.Errorf("insert identity: %w", err)
	}
	return id, nil
}

func readIdentity(ctx context.Context, q *sqlitedb.Queries, row sqlitedb.GetIdentityRow, id *Identity) error {
	var err error
	if id.Store, err = ids.Parse[ids.StoreID](row.StoreID); err != nil {
		return fmt.Errorf("read store id: %w", err)
	}
	if id.Device, err = ids.Parse[ids.DeviceID](row.DeviceID); err != nil {
		return fmt.Errorf("read device id: %w", err)
	}
	owner, err := q.FirstOwner(ctx, row.StoreID)
	if err != nil {
		return fmt.Errorf("read owner: %w", err)
	}
	if id.Owner, err = ids.Parse[ids.PersonID](owner.ID); err != nil {
		return fmt.Errorf("read owner id: %w", err)
	}
	id.OwnerName = owner.Name
	return nil
}

// PeopleNames maps every person of a store to their name, for showing who
// made a change.
func (db *DB) PeopleNames(ctx context.Context, store ids.StoreID) (map[ids.PersonID]string, error) {
	rows, err := db.reader().ListPeople(ctx, store.String())
	if err != nil {
		return nil, fmt.Errorf("list people: %w", err)
	}
	out := make(map[ids.PersonID]string, len(rows))
	for _, r := range rows {
		id, err := ids.Parse[ids.PersonID](r.ID)
		if err != nil {
			return nil, fmt.Errorf("read person: %w", err)
		}
		out[id] = r.Name
	}
	return out, nil
}
