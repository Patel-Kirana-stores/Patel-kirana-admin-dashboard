// Package sqlite is the desktop's local database: SQLite in WAL mode with one
// serialised writer and a small read pool (AGENTS.md §6.2).
package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sync"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite" // registers the pure-Go "sqlite" driver

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite/sqlitedb"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// readPoolSize is the number of read connections; WAL lets them run while
// the single writer commits.
const readPoolSize = 4

// pragmas are applied to every connection. synchronous=FULL is deliberate: a
// khata entry shown as saved must survive a power cut. recursive_triggers
// makes INSERT OR REPLACE fire the no-delete triggers, which it otherwise
// skips, so it can't rewrite a ledger row.
var pragmas = []string{
	"busy_timeout(5000)",
	"journal_mode(WAL)",
	"synchronous(FULL)",
	"foreign_keys(ON)",
	"temp_store(MEMORY)",
	"recursive_triggers(ON)",
}

// DB is an open local database.
type DB struct {
	write *sql.DB // exactly one connection: writes are serialised
	read  *sql.DB // query_only connections
	path  string

	closeOnce sync.Once
	closeErr  error
}

// Open opens (creating if needed) the database at path, applies the pragmas,
// runs every pending migration, and returns it ready to use.
func Open(ctx context.Context, path string) (*DB, error) {
	// path comes from the app's own config, never from a person or the network.
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil { //nolint:gosec // see above
		return nil, fmt.Errorf("create database folder: %w", err)
	}
	write, err := sql.Open("sqlite", dsn(path, false))
	if err != nil {
		return nil, fmt.Errorf("open writer: %w", err)
	}
	write.SetMaxOpenConns(1)
	write.SetMaxIdleConns(1)
	write.SetConnMaxLifetime(0)
	write.SetConnMaxIdleTime(0)

	if err := migrate(ctx, write); err != nil {
		return nil, errors.Join(err, write.Close())
	}

	read, err := sql.Open("sqlite", dsn(path, true))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open readers: %w", err), write.Close())
	}
	read.SetMaxOpenConns(readPoolSize)
	read.SetMaxIdleConns(readPoolSize)
	if err := read.PingContext(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("ping readers: %w", err), read.Close(), write.Close())
	}
	return &DB{write: write, read: read, path: path}, nil
}

// dsn builds the modernc connection string. Writers take the write lock at
// BEGIN (txlock=immediate) so a transaction never fails halfway on a lock
// upgrade; readers are query_only so a bug can't write through them.
func dsn(path string, readOnly bool) string {
	q := url.Values{}
	for _, p := range pragmas {
		q.Add("_pragma", p)
	}
	if readOnly {
		q.Add("_pragma", "query_only(1)")
	} else {
		q.Set("_txlock", "immediate")
	}
	// A plain path (no "file:" prefix) is handed to SQLite as a file name, so
	// characters such as '#' in a Windows folder name are never read as URI
	// syntax. The driver strips the query before opening.
	return path + "?" + q.Encode()
}

func migrate(ctx context.Context, db *sql.DB) error {
	sub, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("migrations folder: %w", err)
	}
	p, err := goose.NewProvider(goose.DialectSQLite3, db, sub, goose.WithDisableGlobalRegistry(true))
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}
	if _, err := p.Up(ctx); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}

// Close checkpoints the WAL into the main file and closes every connection,
// so the next start opens a clean file (AGENTS.md §5.4). Calling it again
// returns the first call's result.
func (db *DB) Close(ctx context.Context) error {
	db.closeOnce.Do(func() {
		_, cpErr := db.write.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)")
		if cpErr != nil {
			cpErr = fmt.Errorf("checkpoint: %w", cpErr)
		}
		db.closeErr = errors.Join(cpErr, db.read.Close(), db.write.Close())
	})
	return db.closeErr
}

// IntegrityCheck runs PRAGMA integrity_check and returns an error unless
// SQLite reports "ok".
func (db *DB) IntegrityCheck(ctx context.Context) error {
	var result string
	if err := db.read.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&result); err != nil {
		return fmt.Errorf("integrity check: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("integrity check: %s", result)
	}
	return nil
}

// inTx runs fn in a write transaction and commits it, or rolls back if fn
// fails. The commit returns only once SQLite has synced it to disk.
func (db *DB) inTx(ctx context.Context, fn func(q *sqlitedb.Queries) error) error {
	tx, err := db.write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	if err := fn(sqlitedb.New(tx)); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// reader returns queries bound to the read pool.
func (db *DB) reader() *sqlitedb.Queries { return sqlitedb.New(db.read) }
