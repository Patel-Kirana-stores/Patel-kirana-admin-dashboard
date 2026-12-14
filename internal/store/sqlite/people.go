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

// Owner returns the store's first active owner.
func (db *DB) Owner(ctx context.Context, store ids.StoreID) (auth.Person, error) {
	r, err := db.reader().GetOwner(ctx, store.String())
	if errors.Is(err, sql.ErrNoRows) {
		return auth.Person{}, auth.ErrOwnerMissing
	}
	if err != nil {
		return auth.Person{}, fmt.Errorf("read owner: %w", err)
	}
	id, err := ids.Parse[ids.PersonID](r.ID)
	if err != nil {
		return auth.Person{}, fmt.Errorf("read owner id: %w", err)
	}
	created, err1 := time.Parse(timeLayout, r.CreatedAt)
	updated, err2 := time.Parse(timeLayout, r.UpdatedAt)
	if err := errors.Join(err1, err2); err != nil {
		return auth.Person{}, fmt.Errorf("read owner times: %w", err)
	}
	return auth.Person{
		ID: id, StoreID: store, Name: r.Name, Role: auth.Role(r.Role), Active: r.Active == 1,
		CreatedAt: created, UpdatedAt: updated,
	}, nil
}

// OwnerLogin returns the owner's sign-in, or auth.ErrNotSetUp.
func (db *DB) OwnerLogin(ctx context.Context) (auth.Login, error) {
	r, err := db.reader().GetOwnerLogin(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.Login{}, auth.ErrNotSetUp
	}
	if err != nil {
		return auth.Login{}, fmt.Errorf("read owner login: %w", err)
	}
	id, err := ids.Parse[ids.PersonID](r.PersonID)
	if err != nil {
		return auth.Login{}, fmt.Errorf("read owner login person: %w", err)
	}
	created, err1 := time.Parse(timeLayout, r.CreatedAt)
	updated, err2 := time.Parse(timeLayout, r.UpdatedAt)
	if err := errors.Join(err1, err2); err != nil {
		return auth.Login{}, fmt.Errorf("read owner login times: %w", err)
	}
	var recovered time.Time
	if r.RecoveryAt != "" {
		if recovered, err = time.Parse(timeLayout, r.RecoveryAt); err != nil {
			return auth.Login{}, fmt.Errorf("read recovery key time: %w", err)
		}
	}
	return auth.Login{
		Person: id, Login: r.Login, Email: r.Email, PasswordHash: r.PasswordHash,
		RecoveryHash: r.RecoveryHash, RecoveryAt: recovered, CreatedAt: created, UpdatedAt: updated,
	}, nil
}

// SaveLogin writes the owner's sign-in, an optional rename of the owner
// with its outbox operation, and the audit rows in one transaction.
func (db *DB) SaveLogin(ctx context.Context, c auth.LoginChange) error {
	var payload []byte
	if c.Person != nil {
		var err error
		if payload, err = json.Marshal(sync.PayloadFromPerson(c.Person)); err != nil {
			return fmt.Errorf("encode owner: %w", err)
		}
	}
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		l := &c.Login
		if err := q.SaveOwnerLogin(ctx, sqlitedb.SaveOwnerLoginParams{
			PersonID: l.Person.String(), Login: l.Login, Email: l.Email, PasswordHash: l.PasswordHash,
			RecoveryHash: l.RecoveryHash, RecoveryAt: optTime(l.RecoveryAt),
			CreatedAt: formatTime(l.CreatedAt), UpdatedAt: formatTime(l.UpdatedAt),
		}); err != nil {
			return fmt.Errorf("save owner login: %w", err)
		}
		if c.Person != nil {
			if err := writePerson(ctx, q, c.Person, payload); err != nil {
				return err
			}
		}
		return insertAudit(ctx, q, &c.Audit)
	})
}

