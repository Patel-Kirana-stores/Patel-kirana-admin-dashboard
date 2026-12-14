package sqlite

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"
)

// Upgrading a laptop that already has queued changes must keep them, in
// order, when the outbox is rebuilt to accept categories (00005).
func TestMigrations_UpgradeKeepsTheOutbox(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "store.db")
	old, err := sql.Open("sqlite", dsn(path, false))
	if err != nil {
		t.Fatal(err)
	}
	sub, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	p, err := goose.NewProvider(goose.DialectSQLite3, old, sub, goose.WithDisableGlobalRegistry(true))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, 4); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"b", "a", "c"} { // push order is not ID order
		_, err := old.ExecContext(ctx, `INSERT INTO outbox (id, entity, entity_id, op, payload, created_at, attempts)
			VALUES (?, 'product', ?, 'upsert', '{}', 't', 2)`, id+"0000000-0000-7000-8000-000000000001", "00000000-0000-7000-8000-000000000001")
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	db := reopen(t, path)
	rows, err := db.read.QueryContext(ctx, "SELECT substr(id, 1, 1), attempts FROM outbox ORDER BY rowid")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	order := ""
	for rows.Next() {
		var id string
		var attempts int
		if err := rows.Scan(&id, &attempts); err != nil {
			t.Fatal(err)
		}
		if attempts != 2 {
			t.Fatalf("attempts = %d", attempts)
		}
		order += id
	}
	if err := rows.Err(); err != nil || order != "bac" {
		t.Fatalf("outbox after upgrade = %q, %v", order, err)
	}
}
