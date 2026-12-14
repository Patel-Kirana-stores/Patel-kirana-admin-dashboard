package services

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func TestAccess_StateSetupSignOutAndSignIn(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	st, err := s.access.State(ctx)
	if err != nil || st.NeedsSetup || st.Me == nil || st.Me.Name != "Suresh Patel" || st.Me.Role != "owner" || st.Expired {
		t.Fatalf("State after setup = %+v %v", st, err)
	}
	if w := wireOf(t, func() error {
		_, err := s.access.Setup(ctx, SetupForm{Name: "X", Login: "xyz", Password: ownerPassword, Confirm: ownerPassword})
		return err
	}()); w.Code != CodeRule || w.Rule != RuleSetupDone {
		t.Fatalf("second setup: %+v", w)
	}
	if err := s.access.SignOut(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.access.SignOut(ctx); err != nil {
		t.Fatalf("second sign out: %v", err)
	}
	st, _ = s.access.State(ctx)
	if st.Me != nil || st.Expired {
		t.Fatalf("State after sign out = %+v", st)
	}
	if w := wireOf(t, func() error { _, err := s.khata.Pick(ctx, ""); return err }()); w.Code != CodeLocked {
		t.Fatalf("khata after sign out: %+v", w)
	}
	if w := wireOf(t, func() error { _, err := s.access.SignIn(ctx, "suresh", "wrong-password"); return err }()); w.Code != CodeBadSignIn {
		t.Fatalf("wrong password: %+v", w)
	}
	me, err := s.access.SignIn(ctx, "SURESH", ownerPassword)
	if err != nil || me.Name != "Suresh Patel" {
		t.Fatalf("SignIn = %+v %v", me, err)
	}
	if _, err := s.khata.Pick(ctx, ""); err != nil {
		t.Fatalf("khata after sign in: %v", err)
	}
	if strings.Contains(s.logs.String(), ownerPassword) {
		t.Fatal("log holds the password")
	}
}

func TestAccess_LockoutReportsWait(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	for range 4 {
		_, _ = s.access.SignIn(ctx, "suresh", "nope-nope") //nolint:errcheck // counted below
	}
	w := wireOf(t, func() error { _, err := s.access.SignIn(ctx, "suresh", "nope-nope"); return err }())
	if w.Code != CodeTooManyTries || w.Wait != 30 {
		t.Fatalf("fifth = %+v", w)
	}
	*s.now = s.now.Add(10 * time.Second)
	w = wireOf(t, func() error { _, err := s.access.SignIn(ctx, "suresh", ownerPassword); return err }())
	if w.Code != CodeTooManyTries || w.Wait != 20 {
		t.Fatalf("while locked = %+v", w)
	}
	if !strings.Contains(s.logs.String(), "sign-in refused") || strings.Contains(s.logs.String(), "nope-nope") {
		t.Fatal("refusal not logged, or the password was")
	}
}

func TestAccess_AccountAndPasswordChanges(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	acc, err := s.access.Account(ctx)
	if err != nil || acc.Login != "suresh" || acc.Name != "Suresh Patel" || acc.SessionStarted == "" || acc.SessionEnds <= acc.SessionStarted {
		t.Fatalf("Account = %+v %v", acc, err)
	}
	w := wireOf(t, func() error {
		_, err := s.access.UpdateAccount(ctx, AccountForm{Name: "S", Login: "s", Current: ownerPassword})
		return err
	}())
	if w.Code != CodeValidation || w.Fields[0].Field != "login" || w.Fields[0].Code != "login_format" {
		t.Fatalf("bad login = %+v", w)
	}
	acc, err = s.access.UpdateAccount(ctx, AccountForm{Name: "Suresh Bhai", Login: "patel", Email: "Patel@Example.com", Current: ownerPassword})
	if err != nil || acc.Name != "Suresh Bhai" || acc.Login != "patel" || acc.Email != "patel@example.com" {
		t.Fatalf("UpdateAccount = %+v %v", acc, err)
	}
	if st, _ := s.access.State(ctx); st.Me.Name != "Suresh Bhai" {
		t.Fatalf("session name = %q", st.Me.Name)
	}
	w = wireOf(t, s.access.ChangePassword(ctx, PasswordForm{Current: "wrong-one", Password: "NewPass#2026", Confirm: "NewPass#2026"}))
	if w.Code != CodeValidation || w.Fields[0].Code != "wrong_password" {
		t.Fatalf("wrong current = %+v", w)
	}
	w = wireOf(t, s.access.ChangePassword(ctx, PasswordForm{Current: ownerPassword, Password: "NewPass#2026", Confirm: "x"}))
	if w.Code != CodeValidation || w.Fields[0].Code != "password_mismatch" {
		t.Fatalf("mismatch = %+v", w)
	}
	if err := s.access.ChangePassword(ctx, PasswordForm{Current: ownerPassword, Password: "NewPass#2026", Confirm: "NewPass#2026"}); err != nil {
		t.Fatal(err)
	}
	rows, err := s.access.Audit(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var events []string
	for _, r := range rows {
		events = append(events, r.Event)
		if strings.Contains(r.Detail, "NewPass") {
			t.Fatal("audit detail holds a password")
		}
	}
	for _, want := range []string{"owner_set_up", "account_changed", "password_changed", "sign_in_failed"} {
		if !slices.Contains(events, want) {
			t.Errorf("audit lacks %s: %v", want, events)
		}
	}
	if rows[0].Who != "Suresh Bhai" {
		t.Fatalf("who = %q", rows[0].Who)
	}
}

func TestAccess_SignedOutCallsAreLocked(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	s.signOut(t)
	for name, call := range map[string]func() error{
		"account":  func() error { _, err := s.access.Account(ctx); return err },
		"update":   func() error { _, err := s.access.UpdateAccount(ctx, AccountForm{}); return err },
		"password": func() error { return s.access.ChangePassword(ctx, PasswordForm{}) },
		"audit":    func() error { _, err := s.access.Audit(ctx); return err },
	} {
		if w := wireOf(t, call()); w.Code != CodeLocked {
			t.Errorf("%s: %+v", name, w)
		}
	}
}

func TestAccess_SessionExpiresAfterSevenIdleDays(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	*s.now = s.now.Add(7*24*time.Hour + time.Minute)
	st, err := s.access.State(ctx)
	if err != nil || st.Me != nil || !st.Expired {
		t.Fatalf("State = %+v %v", st, err)
	}
	if _, err := s.access.SignIn(ctx, "suresh", ownerPassword); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.access.State(ctx); st.Me == nil || st.Expired {
		t.Fatalf("after sign in = %+v", st)
	}
}

// resetPassword is a test password that passes the strength rules.
const resetPassword = "Gulmohar#4417" //nolint:gosec // a test password

func TestAccess_RecoverWithTheKey(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	if len(s.key) != 23 {
		t.Fatalf("setup key = %q", s.key)
	}
	st, err := s.access.State(ctx)
	if err != nil || !st.HasRecoveryKey {
		t.Fatalf("State = %+v %v", st, err)
	}
	acc, err := s.access.Account(ctx)
	if err != nil || acc.RecoveryMade == "" {
		t.Fatalf("Account = %+v %v", acc, err)
	}
	if err := s.access.SignOut(ctx); err != nil {
		t.Fatal(err)
	}
	w := wireOf(t, func() error {
		_, err := s.access.Recover(ctx, RecoverForm{Key: "00000-00000-00000-00000", Password: resetPassword, Confirm: resetPassword})
		return err
	}())
	if w.Code != CodeValidation || len(w.Fields) != 1 || w.Fields[0].Field != "key" || w.Fields[0].Code != "key_wrong" {
		t.Fatalf("wrong key: %+v", w)
	}
	w = wireOf(t, func() error {
		_, err := s.access.Recover(ctx, RecoverForm{Key: "abc", Password: resetPassword, Confirm: resetPassword})
		return err
	}())
	if w.Code != CodeValidation || w.Fields[0].Code != "key_format" {
		t.Fatalf("short key: %+v", w)
	}
	welcome, err := s.access.Recover(ctx, RecoverForm{Key: s.key, Password: resetPassword, Confirm: resetPassword})
	if err != nil || welcome.Me.Name != "Suresh Patel" || welcome.RecoveryKey == "" || welcome.RecoveryKey == s.key {
		t.Fatalf("Recover = %+v %v", welcome, err)
	}
	if _, err := s.khata.Pick(ctx, ""); err != nil {
		t.Fatalf("signed in after reset: %v", err)
	}
	logs := s.logs.String()
	if strings.Contains(logs, s.key) || strings.Contains(logs, welcome.RecoveryKey) || strings.Contains(logs, resetPassword) {
		t.Fatal("log holds a key or password")
	}
}

func TestAccess_MakeRecoveryKey(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	if w := wireOf(t, func() error { _, err := s.access.MakeRecoveryKey(ctx, "wrong-password"); return err }()); w.Code != CodeValidation || w.Fields[0].Field != "current" {
		t.Fatalf("wrong password: %+v", w)
	}
	key, err := s.access.MakeRecoveryKey(ctx, ownerPassword)
	if err != nil || len(key) != 23 || key == s.key {
		t.Fatalf("MakeRecoveryKey = %q %v", key, err)
	}
	if err := s.access.SignOut(ctx); err != nil {
		t.Fatal(err)
	}
	if w := wireOf(t, func() error { _, err := s.access.MakeRecoveryKey(ctx, ownerPassword); return err }()); w.Code != CodeLocked {
		t.Fatalf("signed out: %+v", w)
	}
	if _, err := s.access.Recover(ctx, RecoverForm{Key: key, Password: resetPassword, Confirm: resetPassword}); err != nil {
		t.Fatalf("new key: %v", err)
	}
}

func TestAccess_RecoverWithoutAKey(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	l, err := s.db.OwnerLogin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	id, err := s.db.Bootstrap(ctx, *s.now)
	if err != nil {
		t.Fatal(err)
	}
	l.RecoveryHash = nil // a login made before recovery keys existed
	e := auth.AuditEvent{ID: testutil.ID[ids.AuditID](900), StoreID: id.Store, At: *s.now, Person: id.Owner, Event: "x"}
	if err := s.db.SaveLogin(ctx, auth.LoginChange{Login: l, Audit: e}); err != nil {
		t.Fatal(err)
	}
	st, _ := s.access.State(ctx)
	if st.HasRecoveryKey {
		t.Fatal("State says there is a key")
	}
	w := wireOf(t, func() error {
		_, err := s.access.Recover(ctx, RecoverForm{Key: "00000-00000-00000-00000", Password: resetPassword, Confirm: resetPassword})
		return err
	}())
	if w.Code != CodeRule || w.Rule != RuleNoRecoveryKey {
		t.Fatalf("no key: %+v", w)
	}
}
