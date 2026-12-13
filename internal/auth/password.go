package auth

import (
	"errors"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Login and password limits.
const (
	MinLoginRunes    = 3
	MaxLoginRunes    = 40
	MinPasswordRunes = 8
	MaxPasswordRunes = 128
	MaxEmailRunes    = 254
)

// Login and password errors. Each is a field error in a form.
var (
	ErrLoginFormat      = errors.New("auth: a login ID is 3 to 40 letters, digits or . _ - @")
	ErrEmailInvalid     = errors.New("auth: not an email address")
	ErrPasswordShort    = errors.New("auth: a password is at least 8 characters")
	ErrPasswordLong     = errors.New("auth: a password is at most 128 characters")
	ErrPasswordWeak     = errors.New("auth: password is too easy to guess")
	ErrPasswordIsLogin  = errors.New("auth: the password can't be the login ID")
	ErrPasswordMismatch = errors.New("auth: the two passwords don't match")
	ErrPasswordSame     = errors.New("auth: the new password is the same as the current one")
	ErrWrongPassword    = errors.New("auth: the current password is wrong")
)

// NormalizeLogin returns a login ID in its stored form: trimmed and lower
// case, so "Suresh" and "suresh" are one login.
func NormalizeLogin(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	n := utf8.RuneCountInString(s)
	if n < MinLoginRunes || n > MaxLoginRunes {
		return "", ErrLoginFormat
	}
	for _, r := range s {
		ok := r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("._-@+", r))
		if !ok {
			return "", ErrLoginFormat
		}
	}
	return s, nil
}

// NormalizeEmail returns an optional email address, trimmed and lower
// case; empty stays empty.
func NormalizeEmail(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || a.Name != "" || utf8.RuneCountInString(s) > MaxEmailRunes || !strings.Contains(s[strings.LastIndexByte(s, '@')+1:], ".") {
		return "", ErrEmailInvalid
	}
	return strings.ToLower(s), nil
}

// commonPasswords are refused outright: the first ones anyone tries.
var commonPasswords = map[string]bool{
	"password": true, "password1": true, "password123": true, "12345678": true, "123456789": true,
	"1234567890": true, "87654321": true, "qwertyui": true, "qwerty123": true, "11111111": true,
	"00000000": true, "abcd1234": true, "admin123": true, "welcome1": true, "iloveyou": true,
	"patel123": true, "kirana123": true, "patelkirana": true, "india123": true,
}

// CheckPassword returns the first reason password is not acceptable for
// login, or nil.
func CheckPassword(password, login string) error {
	n := utf8.RuneCountInString(password)
	switch {
	case !utf8.ValidString(password):
		return ErrPasswordWeak
	case n < MinPasswordRunes:
		return ErrPasswordShort
	case n > MaxPasswordRunes:
		return ErrPasswordLong
	}
	lower := strings.ToLower(password)
	first, _ := utf8.DecodeRuneInString(lower)
	if commonPasswords[lower] || strings.Trim(lower, string(first)) == "" || isRun(lower) {
		return ErrPasswordWeak
	}
	if login != "" && lower == strings.ToLower(login) {
		return ErrPasswordIsLogin
	}
	return nil
}

// isRun reports a straight run of digits or letters, like 23456789.
func isRun(s string) bool {
	if len(s) < 2 {
		return false
	}
	up, down := true, true
	for i := 1; i < len(s); i++ {
		d := int(s[i]) - int(s[i-1])
		up = up && d == 1
		down = down && d == -1
	}
	return up || down
}
