package services

import (
	"context"
	"log/slog"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

// auditLimit caps the security log shown in Settings.
const auditLimit = 100

// AuditStore reads the security log.
type AuditStore interface {
	AuditLog(ctx context.Context, store ids.StoreID, limit int) ([]auth.AuditEvent, error)
}

// People is the unlock screen's and Settings' people service.
type People struct {
	people  *auth.People
	audit   AuditStore
	storeID ids.StoreID
	session *Session
	now     func() time.Time
	log     *slog.Logger
}

// NewPeople returns the People service.
func NewPeople(people *auth.People, audit AuditStore, storeID ids.StoreID, session *Session, now func() time.Time, log *slog.Logger) *People {
	return &People{people: people, audit: audit, storeID: storeID, session: session, now: now, log: log}
}

// PersonPick is someone on the unlock screen's picker.
type PersonPick struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Role   auth.Role `json:"role"`
	HasPIN bool      `json:"hasPin"`
}

// LockState is what the unlock screen needs: whether this is the first
// run, who can unlock, and who is signed in (if anyone).
type LockState struct {
	NeedsSetup bool         `json:"needsSetup"`
	People     []PersonPick `json:"people"`
	Me         *Me          `json:"me"`
	AutoLock   int          `json:"autoLock"` // minutes
}

// State returns the lock state. It needs nobody signed in.
func (p *People) State(ctx context.Context) (LockState, error) {
	need, err := p.people.NeedsSetup(ctx)
	if err != nil {
		return LockState{}, p.internal(ctx, "read setup state", err)
	}
	all, err := p.people.List(ctx)
	if err != nil {
		return LockState{}, p.internal(ctx, "list people", err)
	}
	st := LockState{NeedsSetup: need, People: []PersonPick{}, AutoLock: int(p.session.Idle() / time.Minute)}
	for i := range all {
		if all[i].Active && all[i].HasPIN {
			st.People = append(st.People, PersonPick{ID: all[i].ID.String(), Name: all[i].Name, Role: all[i].Role, HasPIN: true})
		}
	}
	if a, err := p.session.Actor(); err == nil {
		st.Me = &Me{Name: p.session.Name(), Role: a.Role, ID: a.Person.String()}
	}
	return st, nil
}

// SetupForm is the first run's owner name and PIN.
type SetupForm struct {
	Name    string `json:"name"`
	PIN     string `json:"pin"`
	Confirm string `json:"confirm"`
}

// Setup names the owner and sets their PIN on the first run, and signs
// them in.
func (p *People) Setup(ctx context.Context, f SetupForm) (Me, error) {
	person, err := p.people.SetupOwner(ctx, f.Name, f.PIN, f.Confirm)
	if err != nil {
		return Me{}, p.mapErr(ctx, "set up owner", err)
	}
	p.session.Unlock(person)
	p.log.InfoContext(ctx, "owner PIN set up")
	return meOf(person), nil
}

// Unlock signs a person in with their PIN.
func (p *People) Unlock(ctx context.Context, personID, pin string) (Me, error) {
	id, err := ids.Parse[ids.PersonID](personID)
	if err != nil {
		return Me{}, fail(CodeNotFound, err)
	}
	person, err := p.people.Unlock(ctx, id, pin)
	if err != nil {
		p.log.WarnContext(ctx, "unlock refused", "person", personID, "reason", unlockReason(err))
		return Me{}, p.mapErr(ctx, "unlock", err)
	}
	p.session.Unlock(person)
	p.log.InfoContext(ctx, "unlocked", "person", personID, "role", string(person.Role))
	return meOf(person), nil
}

func unlockReason(err error) string {
	if e := domainError(err, time.Time{}); e != nil {
		if e.Rule != "" {
			return e.Rule
		}
		return string(e.Code)
	}
	return "error"
}

// Lock signs the person out (Ctrl+L, the Lock button, or the idle timer).
func (p *People) Lock(ctx context.Context) {
	p.session.Lock()
	p.log.InfoContext(ctx, "locked")
}

// PersonRow is one person in Settings.
type PersonRow struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Role   auth.Role `json:"role"`
	Active bool      `json:"active"`
	HasPIN bool      `json:"hasPin"`
	IsMe   bool      `json:"isMe"`
}

// List returns everyone, for Settings. Owner only.
func (p *People) List(ctx context.Context) ([]PersonRow, error) {
	actor, err := p.owner()
	if err != nil {
		return nil, err
	}
	all, err := p.people.List(ctx)
	if err != nil {
		return nil, p.internal(ctx, "list people", err)
	}
	out := make([]PersonRow, len(all))
	for i := range all {
		x := &all[i]
		out[i] = PersonRow{ID: x.ID.String(), Name: x.Name, Role: x.Role, Active: x.Active, HasPIN: x.HasPIN, IsMe: x.ID == actor.Person}
	}
	return out, nil
}

