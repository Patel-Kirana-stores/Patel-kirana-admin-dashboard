package backup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var ist = time.FixedZone("IST", 5*3600+1800)

// fileSource "backs up" by writing a small file, like VACUUM INTO would.
type fileSource struct {
	mu    sync.Mutex
	calls int
	err   error
}

func (s *fileSource) BackupTo(_ context.Context, path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if s.err != nil {
		// A failed VACUUM INTO can leave a partial file behind.
		_ = os.WriteFile(path, []byte("partial"), 0o600) //nolint:errcheck // simulating a crash mid-write
		return s.err
	}
	if _, err := os.Stat(path); err == nil {
		return errors.New("exists")
	}
	return os.WriteFile(path, []byte("SQLite format 3"), 0o600)
}

func newBackups(t *testing.T, src Source, now *time.Time) *Backups {
	t.Helper()
	return New(src, filepath.Join(t.TempDir(), "backups"), ist, func() time.Time { return *now })
}

func TestDaily_OncePerIndianDay(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	now := time.Date(2026, 12, 10, 18, 29, 0, 0, time.UTC) // 23:59 IST on 10 Dec
	src := &fileSource{}
	b := newBackups(t, src, &now)
	for i, want := range []bool{true, false} {
		made, err := b.Daily(ctx)
		if err != nil || made != want {
			t.Fatalf("call %d: made %v, %v", i, made, err)
		}
	}
	now = now.Add(2 * time.Minute) // 00:01 IST on 11 Dec
	if made, err := b.Daily(ctx); err != nil || !made {
		t.Fatalf("next day: %v %v", made, err)
	}
	files, err := b.List()
	if err != nil || len(files) != 2 {
		t.Fatalf("List = %+v %v", files, err)
	}
	names := []string{files[0].Name, files[1].Name}
	if !strings.Contains(strings.Join(names, " "), "store-2026-12-10.db") || !strings.Contains(strings.Join(names, " "), "store-2026-12-11.db") {
		t.Fatalf("names = %v", names)
	}
	if src.calls != 2 {
		t.Fatalf("calls = %d", src.calls)
	}
}

func TestNow_NamesWithTimeAndPrunesToKeep(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	now := time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC)
	b := newBackups(t, &fileSource{}, &now)
	if err := os.MkdirAll(b.Dir(), 0o700); err != nil {
		t.Fatal(err)
	}
	// Someone else's file in the folder is never touched.
	other := filepath.Join(b.Dir(), "notes.txt")
	if err := os.WriteFile(other, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for i := range Keep + 5 {
		now = now.Add(time.Minute)
		f, err := b.Now(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 && f.Name != "store-2026-12-11-103100.db" {
			t.Fatalf("name = %s", f.Name)
		}
		// File times come from the disk; space them so order is certain.
		at := now
		if err := os.Chtimes(filepath.Join(b.Dir(), f.Name), at, at); err != nil {
			t.Fatal(err)
		}
	}
	files, err := b.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != Keep {
		t.Fatalf("kept %d, want %d", len(files), Keep)
	}
	if files[0].Name != "store-2026-12-11-110500.db" || files[0].Size == 0 {
		t.Fatalf("newest = %+v", files[0])
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatal("pruned a file that wasn't a backup")
	}
}

func TestWrite_FailureLeavesNoBackupOrPartialFile(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC)
	src := &fileSource{err: errors.New("disk full")}
	b := newBackups(t, src, &now)
	if _, err := b.Daily(context.Background()); err == nil {
		t.Fatal("want an error")
	}
	entries, _ := os.ReadDir(b.Dir())
	if len(entries) != 0 {
		t.Fatalf("left %v", entries)
	}
	if _, err := b.Now(context.Background()); err == nil {
		t.Fatal("Now: want an error")
	}
}

func TestList_MissingFolderIsEmpty(t *testing.T) {
	t.Parallel()
	now := time.Now()
	b := New(&fileSource{}, filepath.Join(t.TempDir(), "nope"), ist, func() time.Time { return now })
	files, err := b.List()
	if err != nil || len(files) != 0 {
		t.Fatalf("List = %v %v", files, err)
	}
}

func TestDaily_FolderIsAFile(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "backups")
	if err := os.WriteFile(dir, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	b := New(&fileSource{}, dir, ist, func() time.Time { return now })
	if _, err := b.Daily(context.Background()); err == nil {
		t.Fatal("want an error")
	}
}

func TestRun_BacksUpThenStopsOnCancel(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC)
	src := &fileSource{}
	b := newBackups(t, src, &now)
	var logs bytes.Buffer
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		b.Run(ctx, time.Hour, slog.New(slog.NewJSONHandler(&logs, nil)))
		close(done)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		files, _ := b.List()
		if len(files) == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no backup made")
		}
		runtimeYield()
	}
	cancel()
	<-done
	if !strings.Contains(logs.String(), "daily backup written") {
		t.Fatalf("logs = %s", logs.String())
	}
}

func TestRun_LogsFailures(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC)
	b := newBackups(t, &fileSource{err: fmt.Errorf("disk full")}, &now)
	var mu sync.Mutex
	var logs bytes.Buffer
	h := slog.NewJSONHandler(&lockedWriter{mu: &mu, w: &logs}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		b.Run(ctx, time.Hour, slog.New(h))
		close(done)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		s := logs.String()
		mu.Unlock()
		if strings.Contains(s, "daily backup failed") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("failure not logged")
		}
		runtimeYield()
	}
	cancel()
	<-done
}

type lockedWriter struct {
	mu *sync.Mutex
	w  *bytes.Buffer
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

func runtimeYield() { time.Sleep(time.Millisecond) }
