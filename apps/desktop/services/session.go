package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite"
)

// errLocked is returned by Session.Actor when nobody is signed in.
var errLocked = errors.New("services: nobody is signed in")

// FlushEvery is how often Run writes the session's "last used" time. The
// 7-day rule doesn't need it to the second, and a write per call would
// cost a disk sync each time.
const FlushEvery = 10 * time.Minute

// SessionStore keeps the session across restarts.
type SessionStore interface {
	LoadSession(ctx context.Context) (sqlite.SessionRecord, bool, error)
	SaveSession(ctx context.Context, s sqlite.SessionRecord) error
	ClearSession(ctx context.Context) error
}

// Session is who is using the app right now. Every service reads the actor
// from here, so the owner check happens in Go (PRD F5). The session
// survives restarts and ends after 15 days, after 7 days without use, or
// on Sign out.
type Session struct {
	mu      sync.Mutex
	store   SessionStore
	now     func() time.Time
	rec     sqlite.SessionRecord
	saved   time.Time // LastUsed as last written to the store
	dirty   bool      // the session ended in memory; the store row is stale
	name    string
	role    auth.Role
	active  bool
	expired bool // the last session ended by age, not by Sign out
}

// NewSession returns a signed-out session.
func NewSession(store SessionStore, now func() time.Time) *Session {
	return &Session{store: store, now: now}
}

// Start signs p in and saves the session.
func (s *Session) Start(ctx context.Context, p auth.Person) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now().UTC()
	rec := sqlite.SessionRecord{Person: p.ID, Started: now, LastUsed: now}
	if err := s.store.SaveSession(ctx, rec); err != nil {
		return fmt.Errorf("save session: %w", err)
	}
	s.rec, s.saved, s.name, s.role, s.active, s.expired = rec, now, p.Name, p.Role, true, false
	return nil
}

// Resume reloads a saved session at startup. It reports whether one was
// live; an old one is cleared and Expired says so.
func (s *Session) Resume(ctx context.Context, owner auth.Person) (bool, error) {
	rec, ok, err := s.store.LoadSession(ctx)
	if err != nil || !ok {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now().UTC()
	if rec.Person != owner.ID || !auth.SessionLive(rec.Started, rec.LastUsed, now) {
		s.expired = rec.Person == owner.ID
		if err := s.store.ClearSession(ctx); err != nil {
			return false, fmt.Errorf("clear old session: %w", err)
		}
		return false, nil
	}
	rec.LastUsed = now
	if err := s.store.SaveSession(ctx, rec); err != nil {
		return false, fmt.Errorf("save session: %w", err)
	}
	s.rec, s.saved, s.name, s.role, s.active = rec, now, owner.Name, owner.Role, true
	return true, nil
}

// End signs out and forgets the saved session.
func (s *Session) End(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.active, s.name, s.expired, s.dirty = false, "", false, false
	s.rec = sqlite.SessionRecord{}
	if err := s.store.ClearSession(ctx); err != nil {
		return fmt.Errorf("clear session: %w", err)
	}
	return nil
}

// Actor is the signed-in owner, or errLocked. Each call counts as use; a
// session past its limits ends here, so a laptop left open for a week
// can't be used without the password even if the UI never noticed. It
// touches memory only; Run writes the times to disk.
func (s *Session) Actor() (auth.Actor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.active {
		return auth.Actor{}, errLocked
	}
	now := s.now().UTC()
	if !auth.SessionLive(s.rec.Started, s.rec.LastUsed, now) {
		s.active, s.name, s.expired, s.dirty = false, "", true, true
		return auth.Actor{}, errLocked
	}
	s.rec.LastUsed = now
	return auth.Actor{Person: s.rec.Person, Role: s.role}, nil
}

// Flush writes the last-used time if it moved, or removes a session that
// ended by age.
func (s *Session) Flush(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dirty {
		if err := s.store.ClearSession(ctx); err != nil {
			return fmt.Errorf("clear ended session: %w", err)
		}
		s.dirty = false
		return nil
	}
	if !s.active || !s.rec.LastUsed.After(s.saved) {
		return nil
	}
	if err := s.store.SaveSession(ctx, s.rec); err != nil {
		return fmt.Errorf("save session: %w", err)
	}
	s.saved = s.rec.LastUsed
	return nil
}

// Run flushes the session every FlushEvery until ctx ends, then once more
// so closing the app keeps the last use.
func (s *Session) Run(ctx context.Context, every time.Duration, log *slog.Logger) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			final, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			if err := s.Flush(final); err != nil {
				log.Error("flush session on exit", "err", err)
			}
			return
		case <-t.C:
			if err := s.Flush(ctx); err != nil {
				log.ErrorContext(ctx, "flush session", "err", err)
			}
		}
	}
}

// Rename updates the signed-in owner's name after they change it.
func (s *Session) Rename(p auth.Person) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active && s.rec.Person == p.ID {
		s.name = p.Name
	}
}

// Name is the signed-in owner's name, or "" when signed out.
func (s *Session) Name() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.name
}

// Expired reports whether the last session ended because it was too old,
// so the sign-in screen can say why.
func (s *Session) Expired() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.expired
}

// Times returns when the session began and was last used.
func (s *Session) Times() (started, lastUsed time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rec.Started, s.rec.LastUsed
}
