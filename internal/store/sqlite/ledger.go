package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite/sqlitedb"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// timeLayout matches sync.TimeLayout so local and wire times are identical.
const timeLayout = sync.TimeLayout

func formatTime(t time.Time) string { return t.UTC().Format(timeLayout) }

// StoredEntry is a ledger entry as read back, with its sync state.
type StoredEntry = ledger.Record

// AppendEntry saves a validated entry and its outbox operation in one
// transaction (AGENTS.md §4 rule 3): either both exist or neither does.
func (db *DB) AppendEntry(ctx context.Context, e ledger.Entry, op ids.OpID) error {
	return db.AppendEntryAudited(ctx, e, op, nil)
}

// AppendEntryAudited is AppendEntry with an audit row (a reversal or an
// undo) written in the same transaction.
func (db *DB) AppendEntryAudited(ctx context.Context, e ledger.Entry, op ids.OpID, audit *auth.AuditEvent) error {
	payload, err := json.Marshal(sync.PayloadFromEntry(e))
	if err != nil {
		return fmt.Errorf("encode entry %s: %w", e.ID, err)
	}
	var reverses sql.NullString
	if !e.ReversesEntryID.IsZero() {
		reverses = sql.NullString{String: e.ReversesEntryID.String(), Valid: true}
	}
	err = db.inTx(ctx, func(q *sqlitedb.Queries) error {
		if err := q.InsertLedgerEntry(ctx, sqlitedb.InsertLedgerEntryParams{
			ID:              e.ID.String(),
			StoreID:         e.StoreID.String(),
			CustomerID:      e.CustomerID.String(),
			Kind:            string(e.Kind),
			Direction:       int64(e.Direction),
			AmountPaise:     int64(e.Amount),
			ReversesEntryID: reverses,
			Note:            e.Note,
			CreatedAt:       formatTime(e.CreatedAt),
			CreatedBy:       e.CreatedBy.String(),
			DeviceID:        e.DeviceID.String(),
			PaymentMethod:   string(e.Method),
		}); err != nil {
			return fmt.Errorf("insert entry: %w", err)
		}
		if err := q.InsertOutbox(ctx, sqlitedb.InsertOutboxParams{
			ID:        op.String(),
			Entity:    string(sync.EntityLedgerEntry),
			EntityID:  e.ID.String(),
			Op:        string(sync.OpInsert),
			Payload:   string(payload),
			CreatedAt: formatTime(e.CreatedAt),
		}); err != nil {
			return fmt.Errorf("insert outbox: %w", err)
		}
		if audit != nil {
			return insertAudit(ctx, q, audit)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("append entry %s: %w", e.ID, err)
	}
	return nil
}

// Entries returns a customer's entries in the order they were appended.
func (db *DB) Entries(ctx context.Context, store ids.StoreID, customer ids.CustomerID) ([]StoredEntry, error) {
	rows, err := db.reader().ListLedgerEntries(ctx, sqlitedb.ListLedgerEntriesParams{
		StoreID:    store.String(),
		CustomerID: customer.String(),
	})
	if err != nil {
		return nil, fmt.Errorf("list entries for customer %s: %w", customer, err)
	}
	out := make([]StoredEntry, 0, len(rows))
	for i := range rows {
		e, err := entryFromRow(&rows[i])
		if err != nil {
			return nil, fmt.Errorf("read entry %s: %w", rows[i].ID, err)
		}
		out = append(out, ledger.Record{Entry: e, InCloud: rows[i].SyncedSeq.Valid})
	}
	return out, nil
}

// Balance sums a customer's entries in SQL: Σ direction × amount.
func (db *DB) Balance(ctx context.Context, store ids.StoreID, customer ids.CustomerID) (money.Paise, error) {
	b, err := db.reader().CustomerBalance(ctx, sqlitedb.CustomerBalanceParams{
		StoreID:    store.String(),
		CustomerID: customer.String(),
	})
	if err != nil {
		return 0, fmt.Errorf("balance for customer %s: %w", customer, err)
	}
	return money.Paise(b), nil
}

// PendingOps counts outbox operations not yet acknowledged by the server.
func (db *DB) PendingOps(ctx context.Context) (int64, error) {
	n, err := db.reader().CountPendingOutbox(ctx)
	if err != nil {
		return 0, fmt.Errorf("count pending outbox: %w", err)
	}
	return n, nil
}

func entryFromRow(r *sqlitedb.ListLedgerEntriesRow) (ledger.Entry, error) {
	var (
		e    ledger.Entry
		errs [6]error
	)
	e.ID, errs[0] = ids.Parse[ids.EntryID](r.ID)
	e.StoreID, errs[1] = ids.Parse[ids.StoreID](r.StoreID)
	e.CustomerID, errs[2] = ids.Parse[ids.CustomerID](r.CustomerID)
	e.CreatedBy, errs[3] = ids.Parse[ids.PersonID](r.CreatedBy)
	e.DeviceID, errs[4] = ids.Parse[ids.DeviceID](r.DeviceID)
	e.CreatedAt, errs[5] = time.Parse(timeLayout, r.CreatedAt)
	for _, err := range errs {
		if err != nil {
			return ledger.Entry{}, err
		}
	}
	if r.ReversesEntryID.Valid {
		id, err := ids.Parse[ids.EntryID](r.ReversesEntryID.String)
		if err != nil {
			return ledger.Entry{}, err
		}
		e.ReversesEntryID = id
	}
	// Check the range before narrowing: a corrupt 257 must not wrap to +1.
	if r.Direction != 1 && r.Direction != -1 {
		return ledger.Entry{}, ledger.ErrDirectionInvalid
	}
	e.Kind = ledger.Kind(r.Kind)
	e.Direction = ledger.Direction(r.Direction)
	e.Amount = money.Paise(r.AmountPaise)
	e.Note = r.Note
	e.Method = ledger.Method(r.PaymentMethod)
	return e, e.Validate()
}
