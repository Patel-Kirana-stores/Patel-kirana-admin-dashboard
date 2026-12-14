package auth

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

var owner = Actor{Person: testOwner, Role: RoleOwner}

func fieldErr(t *testing.T, err error, name string, want error) {
	t.Helper()
	var fe field.Errors
	if !errors.As(err, &fe) {
		t.Fatalf("err = %v, want field errors", err)
	}
	for _, e := range fe {
		if e.Field == name {
			if !errors.Is(e.Err, want) {
				t.Fatalf("%s: %v, want %v", name, e.Err, want)
			}
			return
		}
	}
	t.Fatalf("no error for %s in %v", name, fe)
}

func TestNewAccess_RefusesIncompleteConfig(t *testing.T) {
	t.Parallel()
	if _, err := NewAccess(&memStore{}, Config{}); err == nil {
		t.Fatal("want an error")
	}
	if _, err := NewAccess(nil, Config{}); err == nil {
		t.Fatal("want an error for a nil store")
	}
}

func TestSetup_CreatesLoginOnceAndRenamesOwner(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, st, _ := newAccess(t)
	if need, err := a.NeedsSetup(ctx); err != nil || !need {
		t.Fatalf("NeedsSetup = %v %v", need, err)
	}
	p := setUp(t, a)
	if p.Name != "Suresh Patel" || p.ID != testOwner {
		t.Fatalf("person = %+v", p)
	}
	if st.login.Login != "suresh" || st.login.Email != "suresh@example.com" || strings.Contains(string(st.login.PasswordHash), goodPassword) {
		t.Fatalf("login = %+v", st.login)
	}
	if st.changes[0].Person == nil || st.changes[0].Person.Person.Name != "Suresh Patel" || !st.changes[0].New {
		t.Fatal("rename not synced")
	}
	if need, _ := a.NeedsSetup(ctx); need {
		t.Fatal("still needs setup")
	}
	if ev := st.events(); len(ev) != 1 || ev[0] != EventSetUp {
		t.Fatalf("setup should write one audit row, got %v", ev)
	}
	_, _, err := a.Setup(ctx, SetupInput{Name: "X", Login: "xyz", Password: goodPassword, Confirm: goodPassword})
	if !errors.Is(err, ErrSetupDone) {
		t.Fatalf("second setup: %v", err)
	}
}

func TestSetup_ValidatesEveryField(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name  string
		in    SetupInput
		field string
		want  error
	}{
		{"no name", SetupInput{Login: "abc", Password: goodPassword, Confirm: goodPassword}, FieldName, field.ErrRequired},
		{"short login", SetupInput{Name: "S", Login: "ab", Password: goodPassword, Confirm: goodPassword}, FieldLogin, ErrLoginFormat},
		{"login with space", SetupInput{Name: "S", Login: "a b c", Password: goodPassword, Confirm: goodPassword}, FieldLogin, ErrLoginFormat},
		{"bad email", SetupInput{Name: "S", Login: "abc", Email: "nope", Password: goodPassword, Confirm: goodPassword}, FieldEmail, ErrEmailInvalid},
		{"short password", SetupInput{Name: "S", Login: "abc", Password: "a1b2", Confirm: "a1b2"}, FieldPassword, ErrPasswordShort},
		{"common password", SetupInput{Name: "S", Login: "abc", Password: "password123", Confirm: "password123"}, FieldPassword, ErrPasswordWeak},
		{"password is login", SetupInput{Name: "S", Login: "shopkeeper", Password: "ShopKeeper", Confirm: "ShopKeeper"}, FieldPassword, ErrPasswordIsLogin},
		{"mismatch", SetupInput{Name: "S", Login: "abc", Password: goodPassword, Confirm: goodPassword + "x"}, FieldConfirm, ErrPasswordMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a, st, _ := newAccess(t)
			_, _, err := a.Setup(ctx, tt.in)
			fieldErr(t, err, tt.field, tt.want)
			if st.login != nil {
				t.Fatal("login saved despite errors")
			}
		})
	}
}

