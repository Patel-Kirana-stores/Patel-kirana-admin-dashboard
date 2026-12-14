package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite/sqlitedb"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// Pending returns up to limit unsent outbox operations, oldest first, with
// rows the cloud refused after the rest.
func (db *DB) Pending(ctx context.Context, limit int) ([]sync.PendingOp, error) {
	rows, err := db.reader().ListPendingOutbox(ctx, int64(limit))
	if err != nil {
		return nil, fmt.Errorf("list outbox: %w", err)
	}
	out := make([]sync.PendingOp, len(rows))
	for i, r := range rows {
		id, err := ids.Parse[ids.OpID](r.ID)
		if err != nil {
			return nil, fmt.Errorf("outbox id %q: %w", r.ID, err)
		}
		out[i] = sync.PendingOp{
			ID: id, Entity: sync.Entity(r.Entity), EntityID: r.EntityID, Op: sync.Op(r.Op),
			Payload: json.RawMessage(r.Payload),
		}
	}
	return out, nil
}

// Acknowledge records the cloud's answers in one transaction: accepted rows
// are marked sent (and a ledger entry gets its cloud seq, which the UI reads
// as "saved in the cloud"); refused rows keep their reason and stay pending.
func (db *DB) Acknowledge(ctx context.Context, acks []sync.Ack, now time.Time) error {
	sent := now.UTC().Format(timeLayout)
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		for i := range acks {
			a := &acks[i]
			if a.Problem != "" {
				if err := q.MarkOutboxRefused(ctx, sqlitedb.MarkOutboxRefusedParams{
					LastError: sql.NullString{String: a.Problem, Valid: true}, ID: a.ID.String(),
				}); err != nil {
					return fmt.Errorf("mark refused: %w", err)
				}
				continue
			}
			if err := q.MarkOutboxSent(ctx, sqlitedb.MarkOutboxSentParams{SentAt: sql.NullString{String: sent, Valid: true}, ID: a.ID.String()}); err != nil {
				return fmt.Errorf("mark sent: %w", err)
			}
			if a.Entity != sync.EntityLedgerEntry {
				continue
			}
			if err := q.InsertLedgerEntrySync(ctx, sqlitedb.InsertLedgerEntrySyncParams{
				EntryID: a.EntityID, Seq: a.Seq, ReceivedAt: a.ReceivedAt.UTC().Format(timeLayout),
			}); err != nil {
				return fmt.Errorf("record entry seq: %w", err)
			}
		}
		return nil
	})
}

// RefusedOps counts operations the cloud refused.
func (db *DB) RefusedOps(ctx context.Context) (int64, error) {
	n, err := db.reader().CountRefusedOutbox(ctx)
	if err != nil {
		return 0, fmt.Errorf("count refused: %w", err)
	}
	return n, nil
}
