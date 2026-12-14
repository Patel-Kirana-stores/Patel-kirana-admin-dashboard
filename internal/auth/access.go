package auth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

// Field names in the setup and account forms.
const (
	FieldName     = "name"
	FieldLogin    = "login"
	FieldEmail    = "email"
	FieldPassword = "password"
	FieldConfirm  = "confirm"
	FieldCurrent  = "current"
)

// Access errors.
var (
	ErrSetupDone    = errors.New("auth: the owner login is already set up")
	ErrNotSetUp     = errors.New("auth: the owner login is not set up yet")
	ErrBadSignIn    = errors.New("auth: login ID or password is wrong")
	ErrOwnerMissing = errors.New("auth: the shop's owner record is missing")
)

// Login is the owner's sign-in, kept on this laptop only: never synced.
type Login struct {
	Person       ids.PersonID
	Login        string
	Email        string
	PasswordHash []byte
	// RecoveryHash is the recovery key's hash, empty until one is made;
	// RecoveryAt is when it was made (ADR 0014).
	RecoveryHash []byte
	RecoveryAt   time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// LoginChange writes the owner's login and, when Person is set, renames the
// owner (synced). The store writes both and the audit row in one
// transaction.
type LoginChange struct {
	Login  Login
	New    bool
	Person *PersonChange
	Audit  AuditEvent
}

// Store is what Access needs from local storage.
type Store interface {
	Owner(ctx context.Context, store ids.StoreID) (Person, error)
	OwnerLogin(ctx context.Context) (Login, error) // ErrNotSetUp when none
	SaveLogin(ctx context.Context, c LoginChange) error
	Failures(ctx context.Context, id ids.PersonID) (failures int, lockedUntil time.Time, err error)
	SetFailures(ctx context.Context, id ids.PersonID, failures int, lockedUntil time.Time) error
	ClearFailures(ctx context.Context, id ids.PersonID) error
	Audit(ctx context.Context, e AuditEvent) error
}

// Config identifies this laptop and supplies time, IDs, randomness and
// hash costs, so tests can fix all of them.
type Config struct {
	Store  ids.StoreID
	Device ids.DeviceID
	Now    func() time.Time
	NewID  func() ([16]byte, error)
	Rand   io.Reader
	Hash   HashParams
}

// Access is the owner's login (PRD F5).
type Access struct {
	cfg   Config
	store Store
}

// NewAccess returns the owner's access rules.
func NewAccess(store Store, cfg Config) (*Access, error) {
	if store == nil || cfg.Now == nil || cfg.NewID == nil || cfg.Rand == nil || cfg.Store.IsZero() || cfg.Device.IsZero() || cfg.Hash.Time == 0 {
		return nil, errors.New("auth: incomplete access config")
	}
	return &Access{cfg: cfg, store: store}, nil
}

// NeedsSetup reports whether the owner login is missing: the first run.
func (a *Access) NeedsSetup(ctx context.Context) (bool, error) {
	_, err := a.store.OwnerLogin(ctx)
	if errors.Is(err, ErrNotSetUp) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("read owner login: %w", err)
	}
	return false, nil
}

// SetupInput is the first run's form.
type SetupInput struct {
	Name     string
	Login    string
	Email    string
	Password string
	Confirm  string
}

// Setup names the owner and creates their login and first recovery key on
// the first run. The caller signs them in and shows the key once.
func (a *Access) Setup(ctx context.Context, in SetupInput) (Person, string, error) {
	need, err := a.NeedsSetup(ctx)
	if err != nil {
		return Person{}, "", err
	}
	if !need {
		return Person{}, "", ErrSetupDone
	}
	owner, err := a.store.Owner(ctx, a.cfg.Store)
	if err != nil {
		return Person{}, "", fmt.Errorf("find owner: %w", err)
	}
	var errs field.Errors
	name, err := field.Text(in.Name, MaxNameRunes, true)
	errs.Add(FieldName, err)
	login, err := NormalizeLogin(in.Login)
	errs.Add(FieldLogin, err)
	email, err := NormalizeEmail(in.Email)
	errs.Add(FieldEmail, err)
	addPasswordErrors(&errs, FieldPassword, in.Password, in.Confirm, login)
	if err := errs.Err(); err != nil {
		return Person{}, "", err
	}
	hash, err := HashSecret(in.Password, a.cfg.Hash, a.cfg.Rand)
	if err != nil {
		return Person{}, "", err
	}
	now := a.cfg.Now().UTC()
	owner.Name, owner.UpdatedAt = name, now
	// The setup event below covers the name; no separate rename row.
	rename, err := a.personChange(owner, now, false)
	if err != nil {
		return Person{}, "", err
	}
	c := LoginChange{
		Login: Login{Person: owner.ID, Login: login, Email: email, PasswordHash: hash, CreatedAt: now, UpdatedAt: now},
		New:   true, Person: rename,
	}
	key, err := a.newRecovery(&c.Login)
	if err != nil {
		return Person{}, "", err
	}
	if c.Audit, err = a.event(owner.ID, EventSetUp, ""); err != nil {
		return Person{}, "", err
	}
	if err := a.store.SaveLogin(ctx, c); err != nil {
		return Person{}, "", fmt.Errorf("save owner login: %w", err)
	}
	return owner, key, nil
}

