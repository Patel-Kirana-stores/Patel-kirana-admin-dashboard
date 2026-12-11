package services

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/backup"
)

// Auto-lock bounds, matching the local_settings CHECK.
const (
	minAutoLock = 1
	maxAutoLock = 120
)

var errMinutesRange = errors.New("services: minutes must be 1 to 120")

// SettingsStore keeps the laptop's settings.
type SettingsStore interface {
	AutoLockMinutes(ctx context.Context) (int, error)
	SetAutoLockMinutes(ctx context.Context, minutes int) error
	StaleDays(ctx context.Context) (int, error)
}

// Backups is the backup folder as Settings uses it.
type Backups interface {
	Dir() string
	List() ([]backup.File, error)
	Now(ctx context.Context) (backup.File, error)
}

// FolderOpener shows a folder in Windows Explorer.
type FolderOpener func(dir string) error

// Settings is the owner's Settings screen service.
type Settings struct {
	store   SettingsStore
	backups Backups
	open    FolderOpener
	session *Session
	now     func() time.Time
	log     *slog.Logger
}

// NewSettings returns the Settings service.
func NewSettings(store SettingsStore, backups Backups, open FolderOpener, session *Session, now func() time.Time, log *slog.Logger) *Settings {
	return &Settings{store: store, backups: backups, open: open, session: session, now: now, log: log}
}

// BackupRow is one backup file.
type BackupRow struct {
	Name string `json:"name"`
	At   string `json:"at"` // UTC RFC 3339
	Size string `json:"size"`
}

// SettingsView is everything Settings shows.
type SettingsView struct {
	AutoLock  int         `json:"autoLock"`
	StaleDays int         `json:"staleDays"`
	BackupDir string      `json:"backupDir"`
	Backups   []BackupRow `json:"backups"`
}

// Get returns the settings. Owner only.
func (s *Settings) Get(ctx context.Context) (SettingsView, error) {
	if err := s.owner(); err != nil {
		return SettingsView{}, err
	}
	lock, err := s.store.AutoLockMinutes(ctx)
	if err != nil {
		return SettingsView{}, internalErr(ctx, s.log, "read auto-lock", err)
	}
	days, err := s.store.StaleDays(ctx)
	if err != nil {
		return SettingsView{}, internalErr(ctx, s.log, "read stale days", err)
	}
	files, err := s.backups.List()
	if err != nil {
		return SettingsView{}, internalErr(ctx, s.log, "list backups", err)
	}
	v := SettingsView{AutoLock: lock, StaleDays: days, BackupDir: s.backups.Dir(), Backups: make([]BackupRow, len(files))}
	for i, f := range files {
		v.Backups[i] = BackupRow{Name: f.Name, At: f.At.UTC().Format(time.RFC3339), Size: sizeText(f.Size)}
	}
	return v, nil
}

// SetAutoLock sets the idle minutes before the app locks. Owner only.
func (s *Settings) SetAutoLock(ctx context.Context, minutes int) (SettingsView, error) {
	if err := s.owner(); err != nil {
		return SettingsView{}, err
	}
	if minutes < minAutoLock || minutes > maxAutoLock {
		return SettingsView{}, &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "autoLock", Code: fieldCode(errMinutesRange)}}, err: errMinutesRange}
	}
	if err := s.store.SetAutoLockMinutes(ctx, minutes); err != nil {
		return SettingsView{}, internalErr(ctx, s.log, "save auto-lock", err)
	}
	s.session.SetIdle(time.Duration(minutes) * time.Minute)
	return s.Get(ctx)
}

// BackupNow writes a backup straight away. Owner only.
func (s *Settings) BackupNow(ctx context.Context) (SettingsView, error) {
	if err := s.owner(); err != nil {
		return SettingsView{}, err
	}
	f, err := s.backups.Now(ctx)
	if err != nil {
		return SettingsView{}, internalErr(ctx, s.log, "back up now", err)
	}
	s.log.InfoContext(ctx, "manual backup written", "file", f.Name, "bytes", f.Size)
	return s.Get(ctx)
}

// OpenBackupFolder shows the backup folder in Explorer. Owner only.
func (s *Settings) OpenBackupFolder(ctx context.Context) error {
	if err := s.owner(); err != nil {
		return err
	}
	if err := s.open(s.backups.Dir()); err != nil {
		return internalErr(ctx, s.log, "open backup folder", err)
	}
	return nil
}

func (s *Settings) owner() error {
	a, err := s.session.Actor()
	if err != nil {
		return &Error{Code: CodeLocked, err: err}
	}
	if err := a.RequireOwner(); err != nil {
		return fail(CodeForbidden, err)
	}
	return nil
}

func sizeText(n int64) string {
	const kb, mb = 1024, 1024 * 1024
	switch {
	case n >= mb:
		return strconv.FormatFloat(float64(n)/mb, 'f', 1, 64) + " MB"
	case n >= kb:
		return strconv.FormatFloat(float64(n)/kb, 'f', 0, 64) + " KB"
	default:
		return strconv.FormatInt(n, 10) + " B"
	}
}
