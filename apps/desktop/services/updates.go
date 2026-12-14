package services

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/update"
)

// How often the app looks for a new version.
const (
	UpdateFirstCheck = 2 * time.Minute // not during the morning's first sale
	UpdateEvery      = 24 * time.Hour
	UpdateRetry      = time.Hour
)

// UpdateSource finds and downloads signed releases.
type UpdateSource interface {
	Check(ctx context.Context) (update.Manifest, bool, error)
	Download(ctx context.Context, m update.Manifest, dst string) error
}

// Updates keeps the app current (ADR 0016). A new version downloads in
// the background, is checked against the release key and its SHA-256, and
// takes over when the app next closes, or at once if the owner restarts.
// Nothing ever interrupts work at the counter.
type Updates struct {
	src     UpdateSource // nil: updates are off in this build
	exe     string
	current string
	session *Session
	restart func()
	now     func() time.Time
	log     *slog.Logger

	mu    sync.Mutex
	view  UpdateView
	ready update.Manifest // the downloaded release; zero until one is
	busy  bool
}

// UpdateView is what the Settings screen shows.
type UpdateView struct {
	Current  string `json:"current"`  // this app's version
	Enabled  bool   `json:"enabled"`  // this build looks for updates
	Latest   string `json:"latest"`   // newest release seen; "" until a check
	Notes    string `json:"notes"`    // the newest release's one line
	Ready    bool   `json:"ready"`    // downloaded and checked: restart to use
	Checking bool   `json:"checking"` // a check or download is running
	Checked  string `json:"checked"`  // RFC 3339 of the last finished check
	Failed   bool   `json:"failed"`   // the last check didn't finish
}

// NewUpdates returns the Updates service. src is nil when this build has
// no update feed.
func NewUpdates(src UpdateSource, exe, current string, session *Session, restart func(), now func() time.Time, log *slog.Logger) *Updates {
	return &Updates{
		src: src, exe: exe, current: current, session: session, restart: restart, now: now, log: log,
		view: UpdateView{Current: current, Enabled: src != nil},
	}
}

// State returns what is known about updates.
func (u *Updates) State() UpdateView {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.view
}

// CheckNow looks for a new version now and downloads it. The owner only.
func (u *Updates) CheckNow(ctx context.Context) (UpdateView, error) {
	if err := ownerOnly(u.session); err != nil {
		return UpdateView{}, err
	}
	if u.src == nil {
		return u.State(), nil
	}
	u.check(ctx)
	return u.State(), nil
}

// RestartNow puts the downloaded version in place and restarts the app.
func (u *Updates) RestartNow(ctx context.Context) error {
	if err := ownerOnly(u.session); err != nil {
		return err
	}
	if err := u.Install(ctx); err != nil {
		return err
	}
	u.restart()
	return nil
}

// Install puts a downloaded version in place of the running exe, if one
// is ready. main calls it as the app closes.
func (u *Updates) Install(ctx context.Context) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if !u.view.Ready {
		return fail(CodeRule, errors.New("services: no update is ready"))
	}
	if err := update.Install(u.exe); err != nil {
		return internalErr(ctx, u.log, "install update", err)
	}
	u.view.Ready = false
	u.log.InfoContext(ctx, "update installed", "from", u.current, "to", u.ready.Version)
	return nil
}

// Run checks shortly after start, then daily, until ctx ends.
func (u *Updates) Run(ctx context.Context, after func(time.Duration) <-chan time.Time) {
	if u.src == nil {
		return
	}
	wait := UpdateFirstCheck
	for {
		select {
		case <-ctx.Done():
			return
		case <-after(wait):
		}
		if u.check(ctx) {
			wait = UpdateEvery
		} else {
			wait = UpdateRetry
		}
	}
}

// check finds and downloads a newer release; it reports whether the
// check finished.
func (u *Updates) check(ctx context.Context) bool {
	u.mu.Lock()
	if u.busy {
		u.mu.Unlock()
		return true
	}
	u.busy, u.view.Checking = true, true
	u.mu.Unlock()

	m, newer, err := u.src.Check(ctx)
	if err == nil && newer && !u.isReady(m) {
		err = u.src.Download(ctx, m, update.Staged(u.exe))
	}

	u.mu.Lock()
	defer u.mu.Unlock()
	u.busy, u.view.Checking = false, false
	u.view.Failed = err != nil
	if err != nil {
		// Offline is normal in a shop; a bad signature is not.
		level := slog.LevelWarn
		if errors.Is(err, update.ErrSignature) || errors.Is(err, update.ErrDownload) {
			level = slog.LevelError
		}
		u.log.Log(ctx, level, "update check", "err", err)
		return false
	}
	u.view.Checked = u.now().UTC().Format(time.RFC3339)
	u.view.Latest, u.view.Notes = m.Version, m.Notes
	if newer {
		u.ready, u.view.Ready = m, true
		u.log.InfoContext(ctx, "update ready", "version", m.Version)
	}
	return true
}

func (u *Updates) isReady(m update.Manifest) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.view.Ready && u.ready.SHA256 == m.SHA256
}

// ownerOnly lets only a signed-in owner act.
func ownerOnly(s *Session) error {
	a, err := s.Actor()
	if err != nil {
		return &Error{Code: CodeLocked, err: err}
	}
	if err := a.RequireOwner(); err != nil {
		return fail(CodeForbidden, err)
	}
	return nil
}
