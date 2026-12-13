package ledger

import (
	"errors"
	"testing"
)

func TestNew_PaymentMethod(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		kind   Kind
		method Method
		want   error
	}{
		{KindReceived, MethodCash, nil},
		{KindReceived, MethodUPI, nil},
		{KindReceived, "", nil}, // saved before methods were recorded
		{KindReceived, "card", ErrMethodInvalid},
		{KindUdhaar, MethodCash, ErrMethodInvalid},
		{KindOpening, MethodUPI, ErrMethodInvalid},
	} {
		d := draft(1, tc.kind, 100)
		d.Method, d.Direction = tc.method, Increase
		e, err := New(d)
		if !errors.Is(err, tc.want) {
			t.Errorf("%s by %q: err = %v, want %v", tc.kind, tc.method, err, tc.want)
		}
		if err == nil && (e.Method != tc.method || e.Validate() != nil) {
			t.Errorf("%s by %q: entry = %+v", tc.kind, tc.method, e)
		}
	}
}
