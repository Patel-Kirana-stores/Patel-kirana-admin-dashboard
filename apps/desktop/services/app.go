package services

import (
	"context"
	"log/slog"
)

// AppStore is what the App service needs from local storage.
type AppStore interface {
	PendingOps(ctx context.Context) (int64, error)
}

// App answers questions about the app itself: version and local health.
type App struct {
	store   AppStore
	version string
	log     *slog.Logger
}

// NewApp returns the App service.
func NewApp(store AppStore, version string, log *slog.Logger) *App {
	return &App{store: store, version: version, log: log}
}

// AppInfo is what the shell shows about the app.
type AppInfo struct {
	Version        string `json:"version"`
	PendingUploads int64  `json:"pendingUploads"`
}

// Info returns the version and how many changes are waiting to upload. The
// UI calls it at startup; an error means the local data can't be read.
func (a *App) Info(ctx context.Context) (AppInfo, error) {
	n, err := a.store.PendingOps(ctx)
	if err != nil {
		a.log.ErrorContext(ctx, "read pending uploads", "err", err)
		return AppInfo{}, fail(CodeStorageUnavailable, err)
	}
	return AppInfo{Version: a.version, PendingUploads: n}, nil
}
