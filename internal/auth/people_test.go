package auth

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

var bg = context.Background()

func fieldErr(t *testing.T, err error, name string, want error) {
	t.Helper()
	var fe field.Errors
	if !errors.As(err, &fe) {
		t.Fatalf("err = %v, want field errors", err)
	}
	for _, f := range fe {
		if f.Field == name && errors.Is(f.Err, want) {
			return
		}
	}
	t.Fatalf("err = %v, want %s: %v", err, name, want)
}

func TestNewPeople_RejectsIncompleteConfig(t *testing.T) {
	t.Parallel()
	if _, err := NewPeople(&memStore{}, PeopleConfig{}); err == nil {
		t.Fatal("want an error")
	}
}

func TestSetupOwner_FirstRunOnly(t *testing.T) {
	t.Parallel()
	f := newPeople(t)
	need, err := f.p.NeedsSetup(bg)
	if err != nil || !need {
		t.Fatalf("NeedsSetup = %v, %v", need, err)
	}
	_, err = f.p.SetupOwner(bg, " ", "1234", "1234")
	fieldErr(t, err, FieldName, field.ErrRequired)
	fieldErr(t, err, FieldPIN, ErrPINWeak)
	_, err = f.p.SetupOwner(bg, "Suresh", "2580", "2581")
	fieldErr(t, err, FieldConfirm, ErrPINMismatch)

	p, err := f.p.SetupOwner(bg, "  Suresh Patel ", "2580", "2580")
	if err != nil || p.Name != "Suresh Patel" || !p.HasPIN || p.Role != RoleOwner {
		t.Fatalf("SetupOwner = %+v, %v", p, err)
	}
	if need, _ := f.p.NeedsSetup(bg); need {
		t.Fatal("still needs setup")
	}
	if _, err := f.p.SetupOwner(bg, "Thief", "9513", "9513"); !errors.Is(err, ErrSetupDone) {
		t.Fatalf("second setup: %v", err)
	}
	if got := f.store.events(); !slices.Equal(got, []string{EventPINSet}) {
		t.Fatalf("audit = %v", got)
	}
	c := f.store.changes[0]
	if c.New || c.Op.IsZero() || c.Device.IsZero() || len(c.PINHash) == 0 {
		t.Fatalf("change = %+v", c)
	}
}

func TestUnlock_RightPINSignsIn(t *testing.T) {
	t.Parallel()
	f := newPeople(t)
	f.setUp(t)
	p, err := f.p.Unlock(bg, f.owner.ID, "2580")
	if err != nil || p.ID != f.owner.ID {
		t.Fatalf("Unlock = %+v, %v", p, err)
	}
	if ev := f.store.events(); ev[len(ev)-1] != EventUnlocked {
		t.Fatalf("audit = %v", ev)
	}
}

func TestUnlock_LocksOutAfterFiveWrongPINsAndDoubles(t *testing.T) {
	t.Parallel()
	f := newPeople(t)
	f.setUp(t)
	for i := 1; i <= 4; i++ {
		if _, err := f.p.Unlock(bg, f.owner.ID, "1111"); !errors.Is(err, ErrWrongPIN) {
			t.Fatalf("try %d: %v", i, err)
		}
	}
	_, err := f.p.Unlock(bg, f.owner.ID, "1111")
	var le *LockedError
	if !errors.As(err, &le) || !le.Until.Equal(f.now.Add(30*time.Second)) {
		t.Fatalf("5th wrong PIN: %v", err)
	}
	// Even the right PIN waits out the lock.
	if _, err := f.p.Unlock(bg, f.owner.ID, "2580"); !errors.As(err, &le) {
		t.Fatalf("right PIN while locked: %v", err)
	}
	*f.now = f.now.Add(31 * time.Second)
	if _, err := f.p.Unlock(bg, f.owner.ID, "1111"); !errors.As(err, &le) || !le.Until.Equal(f.now.Add(time.Minute)) {
		t.Fatalf("6th wrong PIN should lock for a minute: %v", err)
	}
	*f.now = f.now.Add(61 * time.Second)
	if _, err := f.p.Unlock(bg, f.owner.ID, "2580"); err != nil {
		t.Fatalf("right PIN after the wait: %v", err)
	}
	if n, _, _ := f.store.PINFailures(bg, f.owner.ID); n != 0 {
		t.Fatalf("failures after success = %d", n)
	}
	ev := f.store.events()
	if !slices.Contains(ev, EventPINFailed) || !slices.Contains(ev, EventPINLocked) {
		t.Fatalf("audit = %v", ev)
	}
}

