package services

import (
	"errors"
	"sync"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
)

// errLocked is returned by Session.Actor when nobody is signed in.
var errLocked = errors.New("services: app is locked")

// Session is who is using the app right now. Every service reads the actor
// from here, so roles are enforced in Go (PRD F5). The app starts locked;
// a PIN unlocks it, and it locks again after the idle time or on Lock.
type Session struct {
	mu       sync.Mutex
	now      func() time.Time
	idle     time.Duration
	actor    auth.Actor
	name     string
	unlocked bool
	lastSeen time.Time
}

// NewSession returns a locked session that locks itself after idle.
func NewSession(now func() time.Time, idle time.Duration) *Session {
	return &Session{now: now, idle: idle}
}

// Unlock signs a person in.
func (s *Session) Unlock(p auth.Person) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.actor = auth.Actor{Person: p.ID, Role: p.Role}
	s.name = p.Name
	s.unlocked = true
	s.lastSeen = s.now()
}

// Lock signs the person out.
func (s *Session) Lock() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.unlocked = false
	s.actor = auth.Actor{}
	s.name = ""
}

// SetIdle changes how long the app may sit unused before it locks.
func (s *Session) SetIdle(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.idle = d
}

// Idle is the auto-lock delay.
func (s *Session) Idle() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.idle
}

// Actor is the signed-in person, or errLocked. Each call counts as
// activity; an expired session locks itself here, so a laptop left open
// can't be used even if the UI's own timer didn't fire.
func (s *Session) Actor() (auth.Actor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.unlocked {
		return auth.Actor{}, errLocked
	}
	now := s.now()
	if s.idle > 0 && now.Sub(s.lastSeen) > s.idle {
		s.unlocked = false
		s.actor = auth.Actor{}
		s.name = ""
		return auth.Actor{}, errLocked
	}
	s.lastSeen = now
	return s.actor, nil
}

// Rename updates the signed-in person's name after they change it.
func (s *Session) Rename(p auth.Person) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.unlocked && s.actor.Person == p.ID {
		s.name = p.Name
		s.actor.Role = p.Role
	}
}

// Name is the signed-in person's name, or "" when locked.
func (s *Session) Name() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.name
}
