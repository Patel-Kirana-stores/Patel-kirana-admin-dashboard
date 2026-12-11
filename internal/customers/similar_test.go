package customers

import (
	"errors"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
)

func TestSimilarNames(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		a, b string
		want bool
	}{
		{"Ramesh Kumar", "ramesh  kumar", true},
		{"Ramesh Kumar", "Ramesh-Kumar.", true},
		{"Gurpreet Singh", "Gurpreet Sing", true},   // one deleted
		{"Gurpreet Singh", "Gurpreet Singhh", true}, // one inserted
		{"Sunita Devi", "Sunita Davi", true},        // one changed
		{"Mohan Lal", "Mohna Lal", true},            // two swapped
		{"Raju", "Raja", false},                     // short names match only exactly
		{"Ramesh", "Rakesh", false},
		{"Raju", "raju", true},
		{"Ramesh Kumar", "Ramesh", false},
		{"Kavita Joshi", "Kavita Jain", false},
		{"Sunita Devi", "Sunita Devi Ji", false},
		{"सुनीता देवी", "सुनीता  देवी", true},
		{"", "", false},
		{"!!", "Raju", false},
	} {
		k := newFixture(t).k
		if tt.b != "" {
			if _, err := k.Add(bg, owner, Input{Name: tt.b, ConfirmSimilar: true}); err != nil && tt.b != "!!" {
				t.Fatal(err)
			}
		}
		if got := len(k.Similar(tt.a, [16]byte{})) > 0; got != tt.want {
			t.Errorf("Similar(%q) with %q = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestOneEdit(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		a, b string
		want bool
	}{
		{"abcde", "abcde", false},
		{"abcde", "abcdf", true},
		{"abcde", "abced", true},
		{"abcde", "bacde", true},
		{"abcde", "abde", true},
		{"abcde", "xabcde", true},
		{"abcde", "abxye", false},
		{"abcde", "abcdexy", false},
		{"abcde", "acbed", false},
	} {
		if got := oneEdit([]rune(tt.a), []rune(tt.b)); got != tt.want {
			t.Errorf("oneEdit(%q, %q) = %v", tt.a, tt.b, got)
		}
	}
}

func TestAdd_SimilarNameNeedsConfirm(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	first := f.add(t, "Ramesh Kumar", "")
	if _, err := f.k.Add(bg, helper, Input{Name: "ramesh kumar"}); !errors.Is(err, ErrSimilarName) {
		t.Fatalf("namesake: %v", err)
	}
	var fe field.Errors
	if _, err := f.k.Add(bg, helper, Input{Name: "ramesh kumar", ConfirmSimilar: true}); !errors.As(err, &fe) || !errors.Is(fe[0].Err, ErrNoteNeeded) {
		t.Fatalf("namesake without a note: %v", err)
	}
	second, err := f.k.Add(bg, helper, Input{Name: "ramesh kumar", Note: "Station road", ConfirmSimilar: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.k.Similar("Ramesh Kumar", second.ID); len(got) != 1 || got[0].ID != first.ID {
		t.Fatalf("Similar leaving out self = %+v", got)
	}
	// Removed customers don't count: their name is free again.
	if _, err := f.k.SetActive(bg, owner, first.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := f.k.SetActive(bg, owner, second.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := f.k.Add(bg, helper, Input{Name: "Ramesh Kumar"}); err != nil { // and no note needed
		t.Fatalf("after removal: %v", err)
	}
}
