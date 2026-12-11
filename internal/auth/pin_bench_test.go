package auth

import (
	"crypto/rand"
	"testing"
)

// BenchmarkVerifyPIN measures one unlock with the production parameters
// (ADR 0004).
func BenchmarkVerifyPIN(b *testing.B) {
	h, err := HashPIN("2580", DefaultHashParams, rand.Reader)
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		if ok, err := VerifyPIN(h, "2580"); !ok || err != nil {
			b.Fatal(ok, err)
		}
	}
}
