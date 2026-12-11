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