func TestSetup_StoreFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	boom := errors.New("disk")
	in := SetupInput{Name: "S", Login: "abc", Password: goodPassword, Confirm: goodPassword}

	a, st, _ := newAccess(t)
	st.err = boom
	if _, _, err := a.Setup(ctx, in); !errors.Is(err, boom) {
		t.Fatalf("read failure: %v", err)
	}
	a, st, _ = newAccess(t)
	st.saveErr = boom
	if _, _, err := a.Setup(ctx, in); !errors.Is(err, boom) {
		t.Fatalf("save failure: %v", err)
	}
	a, st, _ = newAccess(t)
	st.owner = Person{}
	if _, _, err := a.Setup(ctx, in); !errors.Is(err, ErrOwnerMissing) {
		t.Fatalf("no owner: %v", err)
	}
}

func TestSignIn_AcceptsAnyCaseLoginAndRightPasswordOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, st, _ := newAccess(t)
	setUp(t, a)
	if p, err := a.SignIn(ctx, "  SURESH ", goodPassword); err != nil || p.Name != "Suresh Patel" {
		t.Fatalf("SignIn = %+v %v", p, err)
	}
	for _, tc := range [][2]string{{"suresh", "counter@2580"}, {"ramesh", goodPassword}, {"", goodPassword}, {"suresh", ""}} {
		if _, err := a.SignIn(ctx, tc[0], tc[1]); !errors.Is(err, ErrBadSignIn) {
			t.Errorf("SignIn(%q, %q) = %v", tc[0], tc[1], err)
		}
	}
	ev := st.events()
	if !slices.Contains(ev, EventSignedIn) || !slices.Contains(ev, EventSignInFailed) {
		t.Fatalf("events = %v", ev)
	}
	for _, e := range st.audits {
		if strings.Contains(e.Detail, goodPassword) {
			t.Fatal("audit holds a password")
		}
	}
}

func TestSignIn_LocksAfterFiveWrongAndSurvivesUntilTheWaitEnds(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, st, clk := newAccess(t)
	setUp(t, a)
	for i := 1; i <= 4; i++ {
		if _, err := a.SignIn(ctx, "suresh", "wrong-one"); !errors.Is(err, ErrBadSignIn) {
			t.Fatalf("try %d: %v", i, err)
		}
	}
	_, err := a.SignIn(ctx, "suresh", "wrong-one")
	var le *LockedError
	if !errors.As(err, &le) || !le.Until.Equal(clk.Now().Add(30*time.Second)) {
		t.Fatalf("fifth: %v", err)
	}
	if _, err := a.SignIn(ctx, "suresh", goodPassword); !errors.As(err, &le) {
		t.Fatalf("right password while locked: %v", err)
	}
	clk.Add(31 * time.Second)
	if _, err := a.SignIn(ctx, "suresh", goodPassword); err != nil {
		t.Fatalf("after wait: %v", err)
	}
	if n, _, _ := st.Failures(ctx, testOwner); n != 0 {
		t.Fatalf("failures not cleared: %d", n)
	}
	if !slices.Contains(st.events(), EventSignInLocked) {
		t.Fatal("lock not audited")
	}
}

func TestSignIn_BeforeSetupAndStoreErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, st, _ := newAccess(t)
	if _, err := a.SignIn(ctx, "suresh", goodPassword); !errors.Is(err, ErrNotSetUp) {
		t.Fatalf("before setup: %v", err)
	}
	setUp(t, a)
	st.login.PasswordHash = []byte("garbage")
	if _, err := a.SignIn(ctx, "suresh", goodPassword); !errors.Is(err, ErrHashInvalid) {
		t.Fatalf("bad hash: %v", err)
	}
}

func TestAccount_ShowsDetailsToTheOwnerOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, _, _ := newAccess(t)
	setUp(t, a)
	acc, err := a.Account(ctx, owner)
	if err != nil || acc != (Account{Name: "Suresh Patel", Login: "suresh", Email: "suresh@example.com", RecoveryAt: testutil.T0}) {
		t.Fatalf("Account = %+v %v", acc, err)
	}
	if _, err := a.Account(ctx, Actor{Role: RoleHelper}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("helper: %v", err)
	}
}

