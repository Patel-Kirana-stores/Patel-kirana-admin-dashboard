package customers

import (
	"errors"
	"strings"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/field"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

func TestNormalizePhone(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"9876543210": "9876543210", "+91 98765 43210": "9876543210", "098765-43210": "9876543210",
		"(987) 654.3210": "9876543210", "919876543210": "9876543210", "": "", "  ": "",
		"6000000000": "6000000000",
	} {
		got, err := NormalizePhone(in)
		if err != nil || got != want {
			t.Errorf("NormalizePhone(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"12345", "5876543210", "98765432101", "98765x3210", "98+76543210", "०९८७६५४३२१०", "0123456789"} {
		if _, err := NormalizePhone(in); !errors.Is(err, ErrPhoneInvalid) {
			t.Errorf("NormalizePhone(%q) err = %v", in, err)
		}
	}
}

func TestInputParse_ReportsEveryField(t *testing.T) {
	t.Parallel()
	in := Input{Name: "", Phone: "123", Note: strings.Repeat("n", MaxNoteRunes+1), CreditLimit: "-5"}
	_, err := in.parse()
	var fe field.Errors
	if !errors.As(err, &fe) || len(fe) != 4 {
		t.Fatalf("err = %v", err)
	}
	want := map[string]error{FieldName: field.ErrRequired, FieldPhone: ErrPhoneInvalid, FieldNote: field.ErrTooLong, FieldLimit: money.ErrNegative}
	for _, f := range fe {
		if !errors.Is(f.Err, want[f.Field]) {
			t.Errorf("%s: %v", f.Field, f.Err)
		}
	}
	c, err := (&Input{Name: " Ramesh  P. ", Phone: "+91 98765 43210", Note: " Gali 3 ", CreditLimit: " 2000 "}).parse()
	if err != nil || c.Name != "Ramesh P." || c.Phone != "9876543210" || c.Note != "Gali 3" || c.CreditLimit != money.Paise(200000) {
		t.Fatalf("parse = %+v, %v", c, err)
	}
}
