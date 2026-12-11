package auth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

// MaxNameRunes caps a person's name.
const MaxNameRunes = 40

// Field names in person and PIN forms.
const (
	FieldName    = "name"
	FieldRole    = "role"
	FieldPIN     = "pin"
	FieldConfirm = "confirm"
	FieldCurrent = "current"
)

// People errors.
var (
	ErrPersonNotFound = errors.New("auth: person not found")
	ErrInactive       = errors.New("auth: person is not active")
	ErrNameTaken      = errors.New("auth: someone active already has this name")
	ErrLastOwner      = errors.New("auth: the shop needs at least one active owner")
	ErrSelf           = errors.New("auth: you can't remove yourself")
	ErrSetupDone      = errors.New("auth: the owner PIN is already set")
	ErrRoleInvalid    = errors.New("auth: unknown role")
)

// Audit events (AGENTS.md §10).
const (
	EventPINFailed     = "pin_failed"
	EventPINLocked     = "pin_locked"
	EventUnlocked      = "unlocked"
	EventPINSet        = "pin_set"
	EventPersonAdded   = "person_added"
	EventPersonChanged = "person_changed"
	EventPersonRemoved = "person_removed"
	EventPersonBack    = "person_reactivated"
	EventApproved      = "owner_approved"
)

// Person is someone who can unlock the app.
type Person struct {
	ID        ids.PersonID
	StoreID   ids.StoreID
	Name      string
	Role      Role
	Active    bool
	HasPIN    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// StoredPerson is a person with their PIN hash, as the store holds them.
type StoredPerson struct {
	Person
	PINHash []byte
}

// AuditEvent is one row of the audit log.
type AuditEvent struct {
	ID      ids.AuditID
	StoreID ids.StoreID
	At      time.Time
	Person  ids.PersonID // zero when nobody is signed in
	Event   string
	Detail  string // never a PIN, phone number or amount typed by a customer
}

// PersonChange is one write of a person: insert when New, otherwise update.
// The store saves the person, its outbox operation and the audit row in
// one transaction. A non-nil PINHash also sets the PIN.
type PersonChange struct {
	Person  Person
	New     bool
	PINHash []byte
	Op      ids.OpID
	Device  ids.DeviceID
	Audit   AuditEvent
}

// PeopleStore is what People needs from local storage.
type PeopleStore interface {
	People(ctx context.Context, store ids.StoreID) ([]StoredPerson, error)
	SavePerson(ctx context.Context, c PersonChange) error
	PINFailures(ctx context.Context, id ids.PersonID) (failures int, lockedUntil time.Time, err error)
	SetPINFailures(ctx context.Context, id ids.PersonID, failures int, lockedUntil time.Time) error
	ClearPINFailures(ctx context.Context, id ids.PersonID) error
	Audit(ctx context.Context, e AuditEvent) error
}

// PeopleConfig identifies this laptop and supplies time, IDs, randomness
// and hash costs, so tests can fix all of them.
type PeopleConfig struct {
	Store  ids.StoreID
	Device ids.DeviceID
	Now    func() time.Time
	NewID  func() ([16]byte, error)
	Rand   io.Reader
	Hash   HashParams
}

// People manages owners and helpers and their PINs (PRD F5).
type People struct {
	cfg   PeopleConfig
	store PeopleStore
}

// NewPeople returns the people manager.
func NewPeople(store PeopleStore, cfg PeopleConfig) (*People, error) {
	if cfg.Now == nil || cfg.NewID == nil || cfg.Rand == nil || cfg.Store.IsZero() || cfg.Device.IsZero() || cfg.Hash.Time == 0 {
		return nil, errors.New("auth: incomplete people config")
	}
	return &People{cfg: cfg, store: store}, nil
}

// List returns everyone, active or not, in the order they were added.
func (p *People) List(ctx context.Context) ([]Person, error) {
	all, err := p.store.People(ctx, p.cfg.Store)
	if err != nil {
		return nil, fmt.Errorf("list people: %w", err)
	}
	out := make([]Person, len(all))
	for i := range all {
		out[i] = all[i].Person
	}
	return out, nil
}

// NeedsSetup reports whether no active owner has a PIN yet: the first run.
func (p *People) NeedsSetup(ctx context.Context) (bool, error) {
	all, err := p.store.People(ctx, p.cfg.Store)
	if err != nil {
		return false, fmt.Errorf("list people: %w", err)
	}
	for i := range all {
		if all[i].Active && all[i].Role == RoleOwner && all[i].HasPIN {
			return false, nil
		}
	}
	return true, nil
}

// SetupOwner names the first owner and sets their PIN on the first run, and
// returns them signed in.
func (p *People) SetupOwner(ctx context.Context, name, pin, confirm string) (Person, error) {
	need, err := p.NeedsSetup(ctx)
	if err != nil {
		return Person{}, err
	}
	if !need {
		return Person{}, ErrSetupDone
	}
	all, err := p.store.People(ctx, p.cfg.Store)
	if err != nil {
		return Person{}, fmt.Errorf("list people: %w", err)
	}
	owner, ok := firstActiveOwner(all)
	if !ok {
		return Person{}, ErrLastOwner
	}
	var errs field.Errors
	clean, nameErr := field.Text(name, MaxNameRunes, true)
	errs.Add(FieldName, nameErr)
	addPINErrors(&errs, pin, confirm)
	if err := errs.Err(); err != nil {
		return Person{}, err
	}
	owner.Name = clean
	hash, err := HashPIN(pin, p.cfg.Hash, p.cfg.Rand)
	if err != nil {
		return Person{}, err
	}
	if err := p.save(ctx, owner.Person, false, hash, owner.ID, EventPINSet, "first owner PIN"); err != nil {
		return Person{}, err
	}
	owner.HasPIN = true
	return owner.Person, nil
}

func firstActiveOwner(all []StoredPerson) (StoredPerson, bool) {
	for i := range all {
		if all[i].Active && all[i].Role == RoleOwner {
			return all[i], true
		}
	}
	return StoredPerson{}, false
}

func addPINErrors(errs *field.Errors, pin, confirm string) {
	if err := CheckPIN(pin); err != nil {
		errs.Add(FieldPIN, err)
		return
	}
	if pin != confirm {
		errs.Add(FieldConfirm, ErrPINMismatch)
	}
}

// Unlock checks a person's PIN and returns them as the actor. Wrong PINs
// count towards the lockout, which survives restarts.
func (p *People) Unlock(ctx context.Context, id ids.PersonID, pin string) (Person, error) {
	person, err := p.find(ctx, id)
	if err != nil {
		return Person{}, err
	}
	if !person.Active {
		return Person{}, ErrInactive
	}
	if !person.HasPIN {
		return Person{}, ErrNoPIN
	}
	if err := p.checkLock(ctx, id); err != nil {
		return Person{}, err
	}
	ok, err := VerifyPIN(person.PINHash, pin)
	if err != nil {
		return Person{}, fmt.Errorf("verify PIN: %w", err)
	}
	if !ok {
		return Person{}, p.fail(ctx, id)
	}
	if err := p.store.ClearPINFailures(ctx, id); err != nil {
		return Person{}, fmt.Errorf("clear PIN failures: %w", err)
	}
	return person.Person, p.audit(ctx, id, EventUnlocked, "")
}

// ApproveAsOwner checks pin against every active owner, for an owner
// approving a helper's request at the counter (DESIGN.md §6.5). Wrong PINs
// count against every owner tried.
func (p *People) ApproveAsOwner(ctx context.Context, pin, what string) (Person, error) {
	all, err := p.store.People(ctx, p.cfg.Store)
	if err != nil {
		return Person{}, fmt.Errorf("list people: %w", err)
	}
	var (
		tried  []ids.PersonID
		locked *LockedError
	)
	for i := range all {
		o := &all[i]
		if !o.Active || o.Role != RoleOwner || !o.HasPIN {
			continue
		}
		if err := p.checkLock(ctx, o.ID); err != nil {
			if le := (*LockedError)(nil); errors.As(err, &le) && (locked == nil || le.Until.Before(locked.Until)) {
				locked = le
				continue
			}
			return Person{}, err
		}
		ok, err := VerifyPIN(o.PINHash, pin)
		if err != nil {
			return Person{}, fmt.Errorf("verify PIN: %w", err)
		}
		if ok {
			if err := p.store.ClearPINFailures(ctx, o.ID); err != nil {
				return Person{}, fmt.Errorf("clear PIN failures: %w", err)
			}
			return o.Person, p.audit(ctx, o.ID, EventApproved, what)
		}
		tried = append(tried, o.ID)
	}
	if len(tried) == 0 && locked != nil {
		return Person{}, locked
	}
	var failErr error
	for _, id := range tried {
		failErr = p.fail(ctx, id)
	}
	if failErr == nil {
		return Person{}, ErrWrongPIN
	}
	return Person{}, failErr
}

func (p *People) checkLock(ctx context.Context, id ids.PersonID) error {
	_, until, err := p.store.PINFailures(ctx, id)
	if err != nil {
		return fmt.Errorf("read PIN failures: %w", err)
	}
	if !until.IsZero() && p.cfg.Now().Before(until) {
		return &LockedError{Until: until}
	}
	return nil
}

// fail records a wrong PIN and returns ErrWrongPIN, or a LockedError when
// this failure starts a lockout.
func (p *People) fail(ctx context.Context, id ids.PersonID) error {
	n, _, err := p.store.PINFailures(ctx, id)
	if err != nil {
		return fmt.Errorf("read PIN failures: %w", err)
	}
	n++
	var until time.Time
	if d := LockFor(n); d > 0 {
		until = p.cfg.Now().Add(d)
	}
	if err := p.store.SetPINFailures(ctx, id, n, until); err != nil {
		return fmt.Errorf("record PIN failure: %w", err)
	}
	if !until.IsZero() {
		if err := p.audit(ctx, id, EventPINLocked, fmt.Sprintf("%d wrong PINs", n)); err != nil {
			return err
		}
		return &LockedError{Until: until}
	}
	if err := p.audit(ctx, id, EventPINFailed, ""); err != nil {
		return err
	}
	return ErrWrongPIN
}

func (p *People) find(ctx context.Context, id ids.PersonID) (StoredPerson, error) {
	all, err := p.store.People(ctx, p.cfg.Store)
	if err != nil {
		return StoredPerson{}, fmt.Errorf("list people: %w", err)
	}
	for i := range all {
		if all[i].ID == id {
			return all[i], nil
		}
	}
	return StoredPerson{}, ErrPersonNotFound
}

func (p *People) audit(ctx context.Context, person ids.PersonID, event, detail string) error {
	id, err := p.cfg.NewID()
	if err != nil {
		return fmt.Errorf("new audit id: %w", err)
	}
	if err := p.store.Audit(ctx, AuditEvent{
		ID: ids.AuditID(id), StoreID: p.cfg.Store, At: p.cfg.Now().UTC(), Person: person, Event: event, Detail: detail,
	}); err != nil {
		return fmt.Errorf("write audit %s: %w", event, err)
	}
	return nil
}

// save writes one person change with its outbox op and audit row.
func (p *People) save(ctx context.Context, person Person, isNew bool, hash []byte, by ids.PersonID, event, detail string) error {
	op, err := p.cfg.NewID()
	if err != nil {
		return fmt.Errorf("new op id: %w", err)
	}
	aid, err := p.cfg.NewID()
	if err != nil {
		return fmt.Errorf("new audit id: %w", err)
	}
	now := p.cfg.Now().UTC()
	person.UpdatedAt = now
	if isNew {
		person.CreatedAt = now
	}
	if err := p.store.SavePerson(ctx, PersonChange{
		Person: person, New: isNew, PINHash: hash, Op: ids.OpID(op), Device: p.cfg.Device,
		Audit: AuditEvent{ID: ids.AuditID(aid), StoreID: p.cfg.Store, At: now, Person: by, Event: event, Detail: detail},
	}); err != nil {
		return fmt.Errorf("save person %s: %w", person.ID, err)
	}
	return nil
}

// sameName compares names the way people read them.
func sameName(a, b string) bool { return strings.EqualFold(a, b) }
