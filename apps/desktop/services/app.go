package services

import (
	"context"
	"log/slog"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
)

// AppStore is what the App service needs from local storage.
type AppStore interface {
	PendingOps(ctx context.Context) (int64, error)
}

// App answers questions about the app itself: version and local health.
type App struct {
	store   AppStore
	session *Session
	version string
	log     *slog.Logger
}

// NewApp returns the App service.
func NewApp(store AppStore, session *Session, version string, log *slog.Logger) *App {
	return &App{store: store, session: session, version: version, log: log}
}

// Me is the signed-in person as the UI needs them: the UI shows owner-only
// controls by role, but Go enforces the role on every call.
type Me struct {
	ID   string    `json:"id"`
	Name string    `json:"name"`
	Role auth.Role `json:"role"`
}

// Me returns the signed-in person, or the locked error.
func (a *App) Me() (Me, error) {
	actor, err := a.session.Actor()
	if err != nil {
		return Me{}, &Error{Code: CodeLocked, err: err}
	}
	return Me{ID: actor.Person.String(), Name: a.session.Name(), Role: actor.Role}, nil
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
