// Package postgres is the cloud copy of the shop in PostgreSQL (Supabase):
// the schema, and the side of a push that writes it (ADR 0010).
package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// ErrBadURL means the connection string can't be read.
var ErrBadURL = errors.New("postgres: connection string not valid")

// Open connects, applies the schema and registers this store and laptop.
// It fails fast (10 s) so the owner gets an answer while they wait.
func Open(ctx context.Context, url string, who Identity) (*Cloud, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, ErrBadURL
	}
	cfg.MaxConns = 2
	cfg.ConnConfig.ConnectTimeout = 10 * time.Second
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "15000"
	cfg.ConnConfig.RuntimeParams["application_name"] = "patel-kirana-stores"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	c := &Cloud{pool: pool, who: who}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	if err := c.setUp(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return c, nil
}

// Identity names the store and laptop that push.
type Identity struct {
	Store      ids.StoreID
	StoreName  string
	Device     ids.DeviceID
	DeviceName string
	Owner      ids.PersonID
	OwnerName  string
}

// Cloud is an open connection to the cloud database.
type Cloud struct {
	pool *pgxpool.Pool
	who  Identity
}

// Close closes every connection.
func (c *Cloud) Close() { c.pool.Close() }

// Migrate applies the cloud schema and returns how many tables schema pks
// holds, without registering any store: for setting up an empty project.
func Migrate(ctx context.Context, url string) (int, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return 0, ErrBadURL
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return 0, fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()
	if err := migrate(ctx, pool); err != nil {
		return 0, err
	}
	var n int
	err = pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema = 'pks'`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count tables: %w", err)
	}
	return n, nil
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("reach database: %w", err)
	}
	if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS pks"); err != nil {
		return fmt.Errorf("create schema: %w", err)
	}
	sub, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("migrations folder: %w", err)
	}
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close() //nolint:errcheck // closes only the wrapper; the pool stays open
	p, err := goose.NewProvider(goose.DialectPostgres, db, sub,
		goose.WithDisableGlobalRegistry(true), goose.WithTableName("pks.goose_db_version"))
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}
	if _, err := p.Up(ctx); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}

func (c *Cloud) setUp(ctx context.Context) error {
	if err := migrate(ctx, c.pool); err != nil {
		return err
	}
	_, err := c.pool.Exec(ctx, `
		WITH s AS (
			INSERT INTO pks.stores (id, name) VALUES ($1, $2)
			ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name
			RETURNING id
		)
		INSERT INTO pks.devices (id, store_id, name) SELECT $3, id, $4 FROM s
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, last_seen_at = now()
		WHERE pks.devices.store_id = EXCLUDED.store_id`,
		c.who.Store.String(), c.who.StoreName, c.who.Device.String(), c.who.DeviceName)
	if err != nil {
		return fmt.Errorf("register laptop: %w", err)
	}
	// The owner is made with the store, before the outbox existed; later
	// changes to them arrive as person operations.
	_, err = c.pool.Exec(ctx, `
		INSERT INTO pks.people (id, store_id, name, role, active, created_at, updated_at, device_id)
		VALUES ($1, $2, $3, 'owner', true, now(), now(), $4)
		ON CONFLICT (id) DO NOTHING`,
		c.who.Owner.String(), c.who.Store.String(), c.who.OwnerName, c.who.Device.String())
	if err != nil {
		return fmt.Errorf("register owner: %w", err)
	}
	return nil
}
