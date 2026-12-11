package services

import (
	"errors"
	"strings"
	"testing"
)

func TestSettings_AutoLockAndBackups(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	v, err := s.settings.Get(ctx)
	if err != nil || v.AutoLock != 10 || v.StaleDays != 30 || len(v.Backups) != 0 || v.BackupDir == "" {
		t.Fatalf("Get = %+v %v", v, err)
	}
	for _, bad := range []int{0, 121} {
		w := wireOf(t, func() error { _, err := s.settings.SetAutoLock(ctx, bad); return err }())
		if w.Code != CodeValidation || w.Fields[0].Code != "minutes_range" {
			t.Fatalf("%d: %+v", bad, w)
		}
	}
	v, err = s.settings.SetAutoLock(ctx, 5)
	if err != nil || v.AutoLock != 5 || s.session.Idle().Minutes() != 5 {
		t.Fatalf("SetAutoLock = %+v %v", v, err)
	}
	v, err = s.settings.BackupNow(ctx)
	if err != nil || len(v.Backups) != 1 || !strings.HasSuffix(v.Backups[0].Name, ".db") || v.Backups[0].Size == "" {
		t.Fatalf("BackupNow = %+v %v", v, err)
	}
	if err := s.settings.OpenBackupFolder(ctx); err != nil || len(s.opened) != 1 || s.opened[0] != v.BackupDir {
		t.Fatalf("open folder: %v %v", err, s.opened)
	}
}

func TestSettings_OwnerOnly(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	s.signInHelper(t)
	for name, call := range map[string]func() error{
		"get":    func() error { _, err := s.settings.Get(ctx); return err },
		"lock":   func() error { _, err := s.settings.SetAutoLock(ctx, 5); return err },
		"backup": func() error { _, err := s.settings.BackupNow(ctx); return err },
		"open":   func() error { return s.settings.OpenBackupFolder(ctx) },
	} {
		if w := wireOf(t, call()); w.Code != CodeForbidden {
			t.Errorf("%s: %+v", name, w)
		}
	}
	s.session.Lock()
	if w := wireOf(t, func() error { _, err := s.settings.Get(ctx); return err }()); w.Code != CodeLocked {
		t.Fatalf("locked: %+v", w)
	}
}

func TestSettings_OpenFolderFailureIsStorageError(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	s.settings.open = func(string) error { return errors.New("explorer missing") }
	if w := wireOf(t, s.settings.OpenBackupFolder(ctx)); w.Code != CodeStorageUnavailable {
		t.Fatalf("got %+v", w)
	}
}

func TestSizeText(t *testing.T) {
	t.Parallel()
	for n, want := range map[int64]string{0: "0 B", 900: "900 B", 2048: "2 KB", 5 * 1024 * 1024 / 2: "2.5 MB"} {
		if got := sizeText(n); got != want {
			t.Errorf("sizeText(%d) = %q, want %q", n, got, want)
		}
	}
}
