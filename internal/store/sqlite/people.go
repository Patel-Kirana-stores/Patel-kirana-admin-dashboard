package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite/sqlitedb"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// People returns everyone of a store with their PIN hashes.
func (db *DB) People(ctx context.Context, store ids.StoreID) ([]auth.StoredPerson, error) {
	rows, err := db.reader().ListPeopleFull(ctx, store.String())
	if err != nil {
		return nil, fmt.Errorf("list people: %w", err)
	}
	out := make([]auth.StoredPerson, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		id, err := ids.Parse[ids.PersonID](r.ID)
		if err != nil {
			return nil, fmt.Errorf("read person: %w", err)
		}
		created, err1 := time.Parse(timeLayout, r.CreatedAt)
		updated, err2 := time.Parse(timeLayout, r.UpdatedAt)
		if err := errors.Join(err1, err2); err != nil {
			return nil, fmt.Errorf("read person %s times: %w", r.ID, err)
		}
		out = append(out, auth.StoredPerson{
			Person: auth.Person{
				ID: id, StoreID: store, Name: r.Name, Role: auth.Role(r.Role), Active: r.Active == 1,
				HasPIN: len(r.PinHash) > 0, CreatedAt: created, UpdatedAt: updated,
			},
			PINHash: r.PinHash,
		})
	}
	return out, nil
}

// SavePerson writes a person (and their PIN when given), the outbox
// operation and the audit row in one transaction.
func (db *DB) SavePerson(ctx context.Context, c auth.PersonChange) error {
	p := &c.Person
	payload, err := json.Marshal(sync.PayloadFromPerson(&c))
	if err != nil {
		return fmt.Errorf("encode person %s: %w", p.ID, err)
	}
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		if err := writePerson(ctx, q, &c); err != nil {
			return err
		}
		if err := q.InsertOutbox(ctx, sqlitedb.InsertOutboxParams{
			ID: c.Op.String(), Entity: string(sync.EntityPerson), EntityID: p.ID.String(),
			Op: string(sync.OpUpsert), Payload: string(payload), CreatedAt: formatTime(p.UpdatedAt),
		}); err != nil {
			return fmt.Errorf("insert outbox: %w", err)
		}
		return insertAudit(ctx, q, &c.Audit)
	})
}

func writePerson(ctx context.Context, q *sqlitedb.Queries, c *auth.PersonChange) error {
	p := &c.Person
	if c.New {
		if err := q.InsertPerson(ctx, sqlitedb.InsertPersonParams{
			ID: p.ID.String(), StoreID: p.StoreID.String(), Name: p.Name, Role: string(p.Role),
			PinHash: c.PINHash, CreatedAt: formatTime(p.CreatedAt), UpdatedAt: formatTime(p.UpdatedAt),
		}); err != nil {
			return fmt.Errorf("insert person: %w", err)
		}
		return nil
	}
	if err := q.UpdatePerson(ctx, sqlitedb.UpdatePersonParams{
		Name: p.Name, Role: string(p.Role), Active: boolInt(p.Active), UpdatedAt: formatTime(p.UpdatedAt),
		ID: p.ID.String(), StoreID: p.StoreID.String(),
	}); err != nil {
		return fmt.Errorf("update person: %w", err)
	}
	if c.PINHash != nil {
		if err := q.SetPersonPIN(ctx, sqlitedb.SetPersonPINParams{
			PinHash: c.PINHash, UpdatedAt: formatTime(p.UpdatedAt), ID: p.ID.String(), StoreID: p.StoreID.String(),
		}); err != nil {
			return fmt.Errorf("set PIN: %w", err)
		}
	}
	return nil
}

