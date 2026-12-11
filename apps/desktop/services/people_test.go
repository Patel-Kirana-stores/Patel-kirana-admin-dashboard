package services

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func TestPeople_FirstRunSetupThenUnlock(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	st, err := s.people.State(ctx)
	if err != nil || st.NeedsSetup || len(st.People) != 1 || st.Me == nil || st.Me.Name != "Suresh Patel" || st.AutoLock != 60000 {
		t.Fatalf("State = %+v %v", st, err)
	}
	if w := wireOf(t, func() error {
		_, err := s.people.Setup(ctx, SetupForm{Name: "X", PIN: "9513", Confirm: "9513"})
		return err
	}()); w.Rule != RuleSetupDone {
		t.Fatalf("second setup: %+v", w)
	}
	s.people.Lock(ctx)
	st, _ = s.people.State(ctx)
	if st.Me != nil {
		t.Fatal("still signed in after Lock")
	}
	if _, err := s.app.Me(); wireOf(t, err).Code != CodeLocked {
		t.Fatal("Me while locked")
	}
	me, err := s.people.Unlock(ctx, st.People[0].ID, ownerPIN)
	if err != nil || me.Role != auth.RoleOwner {
		t.Fatalf("Unlock = %+v %v", me, err)
	}
	if got, _ := s.app.Me(); got != me {
		t.Fatalf("Me = %+v", got)
	}
}

func TestPeople_WrongPINsLockWithCountdown(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	s.people.Lock(ctx)
	id := s.owner.ID.String()
	for range 4 {
		if w := wireOf(t, func() error { _, err := s.people.Unlock(ctx, id, "1111"); return err }()); w.Code != CodeWrongPIN {
			t.Fatalf("wrong PIN: %+v", w)
		}
	}
	w := wireOf(t, func() error { _, err := s.people.Unlock(ctx, id, "1111"); return err }())
	if w.Code != CodePINLocked || w.Wait != 30 {
		t.Fatalf("5th: %+v", w)
	}
	*s.now = s.now.Add(10 * time.Second)
	w = wireOf(t, func() error { _, err := s.people.Unlock(ctx, id, ownerPIN); return err }())
	if w.Code != CodePINLocked || w.Wait != 20 {
		t.Fatalf("while locked: %+v", w)
	}
	*s.now = s.now.Add(21 * time.Second)
	if _, err := s.people.Unlock(ctx, id, ownerPIN); err != nil {
		t.Fatal(err)
	}
	logs := s.logs.String()
	if strings.Contains(logs, ownerPIN) || strings.Contains(logs, "1111") || !strings.Contains(logs, "unlock refused") {
		t.Fatalf("logs = %s", logs)
	}
	if w := wireOf(t, func() error { _, err := s.people.Unlock(ctx, "x", ownerPIN); return err }()); w.Code != CodeNotFound {
		t.Fatalf("bad id: %+v", w)
	}
}

func TestPeople_OwnerManagesStaff(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	w := wireOf(t, func() error {
		_, err := s.people.Add(ctx, PersonForm{Name: "suresh patel", Role: "boss", PIN: "1234", Confirm: "1234"})
		return err
	}())
	codes := map[string]string{}
	for _, f := range w.Fields {
		codes[f.Field] = f.Code
	}
	if codes["name"] != "name_taken" || codes["role"] != "role_invalid" || codes["pin"] != "pin_weak" {
		t.Fatalf("fields = %+v", w.Fields)
	}
	rows, err := s.people.Add(ctx, PersonForm{Name: "Raju", Role: auth.RoleHelper, PIN: "1357", Confirm: "1357"})
	if err != nil || len(rows) != 2 || !rows[0].IsMe || rows[1].IsMe || !rows[1].HasPIN {
		t.Fatalf("Add = %+v %v", rows, err)
	}
	raju := rows[1].ID
	rows, err = s.people.Update(ctx, raju, "Raju Bhai", auth.RoleHelper)
	if err != nil || rows[1].Name != "Raju Bhai" {
		t.Fatalf("Update = %+v %v", rows, err)
	}
	if w := wireOf(t, func() error { _, err := s.people.Update(ctx, s.owner.ID.String(), "S", auth.RoleHelper); return err }()); w.Fields[0].Code != "last_owner" {
		t.Fatalf("demote last owner: %+v", w)
	}
	if w := wireOf(t, func() error { _, err := s.people.SetActive(ctx, s.owner.ID.String(), false); return err }()); w.Rule != RuleSelf {
		t.Fatalf("remove self: %+v", w)
	}
	if err := s.people.ChangePIN(ctx, PINForm{PersonID: raju, PIN: "2468", Confirm: "2468"}); err != nil {
		t.Fatalf("owner resets PIN: %v", err)
	}
	if w := wireOf(t, s.people.ChangePIN(ctx, PINForm{PersonID: s.owner.ID.String(), Current: "0000", PIN: "2468", Confirm: "2467"})); w.Code != CodeValidation {
		t.Fatalf("own PIN wrong current: %+v", w)
	}
	rows, err = s.people.SetActive(ctx, raju, false)
	if err != nil || rows[1].Active {
		t.Fatalf("remove = %+v %v", rows, err)
	}
	st, _ := s.people.State(ctx)
	if len(st.People) != 1 {
		t.Fatalf("removed helper still on the picker: %+v", st.People)
	}
	if w := wireOf(t, func() error { _, err := s.people.Unlock(ctx, raju, "2468"); return err }()); w.Rule != RulePersonInactive {
		t.Fatalf("removed helper unlock: %+v", w)
	}
	audit, err := s.people.Audit(ctx)
	if err != nil || len(audit) < 5 || audit[0].Who == "" {
		t.Fatalf("Audit = %+v %v", audit, err)
	}
	for _, a := range audit {
		if strings.Contains(a.Detail, "2468") || strings.Contains(a.Detail, "1357") {
			t.Fatalf("audit leaks a PIN: %+v", a)
		}
	}
}