func TestUnlock_Refusals(t *testing.T) {
	t.Parallel()
	f := newPeople(t)
	if _, err := f.p.Unlock(bg, f.owner.ID, "2580"); !errors.Is(err, ErrNoPIN) {
		t.Fatalf("no PIN yet: %v", err)
	}
	actor := f.setUp(t)
	if _, err := f.p.Unlock(bg, ids.PersonID{9}, "2580"); !errors.Is(err, ErrPersonNotFound) {
		t.Fatalf("unknown person: %v", err)
	}
	h, err := f.p.Add(bg, actor, PersonInput{Name: "Raju", Role: RoleHelper, PIN: "1357", Confirm: "1357"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.p.SetActive(bg, actor, h.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := f.p.Unlock(bg, h.ID, "1357"); !errors.Is(err, ErrInactive) {
		t.Fatalf("removed helper: %v", err)
	}
}

func TestApproveAsOwner(t *testing.T) {
	t.Parallel()
	f := newPeople(t)
	actor := f.setUp(t)
	if _, err := f.p.Add(bg, actor, PersonInput{Name: "Raju", Role: RoleHelper, PIN: "1357", Confirm: "1357"}); err != nil {
		t.Fatal(err)
	}
	// A helper's PIN never approves.
	if _, err := f.p.ApproveAsOwner(bg, "1357", "reverse"); !errors.Is(err, ErrWrongPIN) {
		t.Fatalf("helper PIN: %v", err)
	}
	p, err := f.p.ApproveAsOwner(bg, "2580", "reverse entry x")
	if err != nil || p.ID != f.owner.ID {
		t.Fatalf("owner PIN: %+v %v", p, err)
	}
	if a := f.store.audits[len(f.store.audits)-1]; a.Event != EventApproved || a.Detail != "reverse entry x" {
		t.Fatalf("audit = %+v", a)
	}
	for range 4 {
		_, _ = f.p.ApproveAsOwner(bg, "0001", "x")
	}
	var le *LockedError
	if _, err := f.p.ApproveAsOwner(bg, "0002", "x"); !errors.As(err, &le) {
		t.Fatalf("5th wrong approval: %v", err)
	}
	if _, err := f.p.ApproveAsOwner(bg, "2580", "x"); !errors.As(err, &le) {
		t.Fatalf("approval while every owner is locked: %v", err)
	}
}

func TestAdd_ValidatesAndIsOwnerOnly(t *testing.T) {
	t.Parallel()
	f := newPeople(t)
	actor := f.setUp(t)
	helper := Actor{Person: ids.PersonID{5}, Role: RoleHelper}
	if _, err := f.p.Add(bg, helper, PersonInput{Name: "X", Role: RoleHelper, PIN: "1357", Confirm: "1357"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("helper adding: %v", err)
	}
	_, err := f.p.Add(bg, actor, PersonInput{Name: "suresh patel", Role: "boss", PIN: "12", Confirm: "12"})
	fieldErr(t, err, FieldName, ErrNameTaken)
	fieldErr(t, err, FieldRole, ErrRoleInvalid)
	fieldErr(t, err, FieldPIN, ErrPINFormat)

	p, err := f.p.Add(bg, actor, PersonInput{Name: "Raju", Role: RoleHelper, PIN: "1357", Confirm: "1357"})
	if err != nil || !p.Active || !p.HasPIN || p.Role != RoleHelper {
		t.Fatalf("Add = %+v, %v", p, err)
	}
	list, _ := f.p.List(bg)
	if len(list) != 2 {
		t.Fatalf("List = %+v", list)
	}
	if c := f.store.changes[len(f.store.changes)-1]; !c.New || c.Audit.Event != EventPersonAdded || c.Audit.Person != actor.Person {
		t.Fatalf("change = %+v", c)
	}
}

func TestRename_KeepsAnOwner(t *testing.T) {
	t.Parallel()
	f := newPeople(t)
	actor := f.setUp(t)
	_, err := f.p.Rename(bg, actor, f.owner.ID, "Suresh", RoleHelper)
	fieldErr(t, err, FieldRole, ErrLastOwner)
	h, _ := f.p.Add(bg, actor, PersonInput{Name: "Raju", Role: RoleHelper, PIN: "1357", Confirm: "1357"})
	_, err = f.p.Rename(bg, actor, h.ID, "SURESH PATEL", RoleHelper)
	fieldErr(t, err, FieldName, ErrNameTaken)
	_, err = f.p.Rename(bg, actor, h.ID, "Raju", "x")
	fieldErr(t, err, FieldRole, ErrRoleInvalid)
	p, err := f.p.Rename(bg, actor, h.ID, "Raju Bhai", RoleOwner)
	if err != nil || p.Name != "Raju Bhai" || p.Role != RoleOwner {
		t.Fatalf("Rename = %+v, %v", p, err)
	}
	// With two owners, one may become a helper.
	if _, err := f.p.Rename(bg, actor, f.owner.ID, "Suresh", RoleHelper); err != nil {
		t.Fatal(err)
	}
	if _, err := f.p.Rename(bg, actor, ids.PersonID{9}, "X", RoleHelper); !errors.Is(err, ErrPersonNotFound) {
		t.Fatalf("unknown: %v", err)
	}
	if _, err := f.p.Rename(bg, Actor{Role: RoleHelper}, h.ID, "X", RoleHelper); !errors.Is(err, ErrForbidden) {
		t.Fatalf("helper: %v", err)
	}
}

func TestSetActive_Rules(t *testing.T) {
	t.Parallel()
	f := newPeople(t)
	actor := f.setUp(t)
	if _, err := f.p.SetActive(bg, actor, f.owner.ID, false); !errors.Is(err, ErrSelf) {
		t.Fatalf("remove self: %v", err)
	}
	o2, _ := f.p.Add(bg, actor, PersonInput{Name: "Meena", Role: RoleOwner, PIN: "8642", Confirm: "8642"})
	if _, err := f.p.SetActive(bg, actor, o2.ID, false); err != nil {
		t.Fatal(err)
	}
	// Meena is gone, so Suresh is the last owner and can't be demoted away.
	other := Actor{Person: o2.ID, Role: RoleOwner}
	if _, err := f.p.SetActive(bg, other, f.owner.ID, false); !errors.Is(err, ErrLastOwner) {
		t.Fatalf("last owner: %v", err)
	}
	// Someone new takes the name; Meena can't come back under it.
	if _, err := f.p.Add(bg, actor, PersonInput{Name: "meena", Role: RoleHelper, PIN: "9731", Confirm: "9731"}); err != nil {
		t.Fatal(err)
	}
	_, err := f.p.SetActive(bg, actor, o2.ID, true)
	fieldErr(t, err, FieldName, ErrNameTaken)
	h, _ := f.p.Add(bg, actor, PersonInput{Name: "Raju", Role: RoleHelper, PIN: "1357", Confirm: "1357"})
	_ = f.store.SetPINFailures(bg, h.ID, 3, time.Time{})
	if _, err := f.p.SetActive(bg, actor, h.ID, false); err != nil {
		t.Fatal(err)
	}
	p, err := f.p.SetActive(bg, actor, h.ID, true)
	if err != nil || !p.Active {
		t.Fatalf("back: %+v %v", p, err)
	}
	if n, _, _ := f.store.PINFailures(bg, h.ID); n != 0 {
		t.Fatal("returning person kept old failures")
	}
	if p, err := f.p.SetActive(bg, actor, h.ID, true); err != nil || !p.Active {
		t.Fatalf("no-op: %v", err)
	}
	if _, err := f.p.SetActive(bg, actor, ids.PersonID{9}, false); !errors.Is(err, ErrPersonNotFound) {
		t.Fatalf("unknown: %v", err)
	}
	if _, err := f.p.SetActive(bg, Actor{Role: RoleHelper}, h.ID, false); !errors.Is(err, ErrForbidden) {
		t.Fatalf("helper: %v", err)
	}
}

func TestChangePIN(t *testing.T) {
	t.Parallel()
	f := newPeople(t)
	actor := f.setUp(t)
	h, _ := f.p.Add(bg, actor, PersonInput{Name: "Raju", Role: RoleHelper, PIN: "1357", Confirm: "1357"})
	helper := Actor{Person: h.ID, Role: RoleHelper}

	// Own PIN needs the current one.
	err := f.p.ChangePIN(bg, helper, h.ID, "0000", "2468", "2468")
	fieldErr(t, err, FieldCurrent, ErrWrongPIN)
	if err := f.p.ChangePIN(bg, helper, h.ID, "1357", "2468", "2468"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.p.Unlock(bg, h.ID, "2468"); err != nil {
		t.Fatalf("new PIN: %v", err)
	}
	// A helper can't change the owner's PIN.
	if err := f.p.ChangePIN(bg, helper, f.owner.ID, "", "1470", "1470"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("helper on owner: %v", err)
	}
	// The owner resets a forgotten helper PIN without the old one.
	if err := f.p.ChangePIN(bg, actor, h.ID, "", "3692", "3692"); err != nil {
		t.Fatal(err)
	}
	err = f.p.ChangePIN(bg, actor, h.ID, "", "1111", "1111")
	fieldErr(t, err, FieldPIN, ErrPINWeak)
	if err := f.p.ChangePIN(bg, actor, ids.PersonID{9}, "", "3692", "3692"); !errors.Is(err, ErrPersonNotFound) {
		t.Fatalf("unknown: %v", err)
	}
	// Wrong current PINs count towards the lockout.
	for range 4 {
		_ = f.p.ChangePIN(bg, actor, f.owner.ID, "0000", "3692", "3692")
	}
	var le *LockedError
	if err := f.p.ChangePIN(bg, actor, f.owner.ID, "0000", "3692", "3692"); !errors.As(err, &le) {
		t.Fatalf("5th wrong current PIN: %v", err)
	}
	if err := f.p.ChangePIN(bg, actor, f.owner.ID, "2580", "3692", "3692"); !errors.As(err, &le) {
		t.Fatalf("while locked: %v", err)
	}
}

func TestPeople_StorageErrorsAreWrapped(t *testing.T) {
	t.Parallel()
	f := newPeople(t)
	actor := f.setUp(t)
	f.store.err = errors.New("disk")
	if _, err := f.p.List(bg); err == nil {
		t.Fatal("List")
	}
	if _, err := f.p.NeedsSetup(bg); err == nil {
		t.Fatal("NeedsSetup")
	}
	if _, err := f.p.Unlock(bg, f.owner.ID, "2580"); err == nil {
		t.Fatal("Unlock")
	}
	if _, err := f.p.ApproveAsOwner(bg, "2580", "x"); err == nil {
		t.Fatal("Approve")
	}
	if _, err := f.p.Add(bg, actor, PersonInput{}); err == nil {
		t.Fatal("Add")
	}
	if _, err := f.p.SetupOwner(bg, "a", "2580", "2580"); err == nil {
		t.Fatal("Setup")
	}
}
