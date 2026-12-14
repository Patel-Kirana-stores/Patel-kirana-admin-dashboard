package services

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

// auditLimit caps the security log shown in Settings.
const auditLimit = 100

// AuditStore reads the security log and names the people in it.
type AuditStore interface {
	AuditLog(ctx context.Context, store ids.StoreID, limit int) ([]auth.AuditEvent, error)
	PeopleNames(ctx context.Context, store ids.StoreID) (map[ids.PersonID]string, error)
}

// Access is the sign-in screen's and Settings' account service.
type Access struct {
	access  *auth.Access
	store   AuditStore
	storeID ids.StoreID
	session *Session
	now     func() time.Time
	log     *slog.Logger
}

// NewAccess returns the Access service.
func NewAccess(access *auth.Access, store AuditStore, storeID ids.StoreID, session *Session, now func() time.Time, log *slog.Logger) *Access {
	return &Access{access: access, store: store, storeID: storeID, session: session, now: now, log: log}
}

// AccessState is what the app needs before showing anything: the first
// run, the sign-in screen, or the signed-in owner.
type AccessState struct {
	NeedsSetup bool `json:"needsSetup"`
	Me         *Me  `json:"me"`
	// Expired is true when the last session ended by age (15 days, or 7
	// days unused), so the sign-in screen can say why.
	Expired bool `json:"expired"`
	// HasRecoveryKey says whether "Forgot the password?" can offer the
	// recovery key form (ADR 0014).
	HasRecoveryKey bool `json:"hasRecoveryKey"`
}

// State returns the access state. It needs nobody signed in.
func (s *Access) State(ctx context.Context) (AccessState, error) {
	need, err := s.access.NeedsSetup(ctx)
	if err != nil {
		return AccessState{}, s.internal(ctx, "read setup state", err)
	}
	made, err := s.access.HasRecoveryKey(ctx)
	if err != nil {
		return AccessState{}, s.internal(ctx, "read recovery key", err)
	}
	st := AccessState{NeedsSetup: need, HasRecoveryKey: !made.IsZero()}
	if a, err := s.session.Actor(); err == nil {
		st.Me = &Me{ID: a.Person.String(), Name: s.session.Name(), Role: a.Role}
	}
	// Read after Actor, which may have just ended an old session.
	st.Expired = st.Me == nil && s.session.Expired()
	return st, nil
}