// addPasswordErrors checks a new password and its confirmation.
func addPasswordErrors(errs *field.Errors, name, password, confirm, login string) {
	if err := CheckPassword(password, login); err != nil {
		errs.Add(name, err)
		return
	}
	if password != confirm {
		errs.Add(FieldConfirm, ErrPasswordMismatch)
	}
}

// SignIn checks the login ID and password and returns the owner. Wrong
// tries count towards the lockout, which survives restarts. A wrong login
// ID and a wrong password look the same from outside.
func (a *Access) SignIn(ctx context.Context, login, password string) (Person, error) {
	l, err := a.store.OwnerLogin(ctx)
	if err != nil {
		return Person{}, fmt.Errorf("read owner login: %w", err)
	}
	if err := a.checkLock(ctx, l.Person); err != nil {
		return Person{}, err
	}
	norm, _ := NormalizeLogin(login) //nolint:errcheck // a malformed login simply doesn't match
	ok, err := VerifySecret(l.PasswordHash, password)
	if err != nil {
		return Person{}, fmt.Errorf("verify password: %w", err)
	}
	if !ok || norm != l.Login {
		return Person{}, a.fail(ctx, l.Person)
	}
	if err := a.store.ClearFailures(ctx, l.Person); err != nil {
		return Person{}, fmt.Errorf("clear failures: %w", err)
	}
	owner, err := a.store.Owner(ctx, a.cfg.Store)
	if err != nil {
		return Person{}, fmt.Errorf("find owner: %w", err)
	}
	return owner, a.audit(ctx, owner.ID, EventSignedIn, "")
}

// Account is the owner's login details as Settings shows them.
type Account struct {
	Name  string
	Login string
	Email string
	// RecoveryAt is when the recovery key was made; zero when none was.
	RecoveryAt time.Time
}

// Account returns the owner's name, login ID and email.
func (a *Access) Account(ctx context.Context, actor Actor) (Account, error) {
	if err := actor.RequireOwner(); err != nil {
		return Account{}, err
	}
	l, err := a.store.OwnerLogin(ctx)
	if err != nil {
		return Account{}, fmt.Errorf("read owner login: %w", err)
	}
	owner, err := a.store.Owner(ctx, a.cfg.Store)
	if err != nil {
		return Account{}, fmt.Errorf("find owner: %w", err)
	}
	return Account{Name: owner.Name, Login: l.Login, Email: l.Email, RecoveryAt: l.RecoveryAt}, nil
}

// AccountInput changes the owner's name, login ID or email. Current is the
// password, needed for any change.
type AccountInput struct {
	Name    string
	Login   string
	Email   string
	Current string
}

// UpdateAccount saves a new name, login ID or email after checking the
// current password.
func (a *Access) UpdateAccount(ctx context.Context, actor Actor, in AccountInput) (Person, error) {
	l, owner, err := a.checkCurrent(ctx, actor, in.Current)
	if err != nil {
		return Person{}, err
	}
	var errs field.Errors
	name, err := field.Text(in.Name, MaxNameRunes, true)
	errs.Add(FieldName, err)
	login, err := NormalizeLogin(in.Login)
	errs.Add(FieldLogin, err)
	email, err := NormalizeEmail(in.Email)
	errs.Add(FieldEmail, err)
	if err := errs.Err(); err != nil {
		return Person{}, err
	}
	now := a.cfg.Now().UTC()
	c := LoginChange{Login: l}
	c.Login.Login, c.Login.Email, c.Login.UpdatedAt = login, email, now
	if name != owner.Name {
		owner.Name, owner.UpdatedAt = name, now
		if c.Person, err = a.personChange(owner, now, true); err != nil {
			return Person{}, err
		}
	}
	if c.Audit, err = a.event(owner.ID, EventAccountChanged, ""); err != nil {
		return Person{}, err
	}
	if err := a.store.SaveLogin(ctx, c); err != nil {
		return Person{}, fmt.Errorf("save account: %w", err)
	}
	return owner, nil
}

// ChangePassword sets a new password after checking the current one.
func (a *Access) ChangePassword(ctx context.Context, actor Actor, current, password, confirm string) error {
	l, owner, err := a.checkCurrent(ctx, actor, current)
	if err != nil {
		return err
	}
	var errs field.Errors
	addPasswordErrors(&errs, FieldPassword, password, confirm, l.Login)
	if errs.Err() == nil && password == current {
		errs.Add(FieldPassword, ErrPasswordSame)
	}
	if err := errs.Err(); err != nil {
		return err
	}
	return a.setPassword(ctx, l, owner.ID, password, EventPasswordChanged)
}

