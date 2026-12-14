package update

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Staged is where a downloaded update waits beside the exe.
func Staged(exe string) string { return strings.TrimSuffix(exe, ".exe") + ".new.exe" }

// old is where the replaced exe goes until the next start.
func old(exe string) string { return strings.TrimSuffix(exe, ".exe") + ".old.exe" }

// Ready reports whether a downloaded update waits beside exe.
func Ready(exe string) bool {
	_, err := os.Stat(Staged(exe))
	return err == nil
}

// Install puts the staged update in place of exe. Windows lets a running
// exe be renamed (not deleted), so this works while the app is open; the
// new version runs from the next start. On failure exe is put back.
func Install(exe string) error {
	staged, prev := Staged(exe), old(exe)
	if err := os.Remove(prev); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove the last old version: %w", err)
	}
	if err := os.Rename(exe, prev); err != nil {
		return fmt.Errorf("move the running version aside: %w", err)
	}
	if err := os.Rename(staged, exe); err != nil {
		return errors.Join(fmt.Errorf("put the new version in place: %w", err), os.Rename(prev, exe))
	}
	return nil
}

// Tidy removes the version an update replaced, and a half-finished
// download. Call it at startup; a file still locked by the closing old
// process is left for next time.
func Tidy(exe string) {
	for _, f := range []string{old(exe), Staged(exe) + ".part"} {
		_ = os.Remove(f) // best effort: the file is harmless if it stays
	}
}
