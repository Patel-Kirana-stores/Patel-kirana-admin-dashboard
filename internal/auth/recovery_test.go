package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

// newPassword is a test password that passes the strength rules.
const newPassword = "Gulmohar#4417" //nolint:gosec // a test password

// newKeyAccess is newAccess with real randomness, so two keys never
// collide by accident.
func newKeyAccess(t *testing.T) (*Access, *memStore, *clock) {
	t.Helper()
	st := &memStore{owner: Person{ID: testOwner, StoreID: testStore, Name: "Owner", Role: RoleOwner, Active: true, CreatedAt: testutil.T0, UpdatedAt: testutil.T0}}
	clk := &clock{t: testutil.T0}
	var n uint64 = 500
	a, err := NewAccess(st, Config{
		Store: testStore, Device: testDevice, Now: clk.Now,
		NewID: func() ([16]byte, error) { n++; return testutil.ID[[16]byte](n), nil },
		Rand:  rand.Reader, Hash: fastHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	return a, st, clk
}

func setUpWithKey(t *testing.T, a *Access) string {
	t.Helper()
	_, key, err := a.Setup(context.Background(), SetupInput{Name: "Suresh Patel", Login: "suresh", Password: goodPassword, Confirm: goodPassword})
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func TestNewRecoveryKey_IsGroupedCrockford(t *testing.T) {
	t.Parallel()
	key, err := NewRecoveryKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if len(key) != 23 || strings.Count(key, "-") != 3 {
		t.Fatalf("key = %q", key)
	}
	for _, r := range strings.ReplaceAll(key, "-", "") {
		if !strings.ContainsRune(recoveryAlphabet, r) {
			t.Fatalf("key %q has %q", key, r)
		}
	}
	other, _ := NewRecoveryKey(rand.Reader) //nolint:errcheck // checked above with the same reader
	if other == key {
		t.Fatal("two keys are the same")
	}
	if _, err := NewRecoveryKey(bytes.NewReader(nil)); err == nil {
		t.Fatal("want an error when randomness runs out")
	}
}

func TestNormalizeRecoveryKey(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, want string
		err      error
	}{
		{"7K2QD-M9XFA-B3C4E-HJ5NP", "7K2QDM9XFAB3C4EHJ5NP", nil},
		{" 7k2qd m9xfa b3c4e hj5np ", "7K2QDM9XFAB3C4EHJ5NP", nil},
		{"OIL00-11111-22222-33333", "01100111112222233333", nil},
		{"7K2QD-M9XFA-B3C4E-HJ5N", "", ErrRecoveryKeyFormat},
		{"7K2QD-M9XFA-B3C4E-HJ5NPQ", "", ErrRecoveryKeyFormat},
		{"7K2QD-M9XFA-B3C4E-HJ5NU", "", ErrRecoveryKeyFormat},
		{"7K2QD_M9XFA_B3C4E_HJ5NP", "", ErrRecoveryKeyFormat},
		{"", "", ErrRecoveryKeyFormat},
	}
	for _, tt := range tests {
		got, err := NormalizeRecoveryKey(tt.in)
		if got != tt.want || !errors.Is(err, tt.err) {
			t.Errorf("NormalizeRecoveryKey(%q) = %q, %v; want %q, %v", tt.in, got, err, tt.want, tt.err)
		}
	}
}

func TestRecover_SetsNewPasswordAndReplacesKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, st, _ := newKeyAccess(t)
	key := setUpWithKey(t, a)
	p, next, err := a.Recover(ctx, RecoverInput{Key: strings.ToLower(key), Password: newPassword, Confirm: newPassword})
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != testOwner || next == "" || next == key {
		t.Fatalf("person %v, next key %q", p.ID, next)
	}
	if _, err := a.SignIn(ctx, "suresh", goodPassword); !errors.Is(err, ErrBadSignIn) {
		t.Fatalf("old password: %v", err)
	}
	if _, err := a.SignIn(ctx, "suresh", newPassword); err != nil {
		t.Fatalf("new password: %v", err)
	}
	if !slices.ContainsFunc(st.audits, func(e AuditEvent) bool { return e.Event == EventPasswordReset }) {
		t.Fatal("no password reset in the security log")
	}
	// The used key is spent; the next one works.
	_, _, err = a.Recover(ctx, RecoverInput{Key: key, Password: goodPassword, Confirm: goodPassword})
	fieldErr(t, err, FieldKey, ErrRecoveryKeyWrong)
	if _, _, err := a.Recover(ctx, RecoverInput{Key: next, Password: goodPassword, Confirm: goodPassword}); err != nil {
		t.Fatalf("next key: %v", err)
	}
}

func TestRecover_WrongKeysLockLikePasswords(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, _, clk := newKeyAccess(t)
	key := setUpWithKey(t, a)
	wrong := "00000-00000-00000-00000"
	for i := 1; i < FreeTries; i++ {
		_, _, err := a.Recover(ctx, RecoverInput{Key: wrong, Password: newPassword, Confirm: newPassword})
		fieldErr(t, err, FieldKey, ErrRecoveryKeyWrong)
	}
	_, _, err := a.Recover(ctx, RecoverInput{Key: wrong, Password: newPassword, Confirm: newPassword})
	var le *LockedError
	if !errors.As(err, &le) {
		t.Fatalf("fifth wrong key: %v", err)
	}
	// Even the right key waits out the lock.
	if _, _, err := a.Recover(ctx, RecoverInput{Key: key, Password: newPassword, Confirm: newPassword}); !errors.As(err, &le) {
		t.Fatalf("right key while locked: %v", err)
	}
	clk.Add(FirstLock + time.Second)
	if _, _, err := a.Recover(ctx, RecoverInput{Key: key, Password: newPassword, Confirm: newPassword}); err != nil {
		t.Fatalf("after the wait: %v", err)
	}
}

func TestRecover_ChecksTheFormBeforeTheKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, st, _ := newKeyAccess(t)
	key := setUpWithKey(t, a)
	_, _, err := a.Recover(ctx, RecoverInput{Key: "too-short", Password: newPassword, Confirm: newPassword})
	fieldErr(t, err, FieldKey, ErrRecoveryKeyFormat)
	_, _, err = a.Recover(ctx, RecoverInput{Key: key, Password: "short", Confirm: "short"})
	fieldErr(t, err, FieldPassword, ErrPasswordShort)
	_, _, err = a.Recover(ctx, RecoverInput{Key: key, Password: newPassword, Confirm: newPassword + "x"})
	fieldErr(t, err, FieldConfirm, ErrPasswordMismatch)
	_, _, err = a.Recover(ctx, RecoverInput{Key: key, Password: "suresh", Confirm: "suresh"})
	fieldErr(t, err, FieldPassword, ErrPasswordShort)
	if n := st.failures[testOwner].n; n != 0 {
		t.Fatalf("form mistakes counted as %d wrong tries", n)
	}
}