// SetupForm is the first run's form.
type SetupForm struct {
	Name     string `json:"name"`
	Login    string `json:"login"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Confirm  string `json:"confirm"`
}

// Welcome is the signed-in owner and the recovery key to show them once.
type Welcome struct {
	Me          Me     `json:"me"`
	RecoveryKey string `json:"recoveryKey"`
}

// Setup creates the owner's login and first recovery key on the first run
// and signs them in.
func (s *Access) Setup(ctx context.Context, f SetupForm) (Welcome, error) {
	p, key, err := s.access.Setup(ctx, auth.SetupInput{Name: f.Name, Login: f.Login, Email: f.Email, Password: f.Password, Confirm: f.Confirm})
	if err != nil {
		return Welcome{}, s.mapErr(ctx, "set up owner login", err)
	}
	if err := s.session.Start(ctx, p); err != nil {
		return Welcome{}, s.internal(ctx, "start session", err)
	}
	s.log.InfoContext(ctx, "owner login set up")
	return Welcome{Me: meOf(p), RecoveryKey: key}, nil
}

// RecoverForm is the forgot-password form.
type RecoverForm struct {
	Key      string `json:"key"`
	Password string `json:"password"`
	Confirm  string `json:"confirm"`
}

// Recover sets a new password with the recovery key and signs the owner
// in. The key is used up; the next one comes back to show once.
func (s *Access) Recover(ctx context.Context, f RecoverForm) (Welcome, error) {
	p, key, err := s.access.Recover(ctx, auth.RecoverInput{Key: f.Key, Password: f.Password, Confirm: f.Confirm})
	if err != nil {
		s.log.WarnContext(ctx, "password reset refused", "reason", refusal(err))
		return Welcome{}, s.mapErr(ctx, "reset password", err)
	}
	if err := s.session.Start(ctx, p); err != nil {
		return Welcome{}, s.internal(ctx, "start session", err)
	}
	s.log.InfoContext(ctx, "password reset with the recovery key")
	return Welcome{Me: meOf(p), RecoveryKey: key}, nil
}

// MakeRecoveryKey replaces the recovery key after checking the password.
func (s *Access) MakeRecoveryKey(ctx context.Context, current string) (string, error) {
	a, err := s.actor()
	if err != nil {
		return "", err
	}
	key, err := s.access.MakeRecoveryKey(ctx, a, current)
	if err != nil {
		return "", s.mapErr(ctx, "make recovery key", err)
	}
	s.log.InfoContext(ctx, "recovery key made")
	return key, nil
}

// SignIn checks the login ID and password and starts a session.
func (s *Access) SignIn(ctx context.Context, login, password string) (Me, error) {
	p, err := s.access.SignIn(ctx, login, password)
	if err != nil {
		s.log.WarnContext(ctx, "sign-in refused", "reason", refusal(err))
		return Me{}, s.mapErr(ctx, "sign in", err)
	}
	if err := s.session.Start(ctx, p); err != nil {
		return Me{}, s.internal(ctx, "start session", err)
	}
	s.log.InfoContext(ctx, "signed in")
	return meOf(p), nil
}

func refusal(err error) string {
	var le *auth.LockedError
	switch {
	case errors.As(err, &le):
		return "locked"
	case errors.Is(err, auth.ErrBadSignIn):
		return "wrong login or password"
	case errors.As(err, new(field.Errors)):
		return "form"
	default:
		return "error"
	}
}

// SignOut ends the session (the Sign out button or Ctrl+L).
func (s *Access) SignOut(ctx context.Context) error {
	a, err := s.session.Actor()
	if err != nil {
		return nil // already signed out: nothing to do
	}
	if err := s.session.End(ctx); err != nil {
		return s.internal(ctx, "sign out", err)
	}
	if err := s.access.Audit(ctx, a.Person, auth.EventSignedOut); err != nil {
		s.log.ErrorContext(ctx, "audit sign out", "err", err)
	}
	s.log.InfoContext(ctx, "signed out")
	return nil
}

// AccountView is the owner's login as Settings shows it.
type AccountView struct {
	Name           string `json:"name"`
	Login          string `json:"login"`
	Email          string `json:"email"`
	SessionStarted string `json:"sessionStarted"` // RFC 3339, UTC
	SessionEnds    string `json:"sessionEnds"`    // the 15-day limit
	RecoveryMade   string `json:"recoveryMade"`   // RFC 3339; "" when no key was made
}

// Account returns the owner's name, login ID and email.
func (s *Access) Account(ctx context.Context) (AccountView, error) {
	a, err := s.actor()
	if err != nil {
		return AccountView{}, err
	}
	acc, err := s.access.Account(ctx, a)
	if err != nil {
		return AccountView{}, s.mapErr(ctx, "read account", err)
	}
	started, _ := s.session.Times()
	return AccountView{
		Name: acc.Name, Login: acc.Login, Email: acc.Email,
		SessionStarted: started.UTC().Format(time.RFC3339),
		SessionEnds:    started.Add(auth.SessionMaxAge).UTC().Format(time.RFC3339),
		RecoveryMade:   rfc3339OrEmpty(acc.RecoveryAt),
	}, nil
}

// AccountForm changes the owner's name, login ID or email.
type AccountForm struct {
	Name    string `json:"name"`
	Login   string `json:"login"`
	Email   string `json:"email"`
	Current string `json:"current"`
}

// UpdateAccount saves the account form after checking the password.
func (s *Access) UpdateAccount(ctx context.Context, f AccountForm) (AccountView, error) {
	a, err := s.actor()
	if err != nil {
		return AccountView{}, err
	}
	p, err := s.access.UpdateAccount(ctx, a, auth.AccountInput{Name: f.Name, Login: f.Login, Email: f.Email, Current: f.Current})
	if err != nil {
		return AccountView{}, s.mapErr(ctx, "update account", err)
	}
	s.session.Rename(p)
	return s.Account(ctx)
}

// PasswordForm changes the password.
type PasswordForm struct {
	Current  string `json:"current"`
	Password string `json:"password"`
	Confirm  string `json:"confirm"`
}

// ChangePassword sets a new password after checking the current one.
func (s *Access) ChangePassword(ctx context.Context, f PasswordForm) error {
	a, err := s.actor()
	if err != nil {
		return err
	}
	if err := s.access.ChangePassword(ctx, a, f.Current, f.Password, f.Confirm); err != nil {
		return s.mapErr(ctx, "change password", err)
	}
	s.log.InfoContext(ctx, "password changed")
	return nil
}

// AuditRow is one line of the security log.
type AuditRow struct {
	At     string `json:"at"`
	Who    string `json:"who"`
	Event  string `json:"event"`
	Detail string `json:"detail"`
}

// Audit returns the newest security events.
func (s *Access) Audit(ctx context.Context) ([]AuditRow, error) {
	if _, err := s.actor(); err != nil {
		return nil, err
	}
	events, err := s.store.AuditLog(ctx, s.storeID, auditLimit)
	if err != nil {
		return nil, s.internal(ctx, "read audit log", err)
	}
	names, err := s.store.PeopleNames(ctx, s.storeID)
	if err != nil {
		return nil, s.internal(ctx, "read people", err)
	}
	out := make([]AuditRow, len(events))
	for i, e := range events {
		out[i] = AuditRow{At: e.At.UTC().Format(time.RFC3339), Who: names[e.Person], Event: e.Event, Detail: e.Detail}
	}
	return out, nil
}

func rfc3339OrEmpty(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func meOf(p auth.Person) Me { return Me{ID: p.ID.String(), Name: p.Name, Role: auth.RoleOwner} }

func (s *Access) actor() (auth.Actor, error) {
	a, err := s.session.Actor()
	if err != nil {
		return auth.Actor{}, &Error{Code: CodeLocked, err: err}
	}
	return a, nil
}

func (s *Access) mapErr(ctx context.Context, what string, err error) error {
	return mapErr(ctx, s.log, s.now(), what, err)
}

func (s *Access) internal(ctx context.Context, what string, err error) error {
	return internalErr(ctx, s.log, what, err)
}