// PersonForm adds a person.
type PersonForm struct {
	Name    string    `json:"name"`
	Role    auth.Role `json:"role"`
	PIN     string    `json:"pin"`
	Confirm string    `json:"confirm"`
}

// Add adds a helper or owner with a PIN. Owner only.
func (p *People) Add(ctx context.Context, f PersonForm) ([]PersonRow, error) {
	actor, err := p.actor()
	if err != nil {
		return nil, err
	}
	if _, err := p.people.Add(ctx, actor, auth.PersonInput{Name: f.Name, Role: f.Role, PIN: f.PIN, Confirm: f.Confirm}); err != nil {
		return nil, p.mapErr(ctx, "add person", err)
	}
	return p.List(ctx)
}

// Update renames a person or changes their role. Owner only.
func (p *People) Update(ctx context.Context, id, name string, role auth.Role) ([]PersonRow, error) {
	actor, pid, err := p.actorAnd(id)
	if err != nil {
		return nil, err
	}
	person, err := p.people.Rename(ctx, actor, pid, name, role)
	if err != nil {
		return nil, p.mapErr(ctx, "update person", err)
	}
	p.session.Rename(person)
	return p.List(ctx)
}

// SetActive removes a person or brings them back. Owner only.
func (p *People) SetActive(ctx context.Context, id string, active bool) ([]PersonRow, error) {
	actor, pid, err := p.actorAnd(id)
	if err != nil {
		return nil, err
	}
	if _, err := p.people.SetActive(ctx, actor, pid, active); err != nil {
		return nil, p.mapErr(ctx, "set person active", err)
	}
	return p.List(ctx)
}

// PINForm changes a PIN. Current is needed only for your own PIN.
type PINForm struct {
	PersonID string `json:"personId"`
	Current  string `json:"current"`
	PIN      string `json:"pin"`
	Confirm  string `json:"confirm"`
}

// ChangePIN sets a new PIN: the owner for anyone, anyone for themselves.
func (p *People) ChangePIN(ctx context.Context, f PINForm) error {
	actor, pid, err := p.actorAnd(f.PersonID)
	if err != nil {
		return err
	}
	if err := p.people.ChangePIN(ctx, actor, pid, f.Current, f.PIN, f.Confirm); err != nil {
		return p.mapErr(ctx, "change PIN", err)
	}
	return nil
}

// AuditRow is one line of the security log.
type AuditRow struct {
	At     string `json:"at"`
	Who    string `json:"who"`
	Event  string `json:"event"`
	Detail string `json:"detail"`
}

// Audit returns the newest security events. Owner only.
func (p *People) Audit(ctx context.Context) ([]AuditRow, error) {
	if _, err := p.owner(); err != nil {
		return nil, err
	}
	events, err := p.audit.AuditLog(ctx, p.storeID, auditLimit)
	if err != nil {
		return nil, p.internal(ctx, "read audit log", err)
	}
	all, err := p.people.List(ctx)
	if err != nil {
		return nil, p.internal(ctx, "list people", err)
	}
	names := make(map[ids.PersonID]string, len(all))
	for i := range all {
		names[all[i].ID] = all[i].Name
	}
	out := make([]AuditRow, len(events))
	for i, e := range events {
		out[i] = AuditRow{At: e.At.UTC().Format(time.RFC3339), Who: names[e.Person], Event: e.Event, Detail: e.Detail}
	}
	return out, nil
}

func meOf(p auth.Person) Me { return Me{ID: p.ID.String(), Name: p.Name, Role: p.Role} }

func (p *People) actor() (auth.Actor, error) {
	a, err := p.session.Actor()
	if err != nil {
		return auth.Actor{}, &Error{Code: CodeLocked, err: err}
	}
	return a, nil
}

func (p *People) owner() (auth.Actor, error) {
	a, err := p.actor()
	if err != nil {
		return auth.Actor{}, err
	}
	if err := a.RequireOwner(); err != nil {
		return auth.Actor{}, fail(CodeForbidden, err)
	}
	return a, nil
}

func (p *People) actorAnd(id string) (auth.Actor, ids.PersonID, error) {
	a, err := p.actor()
	if err != nil {
		return auth.Actor{}, ids.PersonID{}, err
	}
	pid, err := ids.Parse[ids.PersonID](id)
	if err != nil {
		return auth.Actor{}, ids.PersonID{}, fail(CodeNotFound, err)
	}
	return a, pid, nil
}

func (p *People) mapErr(ctx context.Context, what string, err error) error {
	return mapErr(ctx, p.log, p.now(), what, err)
}

func (p *People) internal(ctx context.Context, what string, err error) error {
	return internalErr(ctx, p.log, what, err)
}