func TestPeople_HelperCannotManageButCanChangeOwnPIN(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	raju := s.signInHelper(t)
	for name, call := range map[string]func() error{
		"list": func() error { _, err := s.people.List(ctx); return err },
		"add": func() error {
			_, err := s.people.Add(ctx, PersonForm{Name: "X", Role: auth.RoleHelper, PIN: "9753", Confirm: "9753"})
			return err
		},
		"update": func() error { _, err := s.people.Update(ctx, raju, "R", auth.RoleOwner); return err },
		"remove": func() error { _, err := s.people.SetActive(ctx, s.owner.ID.String(), false); return err },
		"audit":  func() error { _, err := s.people.Audit(ctx); return err },
		"owner PIN": func() error {
			return s.people.ChangePIN(ctx, PINForm{PersonID: s.owner.ID.String(), PIN: "9753", Confirm: "9753"})
		},
	} {
		if w := wireOf(t, call()); w.Code != CodeForbidden {
			t.Errorf("%s: %+v", name, w)
		}
	}
	if err := s.people.ChangePIN(ctx, PINForm{PersonID: raju, Current: "1357", PIN: "9753", Confirm: "9753"}); err != nil {
		t.Fatal(err)
	}
	s.people.Lock(ctx)
	if _, err := s.people.Unlock(ctx, raju, "9753"); err != nil {
		t.Fatalf("new PIN: %v", err)
	}
}

func TestPeople_LockedAndBadIDs(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	s.people.Lock(ctx)
	for name, call := range map[string]func() error{
		"list":   func() error { _, err := s.people.List(ctx); return err },
		"add":    func() error { _, err := s.people.Add(ctx, PersonForm{}); return err },
		"update": func() error { _, err := s.people.Update(ctx, "x", "", ""); return err },
		"pin":    func() error { return s.people.ChangePIN(ctx, PINForm{}) },
		"audit":  func() error { _, err := s.people.Audit(ctx); return err },
	} {
		if w := wireOf(t, call()); w.Code != CodeLocked {
			t.Errorf("%s: %+v", name, w)
		}
	}
	if _, err := s.people.Unlock(ctx, s.owner.ID.String(), ownerPIN); err != nil {
		t.Fatal(err)
	}
	if w := wireOf(t, func() error { _, err := s.people.SetActive(ctx, "x", true); return err }()); w.Code != CodeNotFound {
		t.Fatalf("bad id: %+v", w)
	}
	if w := wireOf(t, func() error {
		_, err := s.people.Update(ctx, testutil.ID[ids.PersonID](99).String(), "x", auth.RoleHelper)
		return err
	}()); w.Code != CodeNotFound {
		t.Fatalf("unknown: %+v", w)
	}
}

func TestUnlockReason(t *testing.T) {
	t.Parallel()
	if got := unlockReason(auth.ErrWrongPIN); got != "wrong_pin" {
		t.Fatalf("got %q", got)
	}
	if got := unlockReason(auth.ErrInactive); got != "person_inactive" {
		t.Fatalf("got %q", got)
	}
	if got := unlockReason(errors.New("disk")); got != "error" {
		t.Fatalf("got %q", got)
	}
}