func (a *Access) setPassword(ctx context.Context, l Login, by ids.PersonID, password, event string) error {
	hash, err := HashSecret(password, a.cfg.Hash, a.cfg.Rand)
	if err != nil {
		return err
	}
	c := LoginChange{Login: l}
	c.Login.PasswordHash, c.Login.UpdatedAt = hash, a.cfg.Now().UTC()
	if c.Audit, err = a.event(by, event, ""); err != nil {
		return err
	}
	if err := a.store.SaveLogin(ctx, c); err != nil {
		return fmt.Errorf("save password: %w", err)
	}
	return nil
}

// checkCurrent confirms the owner's current password for a change. Wrong
// tries count towards the same lockout as signing in.
func (a *Access) checkCurrent(ctx context.Context, actor Actor, current string) (Login, Person, error) {
	if err := actor.RequireOwner(); err != nil {
		return Login{}, Person{}, err
	}
	l, err := a.store.OwnerLogin(ctx)
	if err != nil {
		return Login{}, Person{}, fmt.Errorf("read owner login: %w", err)
	}
	if err := a.checkLock(ctx, l.Person); err != nil {
		return Login{}, Person{}, err
	}
	ok, err := VerifySecret(l.PasswordHash, current)
	if err != nil {
		return Login{}, Person{}, fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		if ferr := a.fail(ctx, l.Person); !errors.Is(ferr, ErrBadSignIn) {
			return Login{}, Person{}, ferr
		}
		return Login{}, Person{}, field.Errors{{Field: FieldCurrent, Err: ErrWrongPassword}}
	}
	if err := a.store.ClearFailures(ctx, l.Person); err != nil {
		return Login{}, Person{}, fmt.Errorf("clear failures: %w", err)
	}
	owner, err := a.store.Owner(ctx, a.cfg.Store)
	if err != nil {
		return Login{}, Person{}, fmt.Errorf("find owner: %w", err)
	}
	return l, owner, nil
}

// Audit records a security event for the signed-in owner (sign out, a
// session that expired).
func (a *Access) Audit(ctx context.Context, person ids.PersonID, event string) error {
	return a.audit(ctx, person, event, "")
}

func (a *Access) checkLock(ctx context.Context, id ids.PersonID) error {
	_, until, err := a.store.Failures(ctx, id)
	if err != nil {
		return fmt.Errorf("read failures: %w", err)
	}
	if !until.IsZero() && a.cfg.Now().Before(until) {
		return &LockedError{Until: until}
	}
	return nil
}

// fail records a wrong password and returns ErrBadSignIn, or a LockedError
// when this failure starts a lockout.
func (a *Access) fail(ctx context.Context, id ids.PersonID) error {
	n, _, err := a.store.Failures(ctx, id)
	if err != nil {
		return fmt.Errorf("read failures: %w", err)
	}
	n++
	var until time.Time
	if d := LockFor(n); d > 0 {
		until = a.cfg.Now().Add(d)
	}
	if err := a.store.SetFailures(ctx, id, n, until); err != nil {
		return fmt.Errorf("record failure: %w", err)
	}
	if !until.IsZero() {
		if err := a.audit(ctx, id, EventSignInLocked, fmt.Sprintf("%d wrong passwords", n)); err != nil {
			return err
		}
		return &LockedError{Until: until}
	}
	if err := a.audit(ctx, id, EventSignInFailed, ""); err != nil {
		return err
	}
	return ErrBadSignIn
}

// personChange syncs the owner's new name. With audited false its Audit is
// empty and the store writes no audit row for it.
func (a *Access) personChange(p Person, now time.Time, audited bool) (*PersonChange, error) {
	op, err := a.cfg.NewID()
	if err != nil {
		return nil, fmt.Errorf("new op id: %w", err)
	}
	c := &PersonChange{Person: p, Op: ids.OpID(op), Device: a.cfg.Device}
	c.Person.UpdatedAt = now
	if audited {
		if c.Audit, err = a.event(p.ID, EventAccountChanged, "name"); err != nil {
			return nil, err
		}
	}
	return c, nil
}

func (a *Access) event(person ids.PersonID, event, detail string) (AuditEvent, error) {
	id, err := a.cfg.NewID()
	if err != nil {
		return AuditEvent{}, fmt.Errorf("new audit id: %w", err)
	}
	return AuditEvent{ID: ids.AuditID(id), StoreID: a.cfg.Store, At: a.cfg.Now().UTC(), Person: person, Event: event, Detail: detail}, nil
}

func (a *Access) audit(ctx context.Context, person ids.PersonID, event, detail string) error {
	e, err := a.event(person, event, detail)
	if err != nil {
		return err
	}
	if err := a.store.Audit(ctx, e); err != nil {
		return fmt.Errorf("write audit %s: %w", event, err)
	}
	return nil
}
