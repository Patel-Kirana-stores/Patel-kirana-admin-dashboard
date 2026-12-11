package auth

import (
	"errors"
	"testing"
)

func TestRole(t *testing.T) {
	t.Parallel()
	tests := []struct {
		role     Role
		valid    bool
		ownerErr error
	}{
		{RoleOwner, true, nil},
		{RoleHelper, true, ErrForbidden},
		{"", false, ErrForbidden},
		{"Owner", false, ErrForbidden},
		{"admin", false, ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(string(tt.role), func(t *testing.T) {
			t.Parallel()
			if got := tt.role.Valid(); got != tt.valid {
				t.Fatalf("Valid() = %v, want %v", got, tt.valid)
			}
			if err := RequireOwner(tt.role); !errors.Is(err, tt.ownerErr) {
				t.Fatalf("RequireOwner() = %v, want %v", err, tt.ownerErr)
			}
		})
	}
}

func TestActor_RequireOwner(t *testing.T) {
	t.Parallel()
	if err := (Actor{Role: RoleOwner}).RequireOwner(); err != nil {
		t.Fatalf("owner refused: %v", err)
	}
	for _, r := range []Role{RoleHelper, "", "admin"} {
		if err := (Actor{Role: r}).RequireOwner(); !errors.Is(err, ErrForbidden) {
			t.Errorf("Actor{%q}.RequireOwner() = %v, want ErrForbidden", r, err)
		}
	}
}
