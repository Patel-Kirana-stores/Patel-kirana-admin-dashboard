package logfile

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestWriter_RotatesAndKeepsOnlyKeepFiles(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "logs", "app.log")
	w, err := Open(path, 10, 3)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 6; i++ {
		if _, err := w.Write([]byte(strconv.Itoa(i) + "23456789\n")); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "523456789\n" {
		t.Fatalf("current = %q", got)
	}
	if got := read(t, path+".1"); got != "423456789\n" {
		t.Fatalf(".1 = %q", got)
	}
	if got := read(t, path+".2"); got != "323456789\n" {
		t.Fatalf(".2 = %q", got)
	}
	if _, err := os.Stat(path + ".3"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf(".3 should not exist: %v", err)
	}
}

func TestWriter_AppendsToExistingFileAndHandlesOversizeRecords(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "app.log")
	if err := os.WriteFile(path, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	w, err := Open(path, 8, 2)
	if err != nil {
		t.Fatal(err)
	}
	big := strings.Repeat("x", 20) + "\n"
	for _, s := range []string{"ab\n", big} {
		if _, err := w.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("second Close = %v", err)
	}
	if got := read(t, path); got != big {
		t.Fatalf("current = %q", got)
	}
	if got := read(t, path+".1"); got != "old\nab\n" {
		t.Fatalf(".1 = %q", got)
	}
	if _, err := w.Write([]byte("late")); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("write after close = %v", err)
	}
}

func TestOpen_RejectsBadSettingsAndPaths(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := Open(filepath.Join(dir, "a.log"), 0, 1); err == nil {
		t.Error("maxSize 0 accepted")
	}
	if _, err := Open(filepath.Join(dir, "a.log"), 10, 0); err == nil {
		t.Error("keep 0 accepted")
	}
	blocker := filepath.Join(dir, "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(filepath.Join(blocker, "a.log"), 10, 1); err == nil {
		t.Error("path under a file accepted")
	}
	if _, err := Open(dir, 10, 1); err == nil {
		t.Error("a directory accepted as the log file")
	}
}

func TestWriter_ConcurrentWritesAreWhole(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "app.log")
	w, err := Open(path, 1<<20, 2)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				if _, err := w.Write([]byte("line-of-fixed-width\n")); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	wg.Wait()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(read(t, path)), "\n")
	if len(lines) != 800 {
		t.Fatalf("%d lines, want 800", len(lines))
	}
	for _, l := range lines {
		if l != "line-of-fixed-width" {
			t.Fatalf("torn line %q", l)
		}
	}
}
