package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// Reasons the cloud refuses an operation. They are shown to the owner, so
// they never carry database text.
const (
	ProblemOtherStore = "belongs to another store"
	ProblemInvalid    = "not valid"
	ProblemUnknown    = "unknown kind of change"
)

// Push applies a batch in one transaction, each operation in its own
// savepoint so a refused one doesn't undo the rest. Replays are harmless:
// ledger entries insert once, the rest overwrite with the same values.
func (c *Cloud) Push(ctx context.Context, ops []sync.PendingOp) ([]sync.Ack, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin push: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // a no-op after Commit
	acks := make([]sync.Ack, len(ops))
	for i := range ops {
		op := &ops[i]
		acks[i] = sync.Ack{ID: op.ID, Entity: op.Entity, EntityID: op.EntityID}
		sp, err := tx.Begin(ctx)
		if err != nil {
			return nil, fmt.Errorf("savepoint: %w", err)
		}
		err = c.apply(ctx, sp, op, &acks[i])
		if err == nil {
			err = sp.Commit(ctx)
		}
		if err == nil {
			continue
		}
		if p := refused(err); p != "" {
			acks[i].Problem = p
			if rbErr := sp.Rollback(ctx); rbErr != nil {
				return nil, fmt.Errorf("roll back refused op: %w", rbErr)
			}
			continue
		}
		return nil, fmt.Errorf("apply %s %s: %w", op.Entity, op.EntityID, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit push: %w", err)
	}
	return acks, nil
}

// errRefused carries a problem found before the database was asked.
type errRefused string

func (e errRefused) Error() string { return string(e) }

// refused says whether err is the data's fault (refuse the op) rather than
// the connection's (retry the whole batch later).
func refused(err error) string {
	var r errRefused
	if errors.As(err, &r) {
		return string(r)
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && len(pg.Code) == 5 {
		switch pg.Code[:2] {
		case "22", "23", "P0":
			return ProblemInvalid + " (" + pg.Code + ")"
		}
	}
	return ""
}

func (c *Cloud) apply(ctx context.Context, tx pgx.Tx, op *sync.PendingOp, ack *sync.Ack) error {
	store := c.who.Store.String()
	switch op.Entity {
	case sync.EntityLedgerEntry:
		return insertEntry(ctx, tx, store, op, ack)
	case sync.EntityCustomer:
		return upsert(ctx, tx, upsertCustomer, store, op)
	case sync.EntityPerson:
		return upsert(ctx, tx, upsertPerson, store, op)
	case sync.EntityCategory:
		return upsert(ctx, tx, upsertCategory, store, op)
	case sync.EntityProduct:
		if err := upsert(ctx, tx, upsertProduct, store, op); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, insertPriceChange, string(op.Payload), store, op.EntityID)
		if err != nil {
			return fmt.Errorf("price change: %w", err)
		}
		return nil
	}
	return errRefused(ProblemUnknown)
}

func insertEntry(ctx context.Context, tx pgx.Tx, store string, op *sync.PendingOp, ack *sync.Ack) error {
	if _, err := tx.Exec(ctx, insertLedgerEntry, string(op.Payload), store); err != nil {
		return fmt.Errorf("insert entry: %w", err)
	}
	err := tx.QueryRow(ctx, `SELECT seq, received_at FROM pks.ledger_entries WHERE id = $1 AND store_id = $2`,
		op.EntityID, store).Scan(&ack.Seq, &ack.ReceivedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return errRefused(ProblemOtherStore)
	}
	if err != nil {
		return fmt.Errorf("read entry seq: %w", err)
	}
	return nil
}

func upsert(ctx context.Context, tx pgx.Tx, query, store string, op *sync.PendingOp) error {
	tag, err := tx.Exec(ctx, query, string(op.Payload), store)
	if err != nil {
		return fmt.Errorf("upsert %s: %w", op.Entity, err)
	}
	if tag.RowsAffected() == 0 {
		return errRefused(ProblemOtherStore)
	}
	return nil
}
