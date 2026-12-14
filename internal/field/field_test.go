package field

import (
	"errors"
	"strings"
	"testing"
)

func TestText(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		in       string
		max      int
		required bool
		want     string
		err      error
	}{
		{"collapses spaces", "  Ramesh   Kumar ", 20, true, "Ramesh Kumar", nil},
		{"empty optional", "   ", 20, false, "", nil},
		{"empty required", "", 20, true, "", ErrRequired},
		{"too long", strings.Repeat("a", 21), 20, false, "", ErrTooLong},
		{"counts runes not bytes", "नमक", 3, true, "नमक", nil},
		{"control char", "a\u0007b", 20, false, "", ErrTextInvalid},
		{"invalid utf8", "a\xffb", 20, false, "", ErrTextInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Text(tt.in, tt.max, tt.required)
			if !errors.Is(err, tt.err) || got != tt.want {
				t.Fatalf("Text(%q) = %q, %v; want %q, %v", tt.in, got, err, tt.want, tt.err)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	t.Parallel()
	var fe Errors
	if fe.Err() != nil {
		t.Fatal("empty Errors must be a nil error")
	}
	fe.Add("name", nil)
	fe.Add("name", ErrRequired)
	fe.Add("phone", ErrTooLong)
	err := fe.Err()
	if !errors.Is(err, ErrRequired) || !errors.Is(err, ErrTooLong) || errors.Is(err, ErrTextInvalid) {
		t.Fatalf("errors.Is mismatch for %v", err)
	}
	if got := err.Error(); got != "invalid input: name: field: required; phone: field: too long" {
		t.Fatalf("Error() = %q", got)
	}
	var as Errors
	if !errors.As(err, &as) || len(as) != 2 {
		t.Fatalf("errors.As = %v", as)
	}
}
