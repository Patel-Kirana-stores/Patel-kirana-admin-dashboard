package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite/sqlitedb"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// Customers returns every customer of a store, active or not.
func (db *DB) Customers(ctx context.Context, store ids.StoreID) ([]customers.Customer, error) {
	rows, err := db.reader().ListCustomers(ctx, store.String())
	if err != nil {
		return nil, fmt.Errorf("list customers: %w", err)
	}
	out := make([]customers.Customer, 0, len(rows))
	for i := range rows {
		c, err := customerFromRow(store, &rows[i])
		if err != nil {
			return nil, fmt.Errorf("read customer %s: %w", rows[i].ID, err)
		}
		out = append(out, c)
	}
	return out, nil
}

func customerFromRow(store ids.StoreID, r *sqlitedb.ListCustomersRow) (customers.Customer, error) {
	id, err := ids.Parse[ids.CustomerID](r.ID)
	if err != nil {
		return customers.Customer{}, err
	}
	created, err := time.Parse(timeLayout, r.CreatedAt)
	if err != nil {
		return customers.Customer{}, err
	}
	updated, err := time.Parse(timeLayout, r.UpdatedAt)
	if err != nil {
		return customers.Customer{}, err
	}
	return customers.Customer{
		ID: id, StoreID: store, Name: r.Name, Phone: r.Phone, Note: r.Note,
		CreditLimit: money.Paise(r.CreditLimitPaise.Int64), Active: r.Active == 1,
		CreatedAt: created, UpdatedAt: updated,
	}, nil
}

// SaveCustomer inserts or updates a customer and its outbox operation in
// one transaction.
func (db *DB) SaveCustomer(ctx context.Context, ch customers.Change) error {
	c := &ch.Customer
	payload, err := json.Marshal(sync.PayloadFromCustomer(&ch))
	if err != nil {
		return fmt.Errorf("encode customer %s: %w", c.ID, err)
	}
	var limit sql.NullInt64
	if c.CreditLimit > 0 {
		limit = sql.NullInt64{Int64: int64(c.CreditLimit), Valid: true}
	}
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		if err := q.UpsertCustomer(ctx, sqlitedb.UpsertCustomerParams{
			ID: c.ID.String(), StoreID: c.StoreID.String(), Name: c.Name, Phone: c.Phone, Note: c.Note,
			CreditLimitPaise: limit, Active: boolInt(c.Active),
			CreatedAt: formatTime(c.CreatedAt), UpdatedAt: formatTime(c.UpdatedAt),
		}); err != nil {
			return fmt.Errorf("upsert customer %s: %w", c.ID, err)
		}
		if err := q.InsertOutbox(ctx, sqlitedb.InsertOutboxParams{
			ID: ch.Op.String(), Entity: string(sync.EntityCustomer), EntityID: c.ID.String(),
			Op: string(sync.OpUpsert), Payload: string(payload), CreatedAt: formatTime(c.UpdatedAt),
		}); err != nil {
			return fmt.Errorf("insert outbox: %w", err)
		}
		return nil
	})
}

// Flows returns every entry's effect on its customer's balance, in append
// order per customer, for rebuilding the balances at startup.
func (db *DB) Flows(ctx context.Context, store ids.StoreID) ([]customers.Flow, error) {
	rows, err := db.reader().ListFlows(ctx, store.String())
	if err != nil {
		return nil, fmt.Errorf("list flows: %w", err)
	}
	out := make([]customers.Flow, len(rows))
	for i := range rows {
		id, err := ids.Parse[ids.CustomerID](rows[i].CustomerID)
		if err != nil {
			return nil, fmt.Errorf("read flow: %w", err)
		}
		at, err := time.Parse(timeLayout, rows[i].CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("read flow time: %w", err)
		}
		out[i] = customers.Flow{Customer: id, Kind: ledger.Kind(rows[i].Kind), Signed: money.Paise(rows[i].Signed), At: at}
	}
	return out, nil
}

// DayTotals sums udhaar and received entries made in [from, to) that were
// not reversed.
func (db *DB) DayTotals(ctx context.Context, store ids.StoreID, from, to time.Time) (customers.DayTotals, error) {
	rows, err := db.reader().DayTotals(ctx, sqlitedb.DayTotalsParams{
		StoreID: store.String(), CreatedAt: formatTime(from), CreatedAt_2: formatTime(to),
	})
	if err != nil {
		return customers.DayTotals{}, fmt.Errorf("day totals: %w", err)
	}
	var t customers.DayTotals
	for _, r := range rows {
		switch ledger.Kind(r.Kind) {
		case ledger.KindUdhaar:
			t.Given, t.GivenEntries = money.Paise(r.Total), int(r.Entries)
		case ledger.KindReceived: // one row per method
			t.Received += money.Paise(r.Total)
			t.ReceivedEntries += int(r.Entries)
			switch ledger.Method(r.PaymentMethod) {
			case ledger.MethodCash:
				t.ReceivedCash = money.Paise(r.Total)
			case ledger.MethodUPI:
				t.ReceivedUPI = money.Paise(r.Total)
			}
		}
	}
	return t, nil
}