// writePerson updates a person and queues the change for the cloud.
func writePerson(ctx context.Context, q *sqlitedb.Queries, c *auth.PersonChange, payload []byte) error {
	p := &c.Person
	if err := q.UpdatePerson(ctx, sqlitedb.UpdatePersonParams{
		Name: p.Name, Role: string(p.Role), Active: boolInt(p.Active), UpdatedAt: formatTime(p.UpdatedAt),
		ID: p.ID.String(), StoreID: p.StoreID.String(),
	}); err != nil {
		return fmt.Errorf("update person: %w", err)
	}
	if err := q.InsertOutbox(ctx, sqlitedb.InsertOutboxParams{
		ID: c.Op.String(), Entity: string(sync.EntityPerson), EntityID: p.ID.String(),
		Op: string(sync.OpUpsert), Payload: string(payload), CreatedAt: formatTime(p.UpdatedAt),
	}); err != nil {
		return fmt.Errorf("insert outbox: %w", err)
	}
	if c.Audit.Event == "" {
		return nil // covered by the login change's own audit row
	}
	return insertAudit(ctx, q, &c.Audit)
}

// Failures returns the wrong passwords in a row and the lock end.
func (db *DB) Failures(ctx context.Context, id ids.PersonID) (int, time.Time, error) {
	r, err := db.reader().GetFailures(ctx, id.String())
	if errors.Is(err, sql.ErrNoRows) {
		return 0, time.Time{}, nil
	}
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("read failures: %w", err)
	}
	var until time.Time
	if r.LockedUntil.Valid {
		if until, err = time.Parse(timeLayout, r.LockedUntil.String); err != nil {
			return 0, time.Time{}, fmt.Errorf("read lock time: %w", err)
		}
	}
	return int(r.Failures), until, nil
}

// SetFailures records wrong passwords in a row; a zero lockedUntil means
// no lock.
func (db *DB) SetFailures(ctx context.Context, id ids.PersonID, failures int, lockedUntil time.Time) error {
	var until sql.NullString
	if !lockedUntil.IsZero() {
		until = sql.NullString{String: formatTime(lockedUntil), Valid: true}
	}
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		return q.SetFailures(ctx, sqlitedb.SetFailuresParams{PersonID: id.String(), Failures: int64(failures), LockedUntil: until})
	})
}

// ClearFailures forgets wrong passwords after a success.
func (db *DB) ClearFailures(ctx context.Context, id ids.PersonID) error {
	return db.inTx(ctx, func(q *sqlitedb.Queries) error { return q.ClearFailures(ctx, id.String()) })
}

// SessionRecord is the signed-in session as stored.
type SessionRecord struct {
	Person   ids.PersonID
	Started  time.Time
	LastUsed time.Time
}

// LoadSession returns the stored session; ok is false when nobody is
// signed in.
func (db *DB) LoadSession(ctx context.Context) (SessionRecord, bool, error) {
	r, err := db.reader().GetOwnerSession(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return SessionRecord{}, false, nil
	}
	if err != nil {
		return SessionRecord{}, false, fmt.Errorf("read session: %w", err)
	}
	id, err := ids.Parse[ids.PersonID](r.PersonID)
	if err != nil {
		return SessionRecord{}, false, fmt.Errorf("read session person: %w", err)
	}
	started, err1 := time.Parse(timeLayout, r.StartedAt)
	used, err2 := time.Parse(timeLayout, r.LastUsedAt)
	if err := errors.Join(err1, err2); err != nil {
		return SessionRecord{}, false, fmt.Errorf("read session times: %w", err)
	}
	return SessionRecord{Person: id, Started: started, LastUsed: used}, true, nil
}

// SaveSession stores the signed-in session.
func (db *DB) SaveSession(ctx context.Context, s SessionRecord) error {
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		return q.SaveOwnerSession(ctx, sqlitedb.SaveOwnerSessionParams{
			PersonID: s.Person.String(), StartedAt: formatTime(s.Started), LastUsedAt: formatTime(s.LastUsed),
		})
	})
}

// ClearSession signs out.
func (db *DB) ClearSession(ctx context.Context) error {
	return db.inTx(ctx, func(q *sqlitedb.Queries) error { return q.ClearOwnerSession(ctx) })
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

// optTime stores a zero time as "".
func optTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return formatTime(t)
}