// PINFailures returns a person's wrong PINs in a row and their lock end.
func (db *DB) PINFailures(ctx context.Context, id ids.PersonID) (int, time.Time, error) {
	r, err := db.reader().GetPinFailures(ctx, id.String())
	if errors.Is(err, sql.ErrNoRows) {
		return 0, time.Time{}, nil
	}
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("read PIN failures: %w", err)
	}
	var until time.Time
	if r.LockedUntil.Valid {
		if until, err = time.Parse(timeLayout, r.LockedUntil.String); err != nil {
			return 0, time.Time{}, fmt.Errorf("read lock time: %w", err)
		}
	}
	return int(r.Failures), until, nil
}

// SetPINFailures records wrong PINs in a row; a zero lockedUntil means no lock.
func (db *DB) SetPINFailures(ctx context.Context, id ids.PersonID, failures int, lockedUntil time.Time) error {
	var until sql.NullString
	if !lockedUntil.IsZero() {
		until = sql.NullString{String: formatTime(lockedUntil), Valid: true}
	}
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		return q.SetPinFailures(ctx, sqlitedb.SetPinFailuresParams{PersonID: id.String(), Failures: int64(failures), LockedUntil: until})
	})
}

// ClearPINFailures forgets a person's wrong PINs after a success.
func (db *DB) ClearPINFailures(ctx context.Context, id ids.PersonID) error {
	return db.inTx(ctx, func(q *sqlitedb.Queries) error { return q.ClearPinFailures(ctx, id.String()) })
}

// Audit appends one security event.
func (db *DB) Audit(ctx context.Context, e auth.AuditEvent) error {
	return db.inTx(ctx, func(q *sqlitedb.Queries) error { return insertAudit(ctx, q, &e) })
}

func insertAudit(ctx context.Context, q *sqlitedb.Queries, e *auth.AuditEvent) error {
	var person sql.NullString
	if !e.Person.IsZero() {
		person = sql.NullString{String: e.Person.String(), Valid: true}
	}
	if err := q.InsertAudit(ctx, sqlitedb.InsertAuditParams{
		ID: e.ID.String(), StoreID: e.StoreID.String(), At: formatTime(e.At), PersonID: person, Event: e.Event, Detail: e.Detail,
	}); err != nil {
		return fmt.Errorf("insert audit %s: %w", e.Event, err)
	}
	return nil
}

// AuditLog returns the newest events first, at most limit.
func (db *DB) AuditLog(ctx context.Context, store ids.StoreID, limit int) ([]auth.AuditEvent, error) {
	rows, err := db.reader().ListAudit(ctx, sqlitedb.ListAuditParams{StoreID: store.String(), Limit: int64(limit)})
	if err != nil {
		return nil, fmt.Errorf("list audit: %w", err)
	}
	out := make([]auth.AuditEvent, 0, len(rows))
	for _, r := range rows {
		id, err := ids.Parse[ids.AuditID](r.ID)
		if err != nil {
			return nil, fmt.Errorf("read audit id: %w", err)
		}
		at, err := time.Parse(timeLayout, r.At)
		if err != nil {
			return nil, fmt.Errorf("read audit time: %w", err)
		}
		e := auth.AuditEvent{ID: id, StoreID: store, At: at, Event: r.Event, Detail: r.Detail}
		if r.PersonID.Valid {
			if e.Person, err = ids.Parse[ids.PersonID](r.PersonID.String); err != nil {
				return nil, fmt.Errorf("read audit person: %w", err)
			}
		}
		out = append(out, e)
	}
	return out, nil
}

// AutoLockMinutes is how long the app may sit unused before it locks.
func (db *DB) AutoLockMinutes(ctx context.Context) (int, error) {
	n, err := db.reader().GetAutoLock(ctx)
	if err != nil {
		return 0, fmt.Errorf("read auto-lock: %w", err)
	}
	return int(n), nil
}

// SetAutoLockMinutes stores the auto-lock delay (1–120, checked by the
// database too).
func (db *DB) SetAutoLockMinutes(ctx context.Context, minutes int) error {
	return db.inTx(ctx, func(q *sqlitedb.Queries) error { return q.SetAutoLock(ctx, int64(minutes)) })
}
