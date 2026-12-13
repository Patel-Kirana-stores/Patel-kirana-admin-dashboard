// Package auth is who may use the app: the shop owner's login and password,
// the session rules and the permission checks the engine enforces (never
// only the UI). Since December 2026 the app has one owner and no helpers
// (ADR 0007); the helper role stays readable for data written earlier.
package auth

import (
	"errors"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

// Role is what a person may do in the shop.
type Role string

// Roles from PRD §3.
const (
	RoleOwner  Role = "owner"
	RoleHelper Role = "helper"
)

// ErrForbidden is returned when a person's role doesn't allow an action.
var ErrForbidden = errors.New("auth: not allowed for this role")

// Valid reports whether r is a known role.
func (r Role) Valid() bool {
	return r == RoleOwner || r == RoleHelper
}

// RequireOwner returns ErrForbidden unless r is the owner role.
func RequireOwner(r Role) error {
	if r != RoleOwner {
		return ErrForbidden
	}
	return nil
}

// Actor is the signed-in person doing something, as the engine sees them.
type Actor struct {
	Person ids.PersonID
	Role   Role
}

// RequireOwner returns ErrForbidden unless the actor is the owner.
func (a Actor) RequireOwner() error { return RequireOwner(a.Role) }
