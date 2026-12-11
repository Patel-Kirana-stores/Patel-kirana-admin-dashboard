// Package logfile is a size-rotating log file for the desktop app: when the
// current file would pass MaxSize it becomes name.1, older files shift up,
// and only Keep files are kept (AGENTS.md §5.6: 7 × 5 MB).
package logfile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

// Defaults from AGENTS.md §5.6.
const (
	DefaultMaxSize = 5 << 20
	DefaultKeep    = 7
)

// Writer is safe for concurrent use. It satisfies io.WriteCloser.
type Writer struct {
	mu      sync.Mutex
	path    string
	maxSize int64
	keep    int
	f       *os.File
	size    int64
}

// Open opens (or creates) path for appending. keep counts the current file.
func Open(path string, maxSize int64, keep int) (*Writer, error) {
	if maxSize <= 0 || keep < 1 {
		return nil, errors.New("logfile: maxSize must be > 0 and keep >= 1")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("logfile: create folder: %w", err)
	}
	w := &Writer{path: path, maxSize: maxSize, keep: keep}
	if err := w.openCurrent(); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *Writer) openCurrent() error {
	f, err := os.OpenFile(w.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("logfile: open: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		return errors.Join(fmt.Errorf("logfile: stat: %w", err), f.Close())
	}
	w.f, w.size = f, info.Size()
	return nil
}

// Write appends p, rotating first if p would push the file past maxSize.
// A single record larger than maxSize still goes into a file of its own.
func (w *Writer) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil {
		return 0, os.ErrClosed
	}
	if w.size > 0 && w.size+int64(len(p)) > w.maxSize {
		if err := w.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := w.f.Write(p)
	w.size += int64(n)
	return n, err
}

// rotate shifts name.(k-1) → name.k down to name → name.1, dropping the
// oldest, then opens a fresh current file.
func (w *Writer) rotate() error {
	if err := w.f.Close(); err != nil {
		return fmt.Errorf("logfile: close for rotate: %w", err)
	}
	w.f = nil
	oldest := w.path + "." + strconv.Itoa(w.keep-1)
	if err := os.Remove(oldest); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("logfile: remove oldest: %w", err)
	}
	for i := w.keep - 2; i >= 0; i-- {
		from := w.path
		if i > 0 {
			from += "." + strconv.Itoa(i)
		}
		to := w.path + "." + strconv.Itoa(i+1)
		if err := os.Rename(from, to); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("logfile: rotate %s: %w", filepath.Base(from), err)
		}
	}
	return w.openCurrent()
}

// Close closes the current file. Later writes return os.ErrClosed.
func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil {
		return nil
	}
	err := w.f.Close()
	w.f = nil
	return err
}
