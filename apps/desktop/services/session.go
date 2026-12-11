package services

import (
	"sync"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
)

// Session is who is using the app right now. Every service reads the actor
// from here, so roles are enforced in Go (PRD F5). Until PIN unlock arrives
// (M2) the app runs as the store's first owner, set at startup.
type Session struct {
	mu    sync.RWMutex
	actor auth.Actor
	name  string
}

// NewSession starts a session for actor.
func NewSession(actor auth.Actor, name string) *Session {
	return &Session{actor: actor, name: name}
}

// Actor is the signed-in person.
func (s *Session) Actor() auth.Actor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.actor
}

// Name is the signed-in person's name.
func (s *Session) Name() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.name
}
