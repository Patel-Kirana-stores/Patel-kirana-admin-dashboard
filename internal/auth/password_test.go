package auth

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNormalizeLogin(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"Suresh": "suresh", "\tpatel.s\n": "patel.s", "a_b-c": "a_b-c", "me@shop": "me@shop", "abc+1": "abc+1",
	} {
		if got, err := NormalizeLogin(in); err != nil || got != want {
			t.Errorf("NormalizeLogin(%q) = %q, %v", in, got, err)
		}
	}
	for _, bad := range []string{"", "ab", "a b", strings.Repeat("a", 41), "सुरेश", "abc!", "ab\x00c"} {
		if _, err := NormalizeLogin(bad); !errors.Is(err, ErrLoginFormat) {
			t.Errorf("NormalizeLogin(%q) = %v", bad, err)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{"": "", "  ": "", "Suresh@Gmail.com": "suresh@gmail.com", " a@b.in ": "a@b.in"} {
		if got, err := NormalizeEmail(in); err != nil || got != want {
			t.Errorf("NormalizeEmail(%q) = %q, %v", in, got, err)
		}
	}
	for _, bad := range []string{"nope", "a@b", "Suresh <a@b.in>", "a@@b.in", strings.Repeat("a", 250) + "@b.in"} {
		if _, err := NormalizeEmail(bad); !errors.Is(err, ErrEmailInvalid) {
			t.Errorf("NormalizeEmail(%q) = %v", bad, err)
		}
	}
}

func TestCheckPassword(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		pw, login string
		want      error
	}{
		{"Counter@2580", "suresh", nil},
		{"दुकान का पासवर्ड", "suresh", nil},
		{"short1", "", ErrPasswordShort},
		{strings.Repeat("x9", 65), "", ErrPasswordLong},
		{"password", "", ErrPasswordWeak},
		{"PASSWORD123", "", ErrPasswordWeak},
		{"aaaaaaaaaa", "", ErrPasswordWeak},
		{"23456789", "", ErrPasswordWeak},
		{"hgfedcba", "", ErrPasswordWeak},
		{"\xff\xfe\xfdabcdefgh", "", ErrPasswordWeak},
		{"Shopkeeper", "shopkeeper", ErrPasswordIsLogin},
	} {
		if err := CheckPassword(tt.pw, tt.login); !errors.Is(err, tt.want) {
			t.Errorf("CheckPassword(%q, %q) = %v, want %v", tt.pw, tt.login, err, tt.want)
		}
	}
}

func FuzzCheckPassword(f *testing.F) {
	for _, s := range []string{"Counter@2580", "password", "", "aaaaaaaa", "\xff"} {
		f.Add(s, "suresh")
	}
	f.Fuzz(func(t *testing.T, pw, login string) {
		if CheckPassword(pw, login) != nil {
			return
		}
		n := utf8.RuneCountInString(pw)
		if !utf8.ValidString(pw) || n < MinPasswordRunes || n > MaxPasswordRunes {
			t.Fatalf("accepted %q", pw)
		}
	})
}

func FuzzNormalizeLogin(f *testing.F) {
	for _, s := range []string{"Suresh", " a.b ", "", "सुरेश"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got, err := NormalizeLogin(s)
		if err != nil {
			return
		}
		again, err := NormalizeLogin(got)
		if err != nil || again != got || got != strings.ToLower(got) {
			t.Fatalf("not stable: %q → %q → %q (%v)", s, got, again, err)
		}
	})
}