func TestUpdateAccount_NeedsCurrentPasswordAndSyncsRenameOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, st, _ := newAccess(t)
	setUp(t, a)
	_, err := a.UpdateAccount(ctx, owner, AccountInput{Name: "S P", Login: "sp", Current: "nope-nope"})
	fieldErr(t, err, FieldCurrent, ErrWrongPassword)

	before := len(st.changes)
	p, err := a.UpdateAccount(ctx, owner, AccountInput{Name: "Suresh Patel", Login: "Patel.S", Email: "", Current: goodPassword})
	if err != nil || p.Name != "Suresh Patel" {
		t.Fatalf("same name: %+v %v", p, err)
	}
	if c := st.changes[before]; c.Person != nil || c.Login.Login != "patel.s" || c.Login.Email != "" {
		t.Fatalf("change = %+v", c)
	}
	p, err = a.UpdateAccount(ctx, owner, AccountInput{Name: "Suresh Bhai", Login: "patel.s", Current: goodPassword})
	if err != nil || p.Name != "Suresh Bhai" || st.changes[len(st.changes)-1].Person == nil {
		t.Fatalf("rename: %+v %v", p, err)
	}
	if _, err := a.SignIn(ctx, "patel.s", goodPassword); err != nil {
		t.Fatalf("new login ID: %v", err)
	}
	_, err = a.UpdateAccount(ctx, owner, AccountInput{Name: "", Login: "x", Email: "bad", Current: goodPassword})
	fieldErr(t, err, FieldLogin, ErrLoginFormat)
	fieldErr(t, err, FieldName, field.ErrRequired)
	fieldErr(t, err, FieldEmail, ErrEmailInvalid)
	if _, err := a.UpdateAccount(ctx, Actor{Role: RoleHelper}, AccountInput{Current: goodPassword}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("helper: %v", err)
	}
}

func TestChangePassword(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, st, _ := newAccess(t)
	setUp(t, a)
	err := a.ChangePassword(ctx, owner, "wrong-pass", "NewPass#2026", "NewPass#2026")
	fieldErr(t, err, FieldCurrent, ErrWrongPassword)
	err = a.ChangePassword(ctx, owner, goodPassword, goodPassword, goodPassword)
	fieldErr(t, err, FieldPassword, ErrPasswordSame)
	err = a.ChangePassword(ctx, owner, goodPassword, "NewPass#2026", "NewPass#2027")
	fieldErr(t, err, FieldConfirm, ErrPasswordMismatch)
	err = a.ChangePassword(ctx, owner, goodPassword, "short", "short")
	fieldErr(t, err, FieldPassword, ErrPasswordShort)

	if err := a.ChangePassword(ctx, owner, goodPassword, "NewPass#2026", "NewPass#2026"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SignIn(ctx, "suresh", goodPassword); !errors.Is(err, ErrBadSignIn) {
		t.Fatalf("old password still works: %v", err)
	}
	if _, err := a.SignIn(ctx, "suresh", "NewPass#2026"); err != nil {
		t.Fatalf("new password: %v", err)
	}
	if !slices.Contains(st.events(), EventPasswordChanged) {
		t.Fatal("not audited")
	}
}

func TestChangePassword_WrongCurrentCountsTowardsTheLock(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, _, _ := newAccess(t)
	setUp(t, a)
	for range 4 {
		_ = a.ChangePassword(ctx, owner, "wrong-pass", "NewPass#2026", "NewPass#2026") //nolint:errcheck // counted below
	}
	var le *LockedError
	if err := a.ChangePassword(ctx, owner, "wrong-pass", "NewPass#2026", "NewPass#2026"); !errors.As(err, &le) {
		t.Fatalf("fifth: %v", err)
	}
	if err := a.ChangePassword(ctx, owner, goodPassword, "NewPass#2026", "NewPass#2026"); !errors.As(err, &le) {
		t.Fatalf("while locked: %v", err)
	}
}

func TestAudit_RecordsSignOut(t *testing.T) {
	t.Parallel()
	a, st, _ := newAccess(t)
	if err := a.Audit(context.Background(), testOwner, EventSignedOut); err != nil {
		t.Fatal(err)
	}
	st.err = errors.New("disk")
	if err := a.Audit(context.Background(), testOwner, EventSignedOut); err == nil {
		t.Fatal("want an error")
	}
	if got := st.events(); len(got) != 1 || got[0] != EventSignedOut {
		t.Fatalf("events = %v", got)
	}
}
