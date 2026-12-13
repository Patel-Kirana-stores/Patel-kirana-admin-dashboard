package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite/sqlitedb"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/whatsapp"
)

// RecordOpened remembers that a message was opened in WhatsApp, and makes
// its language the one offered first next time.
func (db *DB) RecordOpened(ctx context.Context, o whatsapp.Opened) error {
	var entry sql.NullString
	if !o.Entry.IsZero() {
		entry = sql.NullString{String: o.Entry.String(), Valid: true}
	}
	return db.inTx(ctx, func(q *sqlitedb.Queries) error {
		if err := q.InsertWhatsAppOpened(ctx, sqlitedb.InsertWhatsAppOpenedParams{
			ID: o.ID.String(), CustomerID: o.Customer.String(), EntryID: entry,
			Kind: string(o.Kind), Lang: string(o.Lang), OpenedAt: formatTime(o.At),
		}); err != nil {
			return fmt.Errorf("record opened message: %w", err)
		}
		if err := q.SetMessageLang(ctx, string(o.Lang)); err != nil {
			return fmt.Errorf("set message language: %w", err)
		}
		return nil
	})
}

// MessageLang is the language offered first for the next message.
func (db *DB) MessageLang(ctx context.Context) (whatsapp.Lang, error) {
	l, err := db.reader().GetMessageLang(ctx)
	if err != nil {
		return "", fmt.Errorf("read message language: %w", err)
	}
	return whatsapp.Lang(l), nil
}

// MessagedEntries returns the customer's entries already opened in
// WhatsApp.
func (db *DB) MessagedEntries(ctx context.Context, customer ids.CustomerID) (map[ids.EntryID]bool, error) {
	rows, err := db.reader().ListMessagedEntries(ctx, customer.String())
	if err != nil {
		return nil, fmt.Errorf("list messaged entries: %w", err)
	}
	out := make(map[ids.EntryID]bool, len(rows))
	for _, r := range rows {
		id, err := ids.Parse[ids.EntryID](r.String)
		if err != nil {
			return nil, fmt.Errorf("read messaged entry: %w", err)
		}
		out[id] = true
	}
	return out, nil
}

// LastReminders returns when each customer was last sent a reminder.
func (db *DB) LastReminders(ctx context.Context) (map[ids.CustomerID]time.Time, error) {
	rows, err := db.reader().ListLastReminders(ctx)
	if err != nil {
		return nil, fmt.Errorf("list reminders: %w", err)
	}
	out := make(map[ids.CustomerID]time.Time, len(rows))
	for _, r := range rows {
		id, err := ids.Parse[ids.CustomerID](r.CustomerID)
		if err != nil {
			return nil, fmt.Errorf("read reminder customer: %w", err)
		}
		at, err := time.Parse(timeLayout, r.LastAt)
		if err != nil {
			return nil, fmt.Errorf("read reminder time: %w", err)
		}
		out[id] = at
	}
	return out, nil
}