func TestRecover_NoKeyNoSetupAndStoreErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	in := RecoverInput{Key: "00000-00000-00000-00000", Password: newPassword, Confirm: newPassword}

	a, st, _ := newKeyAccess(t)
	if _, _, err := a.Recover(ctx, in); !errors.Is(err, ErrNotSetUp) {
		t.Fatalf("before setup: %v", err)
	}
	setUpWithKey(t, a)
	st.login.RecoveryHash = nil // a login made before recovery keys existed
	if _, _, err := a.Recover(ctx, in); !errors.Is(err, ErrNoRecoveryKey) {
		t.Fatalf("no key: %v", err)
	}

	a, st, _ = newKeyAccess(t)
	key := setUpWithKey(t, a)
	boom := errors.New("disk full")
	st.saveErr = boom
	in.Key = key
	if _, _, err := a.Recover(ctx, in); !errors.Is(err, boom) {
		t.Fatalf("save: %v", err)
	}
	st.saveErr = nil
	st.login.RecoveryHash = []byte("not a hash")
	if _, _, err := a.Recover(ctx, in); !errors.Is(err, ErrHashInvalid) {
		t.Fatalf("bad hash: %v", err)
	}
}

func TestMakeRecoveryKey_NeedsPasswordAndReplacesTheOldKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, st, clk := newKeyAccess(t)
	old := setUpWithKey(t, a)
	_, err := a.MakeRecoveryKey(ctx, owner, "wrong password")
	fieldErr(t, err, FieldCurrent, ErrWrongPassword)
	if _, err := a.MakeRecoveryKey(ctx, Actor{Person: testOwner, Role: RoleHelper}, goodPassword); !errors.Is(err, ErrForbidden) {
		t.Fatalf("helper: %v", err)
	}
	clk.Add(time.Hour)
	key, err := a.MakeRecoveryKey(ctx, owner, goodPassword)
	if err != nil || key == old {
		t.Fatalf("key %q, err %v", key, err)
	}
	if at, _ := a.HasRecoveryKey(ctx); !at.Equal(testutil.T0.Add(time.Hour)) { //nolint:errcheck // a memory store
		t.Fatalf("made at %v", at)
	}
	if e := st.audits[len(st.audits)-1]; e.Event != EventRecoveryKeyMade {
		t.Fatalf("audit = %+v", e)
	}
	_, _, err = a.Recover(ctx, RecoverInput{Key: old, Password: newPassword, Confirm: newPassword})
	fieldErr(t, err, FieldKey, ErrRecoveryKeyWrong)
	st.saveErr = errors.New("disk full")
	if _, err := a.MakeRecoveryKey(ctx, owner, goodPassword); err == nil {
		t.Fatal("want the save error")
	}
}

func TestHasRecoveryKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, st, _ := newKeyAccess(t)
	if at, err := a.HasRecoveryKey(ctx); err != nil || !at.IsZero() {
		t.Fatalf("before setup: %v %v", at, err)
	}
	setUpWithKey(t, a)
	if at, err := a.HasRecoveryKey(ctx); err != nil || !at.Equal(testutil.T0) {
		t.Fatalf("after setup: %v %v", at, err)
	}
	if acc, err := a.Account(ctx, owner); err != nil || !acc.RecoveryAt.Equal(testutil.T0) {
		t.Fatalf("account: %+v %v", acc, err)
	}
	st.login.RecoveryHash = nil
	if at, err := a.HasRecoveryKey(ctx); err != nil || !at.IsZero() {
		t.Fatalf("no key: %v %v", at, err)
	}
	st.err = errors.New("disk gone")
	if _, err := a.HasRecoveryKey(ctx); err == nil {
		t.Fatal("want the store error")
	}
}
