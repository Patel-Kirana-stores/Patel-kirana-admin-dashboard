// Package restore brings a shop back from the cloud copy onto a new laptop
// (ADR 0015). The copy is built in a separate database file and checked
// against the cloud's own totals; only at the next start, before anything
// opens the database, does it take the place of the empty one. The empty
// one is moved aside, never deleted.
package restore

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// ErrLocal means the restore couldn't be written on this laptop: the
// cloud copy is fine.
var ErrLocal = errors.New("restore: couldn't write the copy on this laptop")

// ErrMismatch means the restored file doesn't hold exactly what the cloud
// does, so it is thrown away.
var ErrMismatch = errors.New("restore: the restored copy doesn't match the cloud")

// Cloud reads one shop from the cloud database.
type Cloud interface {
	ReadSnapshot(ctx context.Context, url string, store ids.StoreID) (sync.Snapshot, error)
}

// Paths are where a restore is staged, beside the live database.
type Paths struct {
	DB     string // the live database, e.g. …\data\store.db
	Staged string // the restored copy waiting for the next start
	Ready  string // present once Staged is complete and checked
}

// PathsFor returns the staging paths for the database at db.
func PathsFor(db string) Paths {
	dir := filepath.Join(filepath.Dir(db), "restore")
	return Paths{DB: db, Staged: filepath.Join(dir, "store.db"), Ready: filepath.Join(dir, "ready")}
}

// Prepare reads store from the cloud, writes it to the staged file as this
// laptop's device, checks it, and marks it ready for the next start. It
// returns what was restored.
func Prepare(ctx context.Context, cloud Cloud, url string, store ids.StoreID, p Paths, device ids.DeviceID, now time.Time) (sync.Totals, error) {
	snap, err := cloud.ReadSnapshot(ctx, url, store)
	if err != nil {
		return sync.Totals{}, err
	}
	snap.AddMissingPeople()
	if err := snap.Check(); err != nil {
		return sync.Totals{}, err
	}
	if err := clearStage(p); err != nil {
		return sync.Totals{}, fmt.Errorf("%w: %w", ErrLocal, err)
	}
	got, err := write(ctx, &snap, p.Staged, device, now)
	if err != nil {
		return sync.Totals{}, fmt.Errorf("%w: %w", ErrLocal, errors.Join(err, clearStage(p)))
	}
	if want := snap.Totals(); got != want {
		return sync.Totals{}, errors.Join(fmt.Errorf("%w: restored %+v, cloud %+v", ErrMismatch, got, want), clearStage(p))
	}
	if err := os.WriteFile(p.Ready, []byte(now.UTC().Format(time.RFC3339)+"\n"), 0o600); err != nil {
		return sync.Totals{}, fmt.Errorf("%w: mark restore ready: %w", ErrLocal, errors.Join(err, clearStage(p)))
	}
	return got, nil
}

func write(ctx context.Context, snap *sync.Snapshot, path string, device ids.DeviceID, now time.Time) (got sync.Totals, err error) {
	db, err := sqlite.Open(ctx, path)
	if err != nil {
		return sync.Totals{}, fmt.Errorf("open restore file: %w", err)
	}
	defer func() { err = errors.Join(err, db.Close(context.WithoutCancel(ctx))) }()
	if err := db.Restore(ctx, snap, device, now); err != nil {
		return sync.Totals{}, fmt.Errorf("write restore file: %w", err)
	}
	if err := db.IntegrityCheck(ctx); err != nil {
		return sync.Totals{}, err
	}
	return db.Totals(ctx)
}

func clearStage(p Paths) error {
	if err := os.RemoveAll(filepath.Dir(p.Staged)); err != nil {
		return fmt.Errorf("clear restore folder: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(p.Staged), 0o700); err != nil {
		return fmt.Errorf("make restore folder: %w", err)
	}
	return nil
}

// Pending reports whether a checked restore waits for the next start.
func Pending(p Paths) bool {
	_, err := os.Stat(p.Ready)
	return err == nil
}

// Apply puts a ready restore in place of the live database. Call it at
// startup before the database is opened. The files it replaces go to a
// "before-restore-…" folder beside the data folder; it returns that folder,
// or "" when there was nothing to apply.
func Apply(p Paths, now time.Time) (string, error) {
	if !Pending(p) {
		return "", nil
	}
	if _, err := os.Stat(p.Staged); errors.Is(err, os.ErrNotExist) {
		// Stopped after the swap but before tidying up: the restored
		// database is already in place.
		if err := os.RemoveAll(filepath.Dir(p.Staged)); err != nil {
			return "", fmt.Errorf("clear restore folder: %w", err)
		}
		return "", nil
	}
	aside := filepath.Join(filepath.Dir(filepath.Dir(p.DB)), "before-restore-"+now.Format("2006-01-02-150405"))
	if err := os.MkdirAll(aside, 0o700); err != nil {
		return "", fmt.Errorf("make folder for the old database: %w", err)
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		err := os.Rename(p.DB+suffix, filepath.Join(aside, filepath.Base(p.DB)+suffix))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("move the old database aside: %w", err)
		}
	}
	// The data folder exists: the restore folder is inside it.
	if err := os.Rename(p.Staged, p.DB); err != nil {
		return "", fmt.Errorf("put the restored database in place: %w", err)
	}
	if err := os.RemoveAll(filepath.Dir(p.Staged)); err != nil {
		return "", fmt.Errorf("clear restore folder: %w", err)
	}
	return aside, nil
}
