package auth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
)

// A recovery key lets the owner set a new password when they forget the old
// one (ADR 0014). It is shown once, kept only as an argon2id hash like the
// password, and replaced by a new one each time it is used.

// FieldKey is the recovery key in the forgot-password form.
const FieldKey = "key"

// RecoveryKeyChars is the key's length without dashes: 20 characters of
// Crockford base32 carry 100 random bits, far beyond guessing even with
// the database file in hand.
const RecoveryKeyChars = 20

// recoveryAlphabet is Crockford's base32: no I, L, O or U, so the key
// reads aloud and copies by hand without mix-ups.
const recoveryAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// Recovery errors.
var (
	ErrRecoveryKeyFormat = errors.New("auth: a recovery key is 20 letters and digits")
	ErrRecoveryKeyWrong  = errors.New("auth: the recovery key is wrong")
	ErrNoRecoveryKey     = errors.New("auth: no recovery key was made on this laptop")
)

// NewRecoveryKey returns a fresh key read from rnd, in groups of five:
// "7K2QD-M9XFA-…".
func NewRecoveryKey(rnd io.Reader) (string, error) {
	b := make([]byte, RecoveryKeyChars)
	if _, err := io.ReadFull(rnd, b); err != nil {
		return "", fmt.Errorf("read recovery key: %w", err)
	}
	for i, c := range b {
		b[i] = recoveryAlphabet[c&31] // 256 is a multiple of 32: every character equally likely
	}
	return group(string(b)), nil
}

// NormalizeRecoveryKey returns a typed key in its stored form: upper case,
// no spaces or dashes, with O read as 0 and I or L as 1.
func NormalizeRecoveryKey(s string) (string, error) {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		switch r {
		case ' ', '-', '\t':
			continue
		case 'O':
			r = '0'
		case 'I', 'L':
			r = '1'
		}
		if !strings.ContainsRune(recoveryAlphabet, r) {
			return "", ErrRecoveryKeyFormat
		}
		b.WriteRune(r)
	}
	if b.Len() != RecoveryKeyChars {
		return "", ErrRecoveryKeyFormat
	}
	return b.String(), nil
}

func group(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i += 5 {
		if i > 0 {
			b.WriteByte('-')
		}
		b.WriteString(s[i:min(i+5, len(s))])
	}
	return b.String()
}

// newRecovery makes a key and its hash for l.
func (a *Access) newRecovery(l *Login) (string, error) {
	key, err := NewRecoveryKey(a.cfg.Rand)
	if err != nil {
		return "", err
	}
	norm, err := NormalizeRecoveryKey(key)
	if err != nil {
		return "", err
	}
	if l.RecoveryHash, err = HashSecret(norm, a.cfg.Hash, a.cfg.Rand); err != nil {
		return "", err
	}
	l.RecoveryAt = a.cfg.Now().UTC()
	return key, nil
}

// MakeRecoveryKey replaces the recovery key after checking the password,
// and returns the new key to show once. The old key stops working.
func (a *Access) MakeRecoveryKey(ctx context.Context, actor Actor, current string) (string, error) {
	l, owner, err := a.checkCurrent(ctx, actor, current)
	if err != nil {
		return "", err
	}
	key, err := a.newRecovery(&l)
	if err != nil {
		return "", err
	}
	c := LoginChange{Login: l}
	c.Login.UpdatedAt = l.RecoveryAt
	if c.Audit, err = a.event(owner.ID, EventRecoveryKeyMade, ""); err != nil {
		return "", err
	}
	if err := a.store.SaveLogin(ctx, c); err != nil {
		return "", fmt.Errorf("save recovery key: %w", err)
	}
	return key, nil
}

// RecoverInput is the forgot-password form.
type RecoverInput struct {
	Key      string
	Password string
	Confirm  string
}

// Recover sets a new password with the recovery key, and returns the owner
// and their next key: a used key is never good twice. Wrong keys count
// towards the same lockout as wrong passwords.
func (a *Access) Recover(ctx context.Context, in RecoverInput) (Person, string, error) {
	l, err := a.store.OwnerLogin(ctx)
	if err != nil {
		return Person{}, "", fmt.Errorf("read owner login: %w", err)
	}
	if len(l.RecoveryHash) == 0 {
		return Person{}, "", ErrNoRecoveryKey
	}
	if err := a.checkLock(ctx, l.Person); err != nil {
		return Person{}, "", err
	}
	var errs field.Errors
	key, kerr := NormalizeRecoveryKey(in.Key)
	errs.Add(FieldKey, kerr)
	addPasswordErrors(&errs, FieldPassword, in.Password, in.Confirm, l.Login)
	if err := errs.Err(); err != nil {
		return Person{}, "", err
	}
	ok, err := VerifySecret(l.RecoveryHash, key)
	if err != nil {
		return Person{}, "", fmt.Errorf("verify recovery key: %w", err)
	}
	if !ok {
		if ferr := a.fail(ctx, l.Person); !errors.Is(ferr, ErrBadSignIn) {
			return Person{}, "", ferr
		}
		return Person{}, "", field.Errors{{Field: FieldKey, Err: ErrRecoveryKeyWrong}}
	}
	return a.reset(ctx, l, in.Password)
}

// reset saves the new password and the next recovery key, and clears the
// wrong tries.
func (a *Access) reset(ctx context.Context, l Login, password string) (Person, string, error) {
	hash, err := HashSecret(password, a.cfg.Hash, a.cfg.Rand)
	if err != nil {
		return Person{}, "", err
	}
	next, err := a.newRecovery(&l)
	if err != nil {
		return Person{}, "", err
	}
	c := LoginChange{Login: l}
	c.Login.PasswordHash, c.Login.UpdatedAt = hash, l.RecoveryAt
	if c.Audit, err = a.event(l.Person, EventPasswordReset, "recovery key"); err != nil {
		return Person{}, "", err
	}
	if err := a.store.SaveLogin(ctx, c); err != nil {
		return Person{}, "", fmt.Errorf("save new password: %w", err)
	}
	if err := a.store.ClearFailures(ctx, l.Person); err != nil {
		return Person{}, "", fmt.Errorf("clear failures: %w", err)
	}
	owner, err := a.store.Owner(ctx, a.cfg.Store)
	if err != nil {
		return Person{}, "", fmt.Errorf("find owner: %w", err)
	}
	return owner, next, nil
}

// HasRecoveryKey reports when the current recovery key was made; zero when
// there is none. It needs nobody signed in: the sign-in screen asks it.
func (a *Access) HasRecoveryKey(ctx context.Context) (time.Time, error) {
	l, err := a.store.OwnerLogin(ctx)
	if errors.Is(err, ErrNotSetUp) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("read owner login: %w", err)
	}
	if len(l.RecoveryHash) == 0 {
		return time.Time{}, nil
	}
	return l.RecoveryAt, nil
}
