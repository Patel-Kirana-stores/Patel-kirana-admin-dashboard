package ids

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestNew_IsTimeOrderedAndUnique(t *testing.T) {
	t.Parallel()
	prev, err := New[EntryID]()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[EntryID]bool{prev: true}
	for i := 0; i < 1000; i++ {
		id, err := New[EntryID]()
		if err != nil {
			t.Fatal(err)
		}
		if seen[id] {
			t.Fatalf("duplicate id %s", id)
		}
		if id.String() <= prev.String() {
			t.Fatalf("id %s not after %s", id, prev)
		}
		seen[id], prev = true, id
	}
}

func TestParse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   string
		err  error
	}{
		{"canonical", "0190f5a4-8c1e-7cc3-9d2b-5d1f8a6b2c3e", nil},
		{"uppercase", "0190F5A4-8C1E-7CC3-9D2B-5D1F8A6B2C3E", nil},
		{"empty", "", ErrInvalid},
		{"no dashes", "0190f5a48c1e7cc39d2b5d1f8a6b2c3e", ErrInvalid},
		{"braces", "{0190f5a4-8c1e-7cc3-9d2b-5d1f8a6b2c3}", ErrInvalid},
		{"urn", "urn:uuid:0190f5a4-8c1e-7cc3-9d2b-5d1f8a", ErrInvalid},
		{"bad hex", "0190f5a4-8c1e-7cc3-9d2b-5d1f8a6b2c3z", ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := Parse[CustomerID](tt.in)
			if !errors.Is(err, tt.err) {
				t.Fatalf("Parse(%q) error = %v, want %v", tt.in, err, tt.err)
			}
		})
	}
}

func TestID_JSONRoundTrip(t *testing.T) {
	t.Parallel()
	id, err := New[CustomerID]()
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(map[string]CustomerID{"id": id})
	if err != nil {
		t.Fatal(err)
	}
	var back map[string]CustomerID
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back["id"] != id {
		t.Fatalf("round trip got %s, want %s", back["id"], id)
	}
	if err := json.Unmarshal([]byte(`{"id":"nope"}`), &back); !errors.Is(err, ErrInvalid) {
		t.Fatalf("bad id error = %v, want ErrInvalid", err)
	}
}

func TestIsZero(t *testing.T) {
	t.Parallel()
	var zero StoreID
	if !zero.IsZero() {
		t.Fatal("zero id should be zero")
	}
	id, err := New[StoreID]()
	if err != nil {
		t.Fatal(err)
	}
	if id.IsZero() {
		t.Fatal("new id should not be zero")
	}
}
