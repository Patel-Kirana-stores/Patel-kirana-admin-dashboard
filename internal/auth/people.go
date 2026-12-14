package auth

import (
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

// MaxNameRunes caps a person's name.
const MaxNameRunes = 40

// Audit events (AGENTS.md §10).
const (
	EventSetUp           = "owner_set_up"
	EventSignedIn        = "signed_in"
	EventSignInFailed    = "sign_in_failed"
	EventSignInLocked    = "sign_in_locked"
	EventSignedOut       = "signed_out"
	EventSessionExpired  = "session_expired"
	EventPasswordChanged = "password_changed"
	EventAccountChanged  = "account_changed"
	EventPasswordReset   = "password_reset"
	EventRecoveryKeyMade = "recovery_key_made"
)

// Person is someone entries are recorded against: the owner. Rows written
// before December 2026 may also hold helpers.
type Person struct {
	ID        ids.PersonID
	StoreID   ids.StoreID
	Name      string
	Role      Role
	Active    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// AuditEvent is one row of the audit log.
type AuditEvent struct {
	ID      ids.AuditID
	StoreID ids.StoreID
	At      time.Time
	Person  ids.PersonID // zero when nobody is signed in
	Event   string
	Detail  string // never a password, phone number or amount typed by a customer
}

// PersonChange is one update of a person, synced through the outbox. The
// store saves it, its outbox operation and its audit row in one
// transaction.
type PersonChange struct {
	Person Person
	Op     ids.OpID
	Device ids.DeviceID
	Audit  AuditEvent
}
