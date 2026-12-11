package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

// PersonInput is a new helper or owner as the owner types them.
type PersonInput struct {
	Name    string
	Role    Role
	PIN     string
	Confirm string
}

// Add creates a person with a PIN. Only the owner may add people.
func (p *People) Add(ctx context.Context, actor Actor, in PersonInput) (Person, error) {
	if err := actor.RequireOwner(); err != nil {
		return Person{}, err
	}
	all, err := p.store.People(ctx, p.cfg.Store)
	if err != nil {
		return Person{}, fmt.Errorf("list people: %w", err)
	}
	var errs field.Errors
	name, nameErr := field.Text(in.Name, MaxNameRunes, true)
	if nameErr == nil && nameTaken(all, name, ids.PersonID{}) {
		nameErr = ErrNameTaken
	}
	errs.Add(FieldName, nameErr)
	if !in.Role.Valid() {
		errs.Add(FieldRole, ErrRoleInvalid)
	}
	addPINErrors(&errs, in.PIN, in.Confirm)
	if err := errs.Err(); err != nil {
		return Person{}, err
	}
	raw, err := p.cfg.NewID()
	if err != nil {
		return Person{}, fmt.Errorf("new person id: %w", err)
	}
	hash, err := HashPIN(in.PIN, p.cfg.Hash, p.cfg.Rand)
	if err != nil {
		return Person{}, err
	}
	person := Person{ID: ids.PersonID(raw), StoreID: p.cfg.Store, Name: name, Role: in.Role, Active: true, HasPIN: true}
	if err := p.save(ctx, person, true, hash, actor.Person, EventPersonAdded, string(in.Role)); err != nil {
		return Person{}, err
	}
	return p.reload(ctx, person.ID)
}

// Rename changes a person's name and role. Only the owner may, and the
// shop always keeps one active owner.
func (p *People) Rename(ctx context.Context, actor Actor, id ids.PersonID, name string, role Role) (Person, error) {
	if err := actor.RequireOwner(); err != nil {
		return Person{}, err
	}
	all, err := p.store.People(ctx, p.cfg.Store)
	if err != nil {
		return Person{}, fmt.Errorf("list people: %w", err)
	}
	target, ok := findIn(all, id)
	if !ok {
		return Person{}, ErrPersonNotFound
	}
	var errs field.Errors
	clean, nameErr := field.Text(name, MaxNameRunes, true)
	if nameErr == nil && target.Active && nameTaken(all, clean, id) {
		nameErr = ErrNameTaken
	}
	errs.Add(FieldName, nameErr)
	if !role.Valid() {
		errs.Add(FieldRole, ErrRoleInvalid)
	} else if target.Role == RoleOwner && role != RoleOwner && target.Active && activeOwners(all) == 1 {
		errs.Add(FieldRole, ErrLastOwner)
	}
	if err := errs.Err(); err != nil {
		return Person{}, err
	}
	target.Name, target.Role = clean, role
	if err := p.save(ctx, target.Person, false, nil, actor.Person, EventPersonChanged, string(role)); err != nil {
		return Person{}, err
	}
	return p.reload(ctx, id)
}

// SetActive removes a person (they can no longer unlock) or brings them
// back. Nobody is deleted: their name stays on the entries they made.
func (p *People) SetActive(ctx context.Context, actor Actor, id ids.PersonID, active bool) (Person, error) {
	if err := actor.RequireOwner(); err != nil {
		return Person{}, err
	}
	all, err := p.store.People(ctx, p.cfg.Store)
	if err != nil {
		return Person{}, fmt.Errorf("list people: %w", err)
	}
	target, ok := findIn(all, id)
	if !ok {
		return Person{}, ErrPersonNotFound
	}
	if target.Active == active {
		return target.Person, nil
	}
	event := EventPersonBack
	if !active {
		if id == actor.Person {
			return Person{}, ErrSelf
		}
		if target.Role == RoleOwner && activeOwners(all) == 1 {
			return Person{}, ErrLastOwner
		}
		event = EventPersonRemoved
	} else if nameTaken(all, target.Name, id) {
		return Person{}, field.Errors{{Field: FieldName, Err: ErrNameTaken}}
	}
	target.Active = active
	if err := p.save(ctx, target.Person, false, nil, actor.Person, event, ""); err != nil {
		return Person{}, err
	}
	if active {
		// A fresh start: old wrong PINs shouldn't lock them out on return.
		if err := p.store.ClearPINFailures(ctx, id); err != nil {
			return Person{}, fmt.Errorf("clear PIN failures: %w", err)
		}
	}
	return p.reload(ctx, id)
}

// ChangePIN sets a new PIN. The owner may set anyone's PIN; anyone may
// change their own after typing their current PIN.
func (p *People) ChangePIN(ctx context.Context, actor Actor, id ids.PersonID, current, pin, confirm string) error {
	target, err := p.find(ctx, id)
	if err != nil {
		return err
	}
	self := actor.Person == id
	if !self {
		if err := actor.RequireOwner(); err != nil {
			return err
		}
	}
	var errs field.Errors
	if self && target.HasPIN {
		if err := p.checkLock(ctx, id); err != nil {
			return err
		}
		ok, err := VerifyPIN(target.PINHash, current)
		if err != nil {
			return fmt.Errorf("verify PIN: %w", err)
		}
		if !ok {
			// fail returns ErrWrongPIN, or a lockout that ends the attempt.
			if err := p.fail(ctx, id); !errors.Is(err, ErrWrongPIN) {
				return err
			}
			errs.Add(FieldCurrent, ErrWrongPIN)
		}
	}
	addPINErrors(&errs, pin, confirm)
	if err := errs.Err(); err != nil {
		return err
	}
	hash, err := HashPIN(pin, p.cfg.Hash, p.cfg.Rand)
	if err != nil {
		return err
	}
	if err := p.save(ctx, target.Person, false, hash, actor.Person, EventPINSet, ""); err != nil {
		return err
	}
	if err := p.store.ClearPINFailures(ctx, id); err != nil {
		return fmt.Errorf("clear PIN failures: %w", err)
	}
	return nil
}

func (p *People) reload(ctx context.Context, id ids.PersonID) (Person, error) {
	sp, err := p.find(ctx, id)
	if err != nil {
		return Person{}, err
	}
	return sp.Person, nil
}

func findIn(all []StoredPerson, id ids.PersonID) (StoredPerson, bool) {
	for i := range all {
		if all[i].ID == id {
			return all[i], true
		}
	}
	return StoredPerson{}, false
}

func nameTaken(all []StoredPerson, name string, except ids.PersonID) bool {
	for i := range all {
		if all[i].Active && all[i].ID != except && sameName(all[i].Name, name) {
			return true
		}
	}
	return false
}

func activeOwners(all []StoredPerson) int {
	n := 0
	for i := range all {
		if all[i].Active && all[i].Role == RoleOwner {
			n++
		}
	}
	return n
}
