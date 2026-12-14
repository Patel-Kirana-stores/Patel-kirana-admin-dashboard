// Package backup keeps the laptop's daily database copies (PRD F4): one a
// day, the newest 30 kept, written by SQLite so each is consistent even
// while the shop keeps working.
package backup

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Keep is how many backup files are kept.
const Keep = 30

const (
	prefix = "store-"
	suffix = ".db"
	// dayLayout names the daily file; a manual backup adds the time.
	dayLayout    = "2006-01-02"
	manualLayout = "2006-01-02-150405"
)

// Source writes a consistent copy of the database to a new file.
type Source interface {
	BackupTo(ctx context.Context, path string) error
}

// File is one backup on disk.
type File struct {
	Name string
	Size int64
	At   time.Time
}

// Backups writes and prunes the backup folder. Its methods are safe to call
// from several goroutines: one backup runs at a time.
type Backups struct {
	src Source
	dir string
	loc *time.Location
	now func() time.Time
	mu  sync.Mutex
}

// New returns a Backups writing to dir, naming files by the day in loc.
func New(src Source, dir string, loc *time.Location, now func() time.Time) *Backups {
	return &Backups{src: src, dir: dir, loc: loc, now: now}
}

// Dir is the backup folder.
func (b *Backups) Dir() string { return b.dir }

// Daily makes today's backup unless it exists. It reports whether it made one.
func (b *Backups) Daily(ctx context.Context) (bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	name := prefix + b.now().In(b.loc).Format(dayLayout) + suffix
	if _, err := os.Stat(filepath.Join(b.dir, name)); err == nil {
		return false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, fmt.Errorf("check today's backup: %w", err)
	}
	if err := b.write(ctx, name); err != nil {
		return false, err
	}
	return true, nil
}

// Now makes a backup straight away, named with the time ("Back up now").
func (b *Backups) Now(ctx context.Context) (File, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	name := prefix + b.now().In(b.loc).Format(manualLayout) + suffix
	if err := b.write(ctx, name); err != nil {
		return File{}, err
	}
	info, err := os.Stat(filepath.Join(b.dir, name))
	if err != nil {
		return File{}, fmt.Errorf("read new backup: %w", err)
	}
	return File{Name: name, Size: info.Size(), At: info.ModTime()}, nil
}

// write copies the database to a temporary name and renames it into place,
// so a half-written file never looks like a backup, then prunes old files.
func (b *Backups) write(ctx context.Context, name string) error {
	if err := os.MkdirAll(b.dir, 0o700); err != nil {
		return fmt.Errorf("create backup folder: %w", err)
	}
	final := filepath.Join(b.dir, name)
	tmp := final + ".partial"
	if err := os.Remove(tmp); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("clear old partial backup: %w", err)
	}
	if err := b.src.BackupTo(ctx, tmp); err != nil {
		return errors.Join(fmt.Errorf("write backup: %w", err), removeQuiet(tmp))
	}
	if err := os.Rename(tmp, final); err != nil {
		return errors.Join(fmt.Errorf("finish backup: %w", err), removeQuiet(tmp))
	}
	return b.prune()
}

func removeQuiet(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove partial backup: %w", err)
	}
	return nil
}

// prune deletes all but the newest Keep backups. Only files this package
// named are touched.
func (b *Backups) prune() error {
	files, err := b.List()
	if err != nil {
		return err
	}
	var errs []error
	for _, f := range files[min(Keep, len(files)):] {
		if err := os.Remove(filepath.Join(b.dir, f.Name)); err != nil {
			errs = append(errs, fmt.Errorf("remove old backup %s: %w", f.Name, err))
		}
	}
	return errors.Join(errs...)
}

// List returns the backups, newest first.
func (b *Backups) List() ([]File, error) {
	entries, err := os.ReadDir(b.dir)
	if errors.Is(err, os.ErrNotExist) {
		return []File{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read backup folder: %w", err)
	}
	files := make([]File, 0, len(entries))
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasPrefix(n, prefix) || !strings.HasSuffix(n, suffix) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue // removed while listing
		}
		files = append(files, File{Name: n, Size: info.Size(), At: info.ModTime()})
	}
	slices.SortFunc(files, func(x, y File) int {
		if c := y.At.Compare(x.At); c != 0 {
			return c
		}
		return strings.Compare(y.Name, x.Name)
	})
	return files, nil
}

// Run makes the daily backup at once and then checks every interval until
// ctx is cancelled, so a laptop left on overnight still gets the next
// day's backup. Failures are logged and retried at the next check.
func (b *Backups) Run(ctx context.Context, every time.Duration, log *slog.Logger) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		made, err := b.Daily(ctx)
		switch {
		case err != nil && ctx.Err() == nil:
			log.ErrorContext(ctx, "daily backup failed", "err", err)
		case made:
			log.InfoContext(ctx, "daily backup written")
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
